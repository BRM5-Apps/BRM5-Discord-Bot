package logger

import (
	"strings"

	"go.uber.org/zap"
)

func New(environment string) (*zap.Logger, error) {
	if strings.EqualFold(environment, "prod") || strings.EqualFold(environment, "production") {
		cfg := zap.NewProductionConfig()
		cfg.OutputPaths = []string{"stdout"}
		cfg.ErrorOutputPaths = []string{"stderr"}
		return cfg.Build()
	}

	cfg := zap.NewDevelopmentConfig()
	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stderr"}
	return cfg.Build()
}
