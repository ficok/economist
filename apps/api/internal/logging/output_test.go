package logging

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyOutputRotatesAndAppends(t *testing.T) {
	dir := t.TempDir()
	var terminal bytes.Buffer
	now := time.Date(2026, 12, 28, 23, 59, 0, 0, time.UTC)
	output := &dailyOutput{directory: dir, terminal: &terminal, now: func() time.Time { return now }}
	t.Cleanup(func() { _ = output.Close() })

	write := func(line string) {
		t.Helper()
		if _, err := io.WriteString(output, line); err != nil {
			t.Fatal(err)
		}
	}
	write("first\n")
	now = now.Add(time.Minute)
	write("second\n")
	if err := output.Close(); err != nil {
		t.Fatal(err)
	}

	reopened := &dailyOutput{directory: dir, terminal: &terminal, now: func() time.Time { return now }}
	t.Cleanup(func() { _ = reopened.Close() })
	if _, err := io.WriteString(reopened, "third\n"); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]string{
		"economist-api-2026-12-28.log": "first\n",
		"economist-api-2026-12-29.log": "second\nthird\n",
	} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s contains %q, want %q", name, got, want)
		}
	}
	if got := terminal.String(); got != "first\nsecond\nthird\n" {
		t.Errorf("terminal output = %q", got)
	}
}

func TestDailyOutputKeepsTerminalAvailableAfterFileFailure(t *testing.T) {
	dir := t.TempDir()
	var terminal, diagnostics bytes.Buffer
	now := time.Date(2026, 12, 28, 23, 59, 0, 0, time.UTC)
	output := &dailyOutput{
		directory: dir, terminal: &terminal, now: func() time.Time { return now },
		diagnostic: slog.New(slog.NewTextHandler(&diagnostics, nil)),
	}
	t.Cleanup(func() { _ = output.Close() })

	nextFile := filepath.Join(dir, "economist-api-2026-12-29.log")
	if err := os.Mkdir(nextFile, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"before\n", "during\n"} {
		if _, err := io.WriteString(output, line); err != nil {
			t.Fatal(err)
		}
		now = now.Add(time.Minute)
	}
	if err := os.Remove(nextFile); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(output, "after\n"); err != nil {
		t.Fatal(err)
	}
	if terminal.String() != "before\nduring\nafter\n" || !bytes.Contains(diagnostics.Bytes(), []byte("open_daily_file")) {
		t.Errorf("terminal = %q, diagnostics = %q", &terminal, &diagnostics)
	}
	recovered, err := os.ReadFile(nextFile)
	if err != nil || string(recovered) != "after\n" {
		t.Errorf("recovered file contains %q, error = %v", recovered, err)
	}
}
