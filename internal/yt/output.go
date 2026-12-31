package yt

import (
	"fmt"
	"io"
)

const (
	ansiReset      = "\x1b[0m"
	ansiGreen      = "\x1b[32m"
	ansiDarkOrange = "\x1b[38;5;208m"
	ansiRed        = "\x1b[31m"
)

type Printer struct {
	Stdout io.Writer
	Stderr io.Writer
	Color  bool
}

func (p Printer) Chapters(text string) error {
	if text == "" {
		return nil
	}
	_, err := fmt.Fprintln(p.Stdout, text)
	return err
}

func (p Printer) Success(msg string) {
	p.writeStatus(ansiGreen, "✓ "+msg)
}

func (p Printer) Warn(msg string) {
	p.writeStatus(ansiDarkOrange, "⚠ "+msg)
}

func (p Printer) Error(msg string) {
	p.writeStatus(ansiRed, "✗ "+msg)
}

func (p Printer) writeStatus(color, line string) {
	if p.Color {
		_, _ = fmt.Fprintf(p.Stderr, "%s%s%s\n", color, line, ansiReset)
		return
	}
	_, _ = fmt.Fprintln(p.Stderr, line)
}
