package yt_test

import (
	"strings"
	"testing"

	"github.com/NitinRamesh25/edl/internal/edl"
	"github.com/NitinRamesh25/edl/internal/timecode"
	"github.com/NitinRamesh25/edl/internal/yt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustTC(t *testing.T, raw string) edl.Timecode {
	t.Helper()
	tc, err := timecode.Parse(raw)
	require.NoError(t, err)
	return tc
}

func TestBuildChapters_RebaseAndWarnings(t *testing.T) {
	doc := &edl.Document{
		Title: "sample",
		Entries: []edl.MarkerEntry{
			{Index: 1, Title: "Intro", RecordIn: mustTC(t, "00:01:00:00")},
			{Index: 2, Title: "Short Gap", RecordIn: mustTC(t, "00:01:05:00")},
			{Index: 3, Title: "Intro", RecordIn: mustTC(t, "00:02:00:00")},
		},
	}

	noRebase, err := yt.BuildChapters(doc, yt.Options{FPS: 60, Rebase: false})
	require.NoError(t, err)
	assert.Equal(t, "1:00", noRebase.Chapters[0].Timestamp)

	joined := strings.Join(noRebase.Warnings, "\n")
	for _, want := range []string{"instead of 0:00", "requires >= 10s", "duplicate chapter title"} {
		assert.Contains(t, joined, want)
	}

	rebased, err := yt.BuildChapters(doc, yt.Options{FPS: 60, Rebase: true})
	require.NoError(t, err)
	assert.Equal(t, "0:00", rebased.Chapters[0].Timestamp)
	assert.Equal(t, "0:05", rebased.Chapters[1].Timestamp)
}

func TestValidateChapters_FewerThanThree(t *testing.T) {
	chapters := []edl.Chapter{
		{Index: 1, Timestamp: "0:00", Title: "One", Enabled: true},
		{Index: 2, Timestamp: "1:00", Title: "Two", Enabled: true},
	}
	warnings := yt.ValidateChapters(chapters, true)
	require.NotEmpty(t, warnings)
	assert.Contains(t, warnings[0], "at least 3 chapters")
}
