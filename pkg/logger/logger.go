// Package logger tempat setup zerolog biar semua service log-nya seragam.
package logger

import (
	"os"
	"strings"

	"github.com/rs/zerolog"
)

// New bikin zerolog.Logger yang bisa disetel dua mode: format "console"
// yang enak dibaca mata pas lagi ngoding di lokal, atau format JSON yang
// terstruktur buat production/staging (biar gampang di-parse sama tools
// log seperti Datadog, Loki, dll).
func New(level, format string) zerolog.Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	lvl, err := zerolog.ParseLevel(strings.ToLower(level))
	if err != nil {
		lvl = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lvl)

	var writer = os.Stdout
	if strings.EqualFold(format, "console") {
		consoleWriter := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: "15:04:05"}
		return zerolog.New(consoleWriter).With().Timestamp().Caller().Logger()
	}

	return zerolog.New(writer).With().Timestamp().Logger()
}
