// Package logx is a thin structured-logging seam over the standard library's
// log/slog. It gives us JSON logs with consistent fields and a single place to
// later plug in an error tracker (e.g. Sentry) without touching call sites.
//
// Existing log.Printf calls keep working; migrate hot paths (auth, payment,
// panic recovery) to logx first.
package logx

import (
	"log/slog"
	"os"
	"runtime/debug"
)

var logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

// With returns a logger pre-tagged with the given key/values (e.g. the service name).
func With(args ...any) *slog.Logger { return logger.With(args...) }

func Info(msg string, args ...any)  { logger.Info(msg, args...) }
func Warn(msg string, args ...any)  { logger.Warn(msg, args...) }
func Error(msg string, args ...any) { logger.Error(msg, args...) }

// Recover logs a recovered panic together with its stack. Call it from a
// deferred recover(). `where` identifies the site (e.g. "bot.update",
// "webapp.serve GET /app/api/...").
//
// This is the single hook where an error tracker would be notified in future.
func Recover(where string, rec any) {
	logger.Error("panic recovered",
		"where", where,
		"panic", rec,
		"stack", string(debug.Stack()),
	)
}
