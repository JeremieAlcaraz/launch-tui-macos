package ui

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

type logFormatter interface {
	Format(line string, stream string) string
	Name() string
}

func newLogFormatter(styles uiStyles) logFormatter {
	hlPath, err := exec.LookPath("hl")
	if err == nil {
		return hlLogFormatter{path: hlPath, fallback: goLogFormatter{styles: styles}}
	}
	return goLogFormatter{styles: styles}
}

type goLogFormatter struct {
	styles uiStyles
}

func (f goLogFormatter) Name() string { return "go" }

func (f goLogFormatter) Format(line string, stream string) string {
	upper := strings.ToUpper(line)
	switch {
	case strings.Contains(upper, "[ERROR]"):
		return f.styles.logError.Render(line)
	case strings.Contains(upper, "[WARN]"):
		return f.styles.logWarn.Render(line)
	case strings.Contains(upper, "[DEBUG]"):
		return f.styles.logDebug.Render(line)
	case strings.Contains(upper, "[INFO]"):
		return f.styles.logInfo.Render(line)
	case stream == "stderr":
		return f.styles.logError.Render(line)
	default:
		return line
	}
}

type hlLogFormatter struct {
	path     string
	fallback goLogFormatter
}

func (f hlLogFormatter) Name() string { return "hl+go-fallback" }

func (f hlLogFormatter) Format(line string, stream string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, f.path, "-c", "-P")
	cmd.Stdin = strings.NewReader(line + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) == 0 {
		return f.fallback.Format(line, stream)
	}

	rendered := strings.TrimRight(string(out), "\r\n")
	if rendered == "" {
		return f.fallback.Format(line, stream)
	}

	plain := strings.TrimSpace(rendered)
	if plain == strings.TrimSpace(line) {
		return f.fallback.Format(line, stream)
	}
	return rendered
}
