package main

import (
	// 导入 router 包
	inits "go_moon/user-web/inits"
	//导入 zap 日志包
	"go.uber.org/zap"
)

func main() {
	// 1.初始化日志
	inits.InitLogger()
	// 2.初始化路由
	router := inits.Router()

	if err := router.Run(":8080"); err != nil {
		zap.S().Panicf("Failed to run server: %v", err)
	}

}
