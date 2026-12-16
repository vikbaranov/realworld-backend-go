-- Test data for `make test-perf`. Both databases get the same data.
-- perf/load.js uses the names and the numbers of users, articles, and tags: change them in both files.
\set ON_ERROR_STOP on
SELECT setseed(0.42);

-- The password of each user is "password". All users share one hash, because bcrypt is slow.
INSERT INTO users (email, username, password_hash, bio)
SELECT 'perf-' || n || '@example.com', 'perf-' || n, h.hash, 'Bio ' || n
FROM generate_series(1, 200) n, (SELECT crypt('password', gen_salt('bf')) AS hash) h;

INSERT INTO article (author_id, slug, title, description, body, created_at)
SELECT u.id, 'perf-article-' || n, 'Article ' || n, 'Description ' || n, repeat('Text of the article. ', 100),
       TIMESTAMPTZ '2026-01-01' + n * INTERVAL '1 minute'
FROM generate_series(1, 2000) n
JOIN users u ON u.username = 'perf-' || (n % 200 + 1);

INSERT INTO article_tag (name) SELECT 'tag-' || n FROM generate_series(1, 50) n;

INSERT INTO article_article_tag (article_id, article_tag_id)
SELECT a.id, t.id
FROM generate_series(1, 2000) n
CROSS JOIN generate_series(0, 2) k
JOIN article a ON a.slug = 'perf-article-' || n
JOIN article_tag t ON t.name = 'tag-' || ((n + k * 7) % 50 + 1);

INSERT INTO article_favorite (user_id, article_id)
SELECT u.id, a.id
FROM generate_series(1, 2000) n
CROSS JOIN generate_series(1, 5) k
JOIN article a ON a.slug = 'perf-article-' || n
JOIN users u ON u.username = 'perf-' || ((n + k * 13) % 200 + 1);

INSERT INTO article_comment (author_id, article_id, body)
SELECT u.id, a.id, 'Comment ' || k
FROM generate_series(1, 2000) n
CROSS JOIN generate_series(1, 5) k
JOIN article a ON a.slug = 'perf-article-' || n
JOIN users u ON u.username = 'perf-' || ((n + k * 17) % 200 + 1);

VACUUM ANALYZE;
