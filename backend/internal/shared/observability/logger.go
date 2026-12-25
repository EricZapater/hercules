package observability

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// ParseLogLevel converteix una cadena ("debug", "info", "warn", "error") a slog.Level.
func ParseLogLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// NewLogger crea un *slog.Logger estructurat (JSON per defecte o text per desenvolupament local)
// amb els atributs base service i env.
func NewLogger(w io.Writer, service, env, format, level string) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	opts := &slog.HandlerOptions{
		Level: ParseLogLevel(level),
	}

	var handler slog.Handler
	if strings.EqualFold(strings.TrimSpace(format), "text") {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}

	return slog.New(handler).With(
		slog.String("service", service),
		slog.String("env", env),
	)
}

// InitLogger inicialitza el logger estructurat global i redirigeix log.* estàndard cap a slog.
func InitLogger(env, format, level string) *slog.Logger {
	logger := NewLogger(os.Stdout, "hercules-backend", env, format, level)
	slog.SetDefault(logger)
	return logger
}
