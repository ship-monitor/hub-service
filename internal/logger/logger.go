package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New(name string, opts ...zap.Option) (*zap.Logger, error) {
	conf := zap.NewDevelopmentConfig()
	conf.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	conf.DisableStacktrace = true

	logger, err := conf.Build(opts...)
	if err != nil {
		return nil, fmt.Errorf("build logger from config: %w", err)
	}

	return logger.Named(name), nil
}
