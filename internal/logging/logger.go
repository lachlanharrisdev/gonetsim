// Package logging builds the process-wide slog logger. Human output is
// message-only - no key=value fields, ever - and plain text with no colour or
// styling; the same events are emitted machine-readable with --log-format json.
package logging

import (
	"errors"
	"log/slog"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
)

// New returns the root logger. level is one of debug, info, warn, error
// (default info); format is "text" (default) or "json". Unknown values are
// rejected so a mistyped flag cannot silently change what gets logged.
func New(level, format string) (*slog.Logger, error) {
	lvl, err := parseLevel(level)
	if err != nil {
		return nil, err
	}
	opts := log.Options{
		Level:           log.Level(lvl),
		ReportTimestamp: true,
		TimeFormat:      "15:04:05",
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "text":
		lg := log.NewWithOptions(os.Stderr, opts)
		lg.SetStyles(textStyles())
		return slog.New(lg), nil
	case "json":
		opts.Formatter = log.JSONFormatter
		return slog.New(log.NewWithOptions(os.Stderr, opts)), nil
	default:
		return nil, errors.New("log format must be \"text\" or \"json\"")
	}
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, errors.New("log level must be debug, info, warn or error")
	}
}

// textStyles uses full uppercase level labels padded to a fixed five-character
// column so messages align. No colour, bold or faint: output is plain text
// everywhere, on a terminal or not.
func textStyles() *log.Styles {
	s := log.DefaultStyles()
	s.Timestamp = lipgloss.NewStyle()
	s.Caller = lipgloss.NewStyle()
	s.Prefix = lipgloss.NewStyle()
	s.Message = lipgloss.NewStyle()
	s.Key = lipgloss.NewStyle()
	s.Separator = lipgloss.NewStyle()
	s.Levels = map[log.Level]lipgloss.Style{
		log.DebugLevel: lipgloss.NewStyle().SetString("DEBUG").Width(5),
		log.InfoLevel:  lipgloss.NewStyle().SetString("INFO").Width(5),
		log.WarnLevel:  lipgloss.NewStyle().SetString("WARN").Width(5),
		log.ErrorLevel: lipgloss.NewStyle().SetString("ERROR").Width(5),
	}
	return s
}
