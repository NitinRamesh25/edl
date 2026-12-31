package yt

import (
	"fmt"
	"strings"
	"time"

	"github.com/NitinRamesh25/edl/internal/edl"
	"github.com/NitinRamesh25/edl/internal/timecode"
)

type Options struct {
	FPS    float64
	Rebase bool
}

type BuildResult struct {
	Chapters []edl.Chapter
	Warnings []string
}

func BuildChapters(doc *edl.Document, opts Options) (*BuildResult, error) {
	if len(doc.Entries) == 0 {
		return nil, fmt.Errorf("EDL contains no markers")
	}

	durations := make([]time.Duration, len(doc.Entries))
	for i, entry := range doc.Entries {
		d, err := timecode.ToDuration(entry.RecordIn, opts.FPS)
		if err != nil {
			return nil, fmt.Errorf("marker %03d: %w", entry.Index, err)
		}
		durations[i] = d
	}

	var base time.Duration
	if opts.Rebase {
		base = durations[0]
	}

	chapters := make([]edl.Chapter, len(doc.Entries))
	for i, entry := range doc.Entries {
		offset := durations[i] - base
		if offset < 0 {
			offset = 0
		}
		chapters[i] = edl.Chapter{
			Index:     entry.Index,
			Offset:    offset,
			Timestamp: timecode.FormatYouTube(offset),
			Title:     strings.TrimSpace(entry.Title),
			Color:     entry.Color,
			Enabled:   true,
		}
	}

	res := &BuildResult{
		Chapters: chapters,
		Warnings: ValidateChapters(chapters, opts.Rebase),
	}
	return res, nil
}

func ValidateChapters(chapters []edl.Chapter, rebased bool) []string {
	var enabled []edl.Chapter
	for _, c := range chapters {
		if c.Enabled {
			enabled = append(enabled, c)
		}
	}

	var warnings []string
	if len(enabled) < 3 {
		warnings = append(warnings, fmt.Sprintf(
			"YouTube requires at least 3 chapters (found %d); enable more markers with --pick or add chapters manually",
			len(enabled),
		))
	}

	if len(enabled) > 0 && enabled[0].Offset > 0 {
		if !rebased {
			warnings = append(warnings, fmt.Sprintf(
				"first chapter starts at %s instead of 0:00; pass --rebase to shift the timeline to 0:00",
				enabled[0].Timestamp,
			))
		} else {
			warnings = append(warnings, fmt.Sprintf(
				"first chapter is %s after rebasing; verify your YouTube video starts at this point",
				enabled[0].Timestamp,
			))
		}
	}

	seenTitles := make(map[string]int, len(enabled))
	for i, c := range enabled {
		if len(c.Title) > 100 {
			warnings = append(warnings, fmt.Sprintf(
				"chapter %q is %d chars (YouTube recommends <= 100); shorten it or edit via --pick",
				c.Title, len(c.Title),
			))
		}
		if prevIdx, dup := seenTitles[c.Title]; dup {
			warnings = append(warnings, fmt.Sprintf(
				"duplicate chapter title %q (matches chapter #%d); consider disambiguating with --pick",
				c.Title, prevIdx+1,
			))
		} else {
			seenTitles[c.Title] = i
		}

		if i > 0 {
			gap := c.Offset - enabled[i-1].Offset
			if gap < 10*time.Second {
				warnings = append(warnings, fmt.Sprintf(
					"chapter %q is only %s after %q (YouTube requires >= 10s); merge or toggle off with --pick",
					c.Title, gap.Round(time.Millisecond), enabled[i-1].Title,
				))
			}
		}
	}

	return warnings
}

func FormatLines(chapters []edl.Chapter) string {
	var lines []string
	for _, c := range chapters {
		if !c.Enabled {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %s", c.Timestamp, c.Title))
	}
	return strings.Join(lines, "\n")
}
