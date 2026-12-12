package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

const apiPrefix = "/api"

func (app *application) routes() http.Handler {
	return app.recoverPanic(app.router())
}

func (app *application) router() *httprouter.Router {
	router := httprouter.New()

	if app.httpDuration != nil {
		router.NotFound = app.instrumentHTTP(unmatchedRoute, http.NotFoundHandler())
		router.MethodNotAllowed = app.instrumentHTTP(unmatchedRoute, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}))
	}

	if app.registry != nil {
		router.Handler(http.MethodGet, "/metrics", app.metricsHandler())
	}

	app.handle(router, http.MethodGet, "/livez", app.livez)
	app.handle(router, http.MethodGet, "/healthz", app.healthcheck)

	app.handle(router, http.MethodGet, apiPrefix+"/user", app.authenticate(app.getCurrentUser))
	app.handle(router, http.MethodPost, apiPrefix+"/users", app.registerUser)
	app.handle(router, http.MethodPost, apiPrefix+"/users/login", app.login)
	app.handle(router, http.MethodPut, apiPrefix+"/user", app.authenticate(app.updateUser))

	app.handle(router, http.MethodGet, apiPrefix+"/profiles/:username", app.authenticateOptional(app.getProfile))
	app.handle(router, http.MethodPost, apiPrefix+"/profiles/:username/follow", app.authenticate(app.followUser))
	app.handle(router, http.MethodDelete, apiPrefix+"/profiles/:username/follow", app.authenticate(app.unfollowUser))

	app.handle(router, http.MethodGet, apiPrefix+"/articles", app.authenticateOptional(app.listArticles))
	// See https://github.com/gin-gonic/gin/issues/1301
	app.handle(router, http.MethodGet, apiPrefix+"/articles/:slug", func() httprouter.Handle {
		return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
			slug := ps.ByName("slug")

			if slug == "feed" {
				app.authenticate(app.feedArticles)(w, r, ps)
			} else {
				app.authenticateOptional(app.getArticleBySlug)(w, r, ps)
			}
		}
	}())
	app.handle(router, http.MethodGet, apiPrefix+"/articles/:slug/comments", app.authenticateOptional(app.getCommentsFromArticle))
	app.handle(router, http.MethodPost, apiPrefix+"/articles", app.authenticate(app.createArticle))
	app.handle(router, http.MethodPost, apiPrefix+"/articles/:slug/comments", app.authenticate(app.addCommentToArticle))
	app.handle(router, http.MethodPost, apiPrefix+"/articles/:slug/favorite", app.authenticate(app.favoriteArticle))
	app.handle(router, http.MethodPut, apiPrefix+"/articles/:slug", app.authenticate(app.updateArticle))
	app.handle(router, http.MethodDelete, apiPrefix+"/articles/:slug", app.authenticate(app.deleteArticle))
	app.handle(router, http.MethodDelete, apiPrefix+"/articles/:slug/favorite", app.authenticate(app.unfavoriteArticle))
	app.handle(router, http.MethodDelete, apiPrefix+"/articles/:slug/comments/:commentId", app.authenticate(app.deleteComment))

	app.handle(router, http.MethodGet, apiPrefix+"/tags", app.getTags)

	return router
}
