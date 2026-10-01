package bitacora

import (
	"log/slog"
	"os"
)

func Nueva(esProduccion bool) *slog.Logger {
	if esProduccion {
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}
