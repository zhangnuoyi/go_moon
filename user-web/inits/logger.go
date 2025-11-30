package inits

import (
	"os"

	"github.com/mattn/go-colorable"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func InitLogger() *zap.Logger {
	// 配置编码器
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // 启用彩色级别输出

	// 配置输出
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)

	// 在Windows系统上使用colorable包装标准输出，确保颜色正确显示
	var writer zapcore.WriteSyncer
	if os.Getenv("TERM") == "dumb" || os.Getenv("COLORTERM") == "" {
		writer = zapcore.AddSync(colorable.NewColorableStdout())
	} else {
		writer = zapcore.AddSync(os.Stdout)
	}

	// 创建Core
	core := zapcore.NewCore(
		consoleEncoder,
		writer,
		zapcore.DebugLevel,
	)

	// 创建Logger
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	zap.ReplaceGlobals(logger) // 替换全局日志实例

	return logger
}
