// Package logs provides log file management and tailing functionality.
package logs

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

// LogLine represents a single line of log output.
type LogLine struct {
	Timestamp time.Time
	Stream    string // "stdout" or "stderr"
	Line      string
}

// Tailer tails a log file and streams lines.
type Tailer struct {
	path   string
	follow bool
}

// NewTailer creates a new log tailer.
func NewTailer(path string, follow bool) *Tailer {
	return &Tailer{
		path:   path,
		follow: follow,
	}
}

// Tail tails the log file and sends lines to the output channel.
// If follow is true, it continues watching for new lines.
func (t *Tailer) Tail(ctx context.Context, output chan<- LogLine) error {
	file, err := os.Open(t.path)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case output <- LogLine{
			Timestamp: time.Now(),
			Stream:    "stdout",
			Line:      scanner.Text(),
		}:
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan log file: %w", err)
	}

	if !t.follow {
		return nil
	}

	// Follow mode: watch for new lines
	return t.followFile(ctx, file, output)
}

// followFile watches a file for new lines (like tail -f).
func (t *Tailer) followFile(ctx context.Context, file *os.File, output chan<- LogLine) error {
	scanner := bufio.NewScanner(file)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			for scanner.Scan() {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case output <- LogLine{
					Timestamp: time.Now(),
					Stream:    "stdout",
					Line:      scanner.Text(),
				}:
				}
			}

			if err := scanner.Err(); err != nil {
				if err != io.EOF {
					return fmt.Errorf("scan log file: %w", err)
				}
				// Reset scanner on EOF
				scanner = bufio.NewScanner(file)
			}
		}
	}
}


