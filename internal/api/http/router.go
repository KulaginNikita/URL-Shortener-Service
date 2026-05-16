package http

import (
	"github.com/wb-go/wbf/ginext"
)

func NewRouter(handler *Handler) *ginext.Engine {
	engine := ginext.New("release")
	engine.Use(ginext.Logger(), ginext.Recovery())

	engine.GET("/", func(c *ginext.Context) {
		c.File("web/index.html")
	})

	engine.POST("/shorten", handler.Shorten)
	engine.GET("/s/:short_url", handler.Redirect)
	engine.GET("/analytics/:short_url", handler.Analytics)

	return engine
}
