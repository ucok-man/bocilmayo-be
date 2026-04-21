package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type envelope map[string]any

func (app *application) SortColumn(value string) string {
	column := strings.TrimPrefix(value, "-")
	return column
}

func (app *application) SortDirection(value string) string {
	var direction string

	if strings.HasPrefix(value, "-") {
		direction = "DESC"
	} else {
		direction = "ASC"
	}
	return direction

}

func (app *application) PageOffset(page, pageSize int) int {
	offset := (page - 1) * pageSize
	return offset
}

func (app *application) background(fn func()) {
	app.wg.Add(1)

	go func() {
		defer app.wg.Done()

		defer func() {
			if err := recover(); err != nil {
				app.logError(2, "Background goroutine panic", slog.Any("error", err), slog.Any("stack", app.captureStack()))
			}
		}()

		fn()
	}()
}

// logError logs at ERROR level. skip controls how many additional call frames
// to skip above logError itself so the source points to the intended caller.
// Pass skip=1 to point to logError's direct caller, skip=2 to its caller's caller, etc.
// In non-production environments, any "stack_trace" attribute is printed directly
// to stdout with real newlines so it is human-readable in the terminal.
func (app *application) logError(skip int, msg string, attrs ...slog.Attr) {
	var pcs [1]uintptr
	runtime.Callers(skip+1, pcs[:])
	r := slog.NewRecord(time.Now(), slog.LevelError, msg, pcs[0])

	if app.config.Env != "production" {
		// Separate stack_trace so it can be printed with real newlines.
		var stackLines []string
		for _, attr := range attrs {
			if attr.Key == "stack_trace" {
				if lines, ok := attr.Value.Any().([]string); ok {
					stackLines = lines
					continue
				}
			}
			r.AddAttrs(attr)
		}
		_ = app.logger.Handler().Handle(context.Background(), r)
		if len(stackLines) > 0 {
			fmt.Fprintln(os.Stdout, strings.Join(stackLines, "\n"))
		}
		return
	}

	r.AddAttrs(attrs...)
	_ = app.logger.Handler().Handle(context.Background(), r)
}

// formatStack formats a raw []byte stack (e.g. from runtime.Stack or
// middleware.PanicStackError.Stack) as []StackFrame (production) or a
// []string of lines (non-production, avoids escape-char clutter in text logs).
func (app *application) formatStack(stack []byte) any {
	if app.config.Env == "production" {
		return parseStackFrames(stack)
	}
	return strings.Split(strings.TrimSpace(string(stack)), "\n")
}

// captureStack captures the current goroutine stack and formats it via formatStack.
func (app *application) captureStack() any {
	buf := make([]byte, 4<<10)
	buf = buf[:runtime.Stack(buf, false)]
	return app.formatStack(buf)
}

// StackFrame represents a single Go runtime stack frame.
type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

// panicOrigin finds the first application frame in a raw stack trace —
// i.e. the function that called panic(), skipping runtime and vendor frames.
func panicOrigin(stack []byte) string {
	lines := strings.Split(strings.TrimSpace(string(stack)), "\n")
	// Look for the frame right after "panic(" in the stack.
	panicIdx := -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "panic(") {
			panicIdx = i
			break
		}
	}
	if panicIdx == -1 {
		return ""
	}
	// Skip the panic() function line and its file line (2 lines),
	// then read the next function + file pair.
	for i := panicIdx + 2; i+1 < len(lines); i += 2 {
		funcLine := strings.TrimSpace(lines[i])
		fileLine := strings.TrimSpace(lines[i+1])
		// Skip vendor and stdlib frames.
		if strings.Contains(fileLine, "/vendor/") || strings.Contains(fileLine, "/usr/local/go/") {
			continue
		}
		if idx := strings.IndexByte(funcLine, '('); idx != -1 {
			funcLine = funcLine[:idx]
		}
		// Strip offset annotation.
		if spaceIdx := strings.IndexByte(fileLine, ' '); spaceIdx != -1 {
			fileLine = fileLine[:spaceIdx]
		}
		return funcLine + " " + fileLine
	}
	return ""
}

