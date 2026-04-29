package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stannisl/wb-comment-tree/internal/transport/http/handlers"
	"github.com/wb-go/wbf/ginext"
)

type Router interface {
	http.Handler
}

func NewRouter(
	commentHandler *handlers.CommentHandler,
	webHandler *handlers.WebHandler,
) Router {
	router := ginext.New("debug")

	router.GET("/", webHandler.Page)

	router.POST("/comments", commentHandler.CreateComment)
	router.GET("/comments", commentHandler.GetByID)
	router.DELETE("/comments/:id", commentHandler.DeleteByID)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}
