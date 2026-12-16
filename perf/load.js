// k6 load for one version of the API: TARGET is `base` or `head`. scripts/perf.sh runs it for each in turn.
import http from 'k6/http';
import exec from 'k6/execution';
import { check, sleep } from 'k6';

// Limits for a failure. Only `head` can fail the test.
const MAX_ERROR_RATE = 0.01;
const MAX_P95_MS = 500; // For each route. The same limit as in the alert HighLatencyP95 in demo-gitops.
const MAX_DROPPED_ITERATIONS = 10; // Requests that k6 could not start on time.

// Load, in requests per second. It stays constant when responses are slow, so a slow API gets no less load.
const ROUTES = {
  list_articles: { rate: 5, send: listArticles },
  list_by_tag: { rate: 5, send: listByTag },
  get_article: { rate: 30, send: getArticle },
  get_comments: { rate: 30, send: getComments },
  get_tags: { rate: 30, send: getTags },
  login: { rate: 10, send: login },
  create_article: { rate: 10, send: createArticle },
};
const WARMUP_RATE = 35;

// Times, in seconds.
const WARMUP_DURATION = 8;
const WARMUP_GRACE = 2; // For the last warmup requests to finish before the measurement.
const DURATION = Number(__ENV.DURATION);
const READY_TIMEOUT = 60;

// The data from perf/seed.sql.
const USERS = 200;
const ARTICLES = 2000;
const TAGS = 50;
const PASSWORD = 'password';

const PAGE_SIZE = 20;
const MAX_OFFSET = 1000;

const TARGET = __ENV.TARGET;
const ROUND = Number(__ENV.ROUND);
const API_URL = `http://api-${TARGET}:8080`;

// --- k6 options ---

export const options = {
  scenarios: {
    warmup: warmupScenario(),
    ...mapRoutes((name, { rate }) => [name, routeScenario(rate)]),
  },
  thresholds: {
    http_req_failed: [`rate<${MAX_ERROR_RATE}`],
    dropped_iterations: [`count<${MAX_DROPPED_ITERATIONS}`],
    ...mapRoutes(name => [durationMetric(name), [`p(95)<${MAX_P95_MS}`]]),
  },
  summaryTrendStats: ['count', 'med', 'p(95)'],
};

// Fills the caches and the connection pool. The comparison does not include these requests.
function warmupScenario() {
  return {
    executor: 'constant-arrival-rate',
    exec: 'warmup',
    rate: WARMUP_RATE,
    duration: `${WARMUP_DURATION}s`,
    gracefulStop: `${WARMUP_GRACE}s`,
    preAllocatedVUs: 20,
  };
}

function routeScenario(rate) {
  return {
    executor: 'constant-arrival-rate',
    exec: 'measure',
    rate,
    startTime: `${WARMUP_DURATION + WARMUP_GRACE}s`,
    duration: `${DURATION}s`,
    preAllocatedVUs: 10,
  };
}

// --- Steps of the test, called by k6 ---

// Runs once, before the load. k6 passes the returned token to the other steps.
export function setup() {
  waitUntilReady();
  return logInAs(1).json('user.token');
}

// Sends requests to all routes in turn.
export function warmup(token) {
  const routes = Object.values(ROUTES);
  const index = exec.scenario.iterationInTest % routes.length;
  routes[index].send(token);
}

// Sends one request to the route of the current scenario.
export function measure(token) {
  const response = ROUTES[exec.scenario.name].send(token);
  check(response, { 'status is 2xx': r => r.status >= 200 && r.status < 300 });
}

// Writes the results of this run for perf/compare.jq and prints them to the log.
export function handleSummary({ metrics }) {
  const result = {
    target: TARGET,
    round: ROUND,
    failed: metrics.http_req_failed.values.rate,
    routes: mapRoutes(name => {
      const { count, med, 'p(95)': p95 } = metrics[durationMetric(name)].values;
      return [name, { count, med, p95 }];
    }),
  };
  return {
    [`/results/${TARGET}-${ROUND}.json`]: JSON.stringify(result, null, 2),
    stdout: formatRoutes(result.routes),
  };
}

// --- Requests ---

function listArticles() {
  return get(`/api/articles?limit=${PAGE_SIZE}&offset=${randomInt(0, MAX_OFFSET - 1)}`);
}

function listByTag() {
  return get(`/api/articles?limit=${PAGE_SIZE}&tag=tag-${randomInt(1, TAGS)}`);
}

function getArticle() {
  return get(`/api/articles/${randomSlug()}`);
}

function getComments() {
  return get(`/api/articles/${randomSlug()}/comments`);
}

function getTags() {
  return get('/api/tags');
}

function login() {
  return logInAs(randomInt(1, USERS));
}

function createArticle(token) {
  const article = {
    // Unique: for a repeated title, the API needs extra queries to find a free slug.
    title: `Perf ${ROUND} ${exec.vu.idInTest} ${exec.vu.iterationInInstance}`,
    description: 'd',
    body: 'b',
    tagList: ['tag-1', 'tag-2'],
  };
  return post('/api/articles', { article }, token);
}

// --- Helpers ---

function waitUntilReady() {
  for (let second = 0; second < READY_TIMEOUT; second++) {
    // Without the callback, k6 does not count a failed attempt as an error.
    const response = http.get(`${API_URL}/healthz`, { responseCallback: null });
    if (response.status === 200) {
      return;
    }
    sleep(1);
  }
  exec.test.abort(`${API_URL} is not ready`);
}

function logInAs(userNumber) {
  const user = { email: `perf-${userNumber}@example.com`, password: PASSWORD };
  return post('/api/users/login', { user });
}

function get(path) {
  return http.get(`${API_URL}${path}`);
}

function post(path, body, token) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) {
    headers.Authorization = `Token ${token}`;
  }
  return http.post(`${API_URL}${path}`, JSON.stringify(body), { headers });
}

// Builds an object with one entry for each route. `toEntry` returns [key, value].
function mapRoutes(toEntry) {
  return Object.fromEntries(Object.entries(ROUTES).map(([name, settings]) => toEntry(name, settings)));
}

// One line for each route, such as "  get_tags          900 requests   median   1.05 ms   p95   3.26 ms".
function formatRoutes(routes) {
  const lines = Object.entries(routes).map(([name, { count, med, p95 }]) => {
    const requests = String(count).padStart(5);
    return `  ${name.padEnd(15)} ${requests} requests   median ${formatMs(med)}   p95 ${formatMs(p95)}\n`;
  });
  return lines.join('');
}

function formatMs(value) {
  return `${value.toFixed(2).padStart(7)} ms`;
}

function durationMetric(routeName) {
  return `http_req_duration{scenario:${routeName}}`;
}

function randomSlug() {
  return `perf-article-${randomInt(1, ARTICLES)}`;
}

// Both limits are inclusive.
function randomInt(min, max) {
  return min + Math.floor(Math.random() * (max - min + 1));
}