// parseStackFrames parses the raw []byte output of runtime.Stack into structured
// StackFrame values. Only frames from the first (panicking) goroutine are returned.
func parseStackFrames(stack []byte) []StackFrame {
	lines := strings.Split(strings.TrimSpace(string(stack)), "\n")
	var frames []StackFrame

	// Skip goroutine header line: "goroutine N [status]:"
	i := 1
	for i < len(lines) {
		line := lines[i]

		// Blank line or new goroutine header signals end of this goroutine block.
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "goroutine ") {
			break
		}

		// Function name line: strip argument list.
		funcName := line
		if idx := strings.IndexByte(funcName, '('); idx != -1 {
			funcName = funcName[:idx]
		}
		i++

		// File line (tab-indented): "/path/file.go:42 +0x1f3".
		var file string
		var lineNum int
		if i < len(lines) {
			fileLine := strings.TrimPrefix(lines[i], "\t")
			i++
			// Strip offset and frame-pointer annotations (" +0x1f3 fp=...").
			if spaceIdx := strings.IndexByte(fileLine, ' '); spaceIdx != -1 {
				fileLine = fileLine[:spaceIdx]
			}
			// Split "file.go:42" into file and line number.
			if colonIdx := strings.LastIndexByte(fileLine, ':'); colonIdx != -1 {
				lineNum, _ = strconv.Atoi(fileLine[colonIdx+1:])
				file = fileLine[:colonIdx]
			} else {
				file = fileLine
			}
		}

		frames = append(frames, StackFrame{
			Function: funcName,
			File:     file,
			Line:     lineNum,
		})
	}

	return frames
}

func (app *application) stageTrack(fn, invoice, message string) string {
	return fmt.Sprintf("[%s] [%s]: %s", fn, invoice, message)
}

func (app *application) logWithCallerSkip(level slog.Level, message string, callerSkip int, args ...any) {
	if app.logger == nil {
		return
	}

	pcs := make([]uintptr, 1)
	pcCount := runtime.Callers(2+callerSkip, pcs)

	var pc uintptr
	if pcCount > 0 {
		pc = pcs[0]
	}

	record := slog.NewRecord(time.Now(), level, message, pc)
	record.Add(args...)

	_ = app.logger.Handler().Handle(context.Background(), record)
}

func (app *application) appendOrderLogWithTerminal(orderID int64, invoice, scope, message string) {
	if err := app.models.Orders.AppendLog(orderID, message); err != nil {
		app.logWithCallerSkip(slog.LevelWarn,
			app.stageTrack(scope, invoice, "failed to append order log"),
			1,
			slog.String("invoice", invoice),
			slog.String("order_log", message),
			slog.Any("error", err),
		)
		return
	}

	terminalMessage := app.stageTrack(scope, invoice, message)
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(message)), "[ERROR]") {
		app.logWithCallerSkip(slog.LevelError, terminalMessage, 1, slog.String("invoice", invoice))
		return
	}

	app.logWithCallerSkip(slog.LevelInfo, terminalMessage, 1, slog.String("invoice", invoice))
}

func (app *application) appendOrderLogDBOnly(orderID int64, invoice, scope, message string) {
	if err := app.models.Orders.AppendLog(orderID, message); err != nil {
		app.logWithCallerSkip(slog.LevelWarn,
			app.stageTrack(scope, invoice, "failed to append order log"),
			1,
			slog.String("invoice", invoice),
			slog.String("order_log", message),
			slog.Any("error", err),
		)
	}
}

func (app *application) appendTopupLogWihTerminal(topupId int64, invoice, scope, message string) {
	if err := app.models.Topups.AppendLog(topupId, message); err != nil {
		app.logWithCallerSkip(slog.LevelWarn,
			app.stageTrack(scope, invoice, "failed to append topup log"),
			1,
			slog.String("invoice", invoice),
			slog.String("topup_log", message),
			slog.Any("error", err),
		)
		return
	}

	terminalMessage := app.stageTrack(scope, invoice, message)
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(message)), "[ERROR]") {
		app.logWithCallerSkip(slog.LevelError, terminalMessage, 1, slog.String("invoice", invoice))
		return
	}

	app.logWithCallerSkip(slog.LevelInfo, terminalMessage, 1, slog.String("invoice", invoice))
}

func (app *application) appendTopupLogDBOnly(topupId int64, invoice, scope, message string) {
	if err := app.models.Topups.AppendLog(topupId, message); err != nil {
		app.logWithCallerSkip(slog.LevelWarn,
			app.stageTrack(scope, invoice, "failed to append topup log"),
			1,
			slog.String("invoice", invoice),
			slog.String("topup_log", message),
			slog.Any("error", err),
		)
	}
}
