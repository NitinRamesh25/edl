package cli

import (
	"fmt"
	"math"
	"os"

	"github.com/NitinRamesh25/edl/internal/edl"
	"github.com/NitinRamesh25/edl/internal/tui"
	"github.com/NitinRamesh25/edl/internal/yt"
	"github.com/spf13/cobra"
)

func NewConvertYTCmd(deps AppDeps) *cobra.Command {
	var (
		filePath string
		fps      float64
		rebase   bool
		copyClip bool
		pick     bool
	)

	cmd := &cobra.Command{
		Use:   "yt",
		Short: "Convert a DaVinci Resolve marker EDL into YouTube timestamps",
		RunE: func(cmd *cobra.Command, _ []string) error {
			printer := printerFor(deps)

			if filePath == "" {
				err := fmt.Errorf("--file is required (example: edl convert yt --file scenes.edl)")
				printer.Error(err.Error())
				return err
			}
			if fps <= 0 || math.IsNaN(fps) || math.IsInf(fps, 0) {
				err := fmt.Errorf("invalid --fps %v; pass a positive rate such as 24, 29.97, or 60", fps)
				printer.Error(err.Error())
				return err
			}

			raw, err := os.ReadFile(filePath)
			if err != nil {
				wrapped := fmt.Errorf("failed to read %s: %w", filePath, err)
				printer.Error(wrapped.Error())
				return wrapped
			}

			doc, err := edl.ParseResolveMarkerEDL(string(raw))
			if err != nil {
				printer.Error(err.Error())
				return err
			}

			fpsChanged := cmd.Flags().Changed("fps")
			frameCeiling := int(math.Ceil(fps))
			if doc.MaxFrameSeen >= frameCeiling {
				if !fpsChanged {
					printer.Warn(fmt.Sprintf(
						"max frame %d in EDL is >= default %.0f fps; pass --fps 120 or verify your timeline rate",
						doc.MaxFrameSeen, fps,
					))
				} else {
					printer.Warn(fmt.Sprintf(
						"max frame %d exceeds frame ceiling for %.3g fps; timestamps may drift",
						doc.MaxFrameSeen, fps,
					))
				}
			}

			built, err := yt.BuildChapters(doc, yt.Options{
				FPS:    fps,
				Rebase: rebase,
			})
			if err != nil {
				printer.Error(err.Error())
				return err
			}

			chapters := built.Chapters
			if pick {
				pickerFn := deps.Picker
				if pickerFn == nil {
					pickerFn = tui.PickChapters
				}
				picked, ok, err := pickerFn(chapters)
				if err != nil {
					printer.Error(fmt.Sprintf("interactive picker failed: %v", err))
					return err
				}
				if !ok {
					printer.Warn("cancelled interactive selection; no timestamps emitted")
					return nil
				}
				chapters = picked
			}

			output := yt.FormatLines(chapters)
			if err := printer.Chapters(output); err != nil {
				printer.Error(err.Error())
				return err
			}

			for _, w := range yt.ValidateChapters(chapters, rebase) {
				printer.Warn(w)
			}

			if copyClip {
				if deps.Clipboard == nil {
					err := fmt.Errorf("clipboard writer unavailable; pipe stdout to pbcopy, wl-copy, or xclip")
					printer.Error(err.Error())
					return err
				}
				if err := deps.Clipboard.WriteAll(output); err != nil {
					printer.Error(fmt.Sprintf("failed to copy to clipboard: %v", err))
					return err
				}
				enabledCount := countEnabled(chapters)
				printer.Success(fmt.Sprintf("Copied %d YouTube timestamps to clipboard", enabledCount))
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&filePath, "file", "", "Path to DaVinci Resolve marker EDL file")
	cmd.Flags().Float64Var(&fps, "fps", 60, "Timeline frame rate (e.g. 23.976, 24, 29.97, 60)")
	cmd.Flags().BoolVar(&rebase, "rebase", false, "Shift timestamps so the first marker starts at 0:00")
	cmd.Flags().BoolVar(&copyClip, "copy", false, "Copy timestamps to clipboard while still printing to stdout")
	cmd.Flags().BoolVarP(&pick, "pick", "i", false, "Interactively toggle and rename markers before output")

	return cmd
}

func countEnabled(chapters []edl.Chapter) int {
	n := 0
	for _, c := range chapters {
		if c.Enabled {
			n++
		}
	}
	return n
}
