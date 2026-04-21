package httpServer

import (
	"context"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

const (
	Con_Type_Get  = "Get"
	Con_Type_Post = "Post"
)

var (
	startOnce   = new(sync.Once)
	rootGetMap  = make(map[string]func(c *gin.Context), 8)
	rootPostMap = make(map[string]func(c *gin.Context), 8)
)

func RegisterRoot(key string, qType string, handler func(c *gin.Context)) {
	if qType == Con_Type_Post {
		rootPostMap[key] = handler
	} else {
		rootGetMap[key] = handler
	}
}

func StartGin(ctx context.Context) (errList []error) {
	startOnce.Do(func() {
		engine := gin.Default()
		engine.StaticFS("/view", http.Dir("./view"))
		engine.StaticFS("/static", http.Dir("./view/static"))

		for key, handler := range rootGetMap {
			str := "/express/" + key
			engine.GET(str, handler)
		}

		for key, handler := range rootPostMap {
			str := "/express/" + key
			engine.POST(str, handler)
		}

		engine.Run(":9920")
	})

	return
}
