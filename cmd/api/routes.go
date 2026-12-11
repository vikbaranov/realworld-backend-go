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

	router.GET("/healthz", app.healthcheck)

	router.GET(apiPrefix+"/user", app.authenticate(app.getCurrentUser))
	router.POST(apiPrefix+"/users", app.registerUser)
	router.POST(apiPrefix+"/users/login", app.login)
	router.PUT(apiPrefix+"/user", app.authenticate(app.updateUser))

	router.GET(apiPrefix+"/profiles/:username", app.authenticateOptional(app.getProfile))
	router.POST(apiPrefix+"/profiles/:username/follow", app.authenticate(app.followUser))
	router.DELETE(apiPrefix+"/profiles/:username/follow", app.authenticate(app.unfollowUser))

	router.GET(apiPrefix+"/articles", app.authenticateOptional(app.listArticles))
	// See https://github.com/gin-gonic/gin/issues/1301
	router.GET(apiPrefix+"/articles/:slug", func() httprouter.Handle {
		return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
			slug := ps.ByName("slug")

			if slug == "feed" {
				app.authenticate(app.feedArticles)(w, r, ps)
			} else {
				app.authenticateOptional(app.getArticleBySlug)(w, r, ps)
			}
		}
	}())
	router.GET(apiPrefix+"/articles/:slug/comments", app.authenticateOptional(app.getCommentsFromArticle))
	router.POST(apiPrefix+"/articles", app.authenticate(app.createArticle))
	router.POST(apiPrefix+"/articles/:slug/comments", app.authenticate(app.addCommentToArticle))
	router.POST(apiPrefix+"/articles/:slug/favorite", app.authenticate(app.favoriteArticle))
	router.PUT(apiPrefix+"/articles/:slug", app.authenticate(app.updateArticle))
	router.DELETE(apiPrefix+"/articles/:slug", app.authenticate(app.deleteArticle))
	router.DELETE(apiPrefix+"/articles/:slug/favorite", app.authenticate(app.unfavoriteArticle))
	router.DELETE(apiPrefix+"/articles/:slug/comments/:commentId", app.authenticate(app.deleteComment))

	router.GET(apiPrefix+"/tags", app.getTags)

	return router
}
