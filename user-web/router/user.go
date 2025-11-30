package router

import (
	"go_moon/user-web/api"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func InitUserRouter(r *gin.RouterGroup) {
	zap.S().Info("初始化用户路由")
	userGroup := r.Group("user")
	{
		userGroup.GET("list", api.GetUserList)
	}
}
