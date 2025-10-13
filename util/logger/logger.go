package logger

import (
	"io"
	"os"

	"github.com/rs/zerolog"

	"myapp/config"
)

// New creates a new logger
func New(cfg *config.Conf) *zerolog.Logger {
	logLevel := zerolog.InfoLevel
	if cfg.Server.Debug {
		logLevel = zerolog.TraceLevel
	}

	zerolog.SetGlobalLevel(logLevel)

	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	return &logger
}

// NopCloser is a no-op closer that can be used when no cleanup is needed
type NopCloser struct {
	io.Writer
}

func (NopCloser) Close() error { return nil }
