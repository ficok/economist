package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Open configures the same record format for the terminal and the UTC daily files.
func Open(format, directory string) (*slog.Logger, io.Closer, error) {
	var handler func(io.Writer, *slog.HandlerOptions) slog.Handler
	switch format {
	case "", "text":
		handler = func(w io.Writer, opts *slog.HandlerOptions) slog.Handler { return slog.NewTextHandler(w, opts) }
	case "json":
		handler = func(w io.Writer, opts *slog.HandlerOptions) slog.Handler { return slog.NewJSONHandler(w, opts) }
	default:
		return nil, nil, fmt.Errorf("LOG_FORMAT must be text or json")
	}

	if directory == "" {
		directory = "logs"
	}
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}

	output := &dailyOutput{
		directory: directory,
		terminal:  os.Stdout,
		now:       time.Now,
		diagnostic: slog.New(handler(os.Stderr, nil)).With(
			"component", "server.logging", "pid", os.Getpid(),
		),
	}
	if err := output.rotate(output.now().UTC().Format(time.DateOnly)); err != nil {
		return nil, nil, fmt.Errorf("open daily log file: %w", err)
	}

	opts := &slog.HandlerOptions{ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
		if attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
			return slog.Time(attr.Key, attr.Value.Time().UTC())
		}
		return attr
	}}
	return slog.New(handler(output, opts)).With("pid", os.Getpid()), output, nil
}

type dailyOutput struct {
	mu         sync.Mutex
	directory  string
	terminal   io.Writer
	now        func() time.Time
	diagnostic *slog.Logger
	date       string
	file       *os.File
	retryAt    time.Time
}

func (o *dailyOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	n, terminalErr := o.terminal.Write(p)
	now := o.now().UTC()
	if now.Before(o.retryAt) {
		return n, terminalErr
	}

	date := now.Format(time.DateOnly)
	if err := o.rotate(date); err != nil {
		o.reportFailure(now, "open_daily_file", err)
		return n, terminalErr
	}
	if _, err := o.file.Write(p); err != nil {
		o.reportFailure(now, "write_daily_file", err)
		return n, terminalErr
	}
	o.retryAt = time.Time{}
	return n, terminalErr
}

func (o *dailyOutput) rotate(date string) error {
	if o.file != nil && o.date == date {
		return nil
	}
	file, err := os.OpenFile(filepath.Join(o.directory, "economist-api-"+date+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	if o.file != nil {
		if err := o.file.Close(); err != nil {
			o.diagnostic.LogAttrs(context.Background(), slog.LevelError, "close_daily_file", slog.String("error", err.Error()))
		}
	}
	o.file, o.date = file, date
	return nil
}

func (o *dailyOutput) reportFailure(now time.Time, operation string, err error) {
	o.retryAt = now.Add(time.Minute)
	o.diagnostic.LogAttrs(context.Background(), slog.LevelError, operation,
		slog.String("outcome", "failed"), slog.String("error", err.Error()))
}

func (o *dailyOutput) Close() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.file == nil {
		return nil
	}
	err := o.file.Close()
	o.file = nil
	return err
}
