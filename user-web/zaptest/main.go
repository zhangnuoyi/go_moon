package main

import (
	"go.uber.org/zap"
)

func main() {
	//logger, _ := zap.NewProduction() //生产环境
	logger, _ := zap.NewDevelopment() //开发环境
	defer logger.Sync()               // 开发环境需要手动调用 Sync 方法刷新日志
	sugar := logger.Sugar()           // 开发环境推荐使用 Sugar 日志
	sugar.Infow("Hello, World!", "key", "value")

	sugar.Infof("Hello, World! %s", "zap")
}
