package inits


import (
	"github.com/gin-gonic/gin"
	myrouter "go_moon/user-web/router"
)

func Router() *gin.Engine {
	router := gin.Default()
	ApiGroup := router.Group("/v1")
	myrouter.InitUserRouter(ApiGroup)
	return router
}
