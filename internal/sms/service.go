package sms

import (
	"github.com/rs/zerolog"
)

// Service defines the interface for SMS sending functionality
type Service interface {
	Send(to, message string) error
}

// LoggingService is a mock SMS service that logs messages to console
// This is used for development/testing before integrating with real providers like eskiz.uz
type LoggingService struct {
	logger *zerolog.Logger
}

// NewLoggingService creates a new logging SMS service
func NewLoggingService(logger *zerolog.Logger) Service {
	return &LoggingService{
		logger: logger,
	}
}

// Send logs the SMS message to console instead of actually sending it
func (s *LoggingService) Send(to, message string) error {
	s.logger.Info().
		Str("phone", to).
		Str("message", message).
		Msg("SMS sent (mock)")

	return nil
}