package cli

import (
	"io"
	"os"

	"github.com/NitinRamesh25/edl/internal/clipboard"
	"github.com/NitinRamesh25/edl/internal/edl"
	"github.com/NitinRamesh25/edl/internal/yt"
	"github.com/spf13/cobra"
)

var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
)

type AppDeps struct {
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	Clipboard clipboard.Writer
	Picker    func([]edl.Chapter) ([]edl.Chapter, bool, error)
}

func Execute(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	deps := AppDeps{
		Stdin:     stdin,
		Stdout:    stdout,
		Stderr:    stderr,
		Clipboard: clipboard.SystemWriter{},
	}

	rootCmd := NewRootCmd(deps)
	rootCmd.SetArgs(args)
	rootCmd.SetIn(stdin)
	rootCmd.SetOut(stdout)
	rootCmd.SetErr(stderr)

	if err := rootCmd.Execute(); err != nil {
		return 1
	}
	return 0
}

func NewRootCmd(deps AppDeps) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "edl",
		Short:         "Edit Decision List (EDL) utilities",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.SetVersionTemplate(
		"edl {{.Version}} (commit: " + Commit + ", built: " + BuildDate + ")\n",
	)

	convertCmd := &cobra.Command{
		Use:   "convert",
		Short: "Convert EDL files into other formats",
	}

	convertCmd.AddCommand(NewConvertYTCmd(deps))
	rootCmd.AddCommand(convertCmd)
	return rootCmd
}

func shouldUseColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func printerFor(deps AppDeps) yt.Printer {
	return yt.Printer{
		Stdout: deps.Stdout,
		Stderr: deps.Stderr,
		Color:  shouldUseColor(deps.Stderr),
	}
}
