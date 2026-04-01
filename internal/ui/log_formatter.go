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
		return &hlLogFormatter{
			path:     hlPath,
			fallback: &goLogFormatter{styles: styles},
			cache:    map[string]string{},
		}
	}
	return &goLogFormatter{styles: styles}
}

type goLogFormatter struct {
	styles uiStyles
}

func (f *goLogFormatter) Name() string { return "go" }

func (f *goLogFormatter) Format(line string, stream string) string {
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
	fallback *goLogFormatter
	cache    map[string]string
}

func (f *hlLogFormatter) Name() string { return "hl" }

func (f *hlLogFormatter) Format(line string, stream string) string {
	key := stream + "\x00" + line
	if cached, ok := f.cache[key]; ok {
		return cached
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	cmd := exec.CommandContext(ctx, f.path, "-c", "-P")
	cmd.Stdin = strings.NewReader(line + "\n")
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) == 0 {
		fallback := f.fallback.Format(line, stream)
		f.cache[key] = fallback
		return fallback
	}

	rendered := strings.TrimRight(string(out), "\r\n")
	if rendered == "" {
		fallback := f.fallback.Format(line, stream)
		f.cache[key] = fallback
		return fallback
	}

	plain := strings.TrimSpace(rendered)
	if plain == strings.TrimSpace(line) {
		fallback := f.fallback.Format(line, stream)
		f.cache[key] = fallback
		return fallback
	}

	f.cache[key] = rendered
	return rendered
}
