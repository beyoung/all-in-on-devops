package observability

import (
	"os"

	"github.com/rs/zerolog"
)

// InitLogger creates a structured JSON logger with the service name attached.
func InitLogger(serviceName string) zerolog.Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
	return zerolog.New(os.Stdout).
		With().
		Timestamp().
		Str("service", serviceName).
		Logger()
}
