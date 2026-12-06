package desktop

import (
	"context"
	"log/slog"
	"regexp"
)

// FrontendLog carries event identifiers and correlation data from the WebView.
type FrontendLog struct {
	Level     string `json:"level"`
	Event     string `json:"event"`
	Operation string `json:"operation,omitempty"`
	TaskID    uint64 `json:"taskId,omitempty"`
}

var logIdentifier = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func (s *Service) ReportFrontendLog(ctx context.Context, record FrontendLog) {
	if s.logger == nil || !logIdentifier.MatchString(record.Event) {
		return
	}
	var level slog.Level
	switch record.Level {
	case "warning":
		level = slog.LevelWarn
	case "error", "fatal":
		level = slog.LevelError
	default:
		return
	}
	attrs := []slog.Attr{slog.String("component", "frontend"), slog.String("event", record.Event)}
	if logIdentifier.MatchString(record.Operation) {
		attrs = append(attrs, slog.String("operation", record.Operation))
	}
	if record.TaskID != 0 {
		attrs = append(attrs, slog.Uint64("desktop_task_id", record.TaskID))
	}
	s.logger.LogAttrs(ctx, level, "Frontend diagnostic", attrs...)
}
