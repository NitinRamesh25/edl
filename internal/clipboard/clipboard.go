package clipboard

import (
	"fmt"
	"runtime"

	atotto "github.com/atotto/clipboard"
)

type Writer interface {
	WriteAll(text string) error
}

type SystemWriter struct{}

func (SystemWriter) WriteAll(text string) error {
	if err := atotto.WriteAll(text); err != nil {
		return fmt.Errorf("%w (fallback: pipe stdout to %s)", err, fallbackCommand())
	}
	return nil
}

func fallbackCommand() string {
	switch runtime.GOOS {
	case "darwin":
		return "pbcopy"
	case "windows":
		return "clip"
	default:
		return "wl-copy or xclip -selection clipboard"
	}
}
