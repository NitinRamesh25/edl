package edl_test

import (
	"strings"
	"testing"

	"github.com/NitinRamesh25/edl/internal/edl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseResolveMarkerEDL(t *testing.T) {
	sample := strings.Join([]string{
		"TITLE: fight_scenes",
		"FCM: NON-DROP FRAME",
		"",
		"001  001      V     C        00:00:00:00 00:00:00:01 00:00:00:00 00:00:00:01  ",
		" |C:ResolveColorBlue |M:Boss Fight: Vita et Mors |D:1",
		"",
		"002  001      V     C        00:05:04:37 00:05:04:38 00:05:04:37 00:05:04:38  ",
		" |C:ResolveColorBlue |M:Werewolf |D:1",
		"",
		"003  001      V     C        00:23:13:58 00:23:13:59 00:23:13:58 00:23:13:59  ",
		" |C:ResolveColorBlue |M:Bank Guard Maids |D:1",
	}, "\r\n")

	doc, err := edl.ParseResolveMarkerEDL(sample)
	require.NoError(t, err)

	assert.Equal(t, "fight_scenes", doc.Title)
	assert.Equal(t, edl.FrameCountNDF, doc.FCM)
	assert.Equal(t, 59, doc.MaxFrameSeen)
	require.Len(t, doc.Entries, 3)

	wantTitles := []string{
		"Boss Fight: Vita et Mors",
		"Werewolf",
		"Bank Guard Maids",
	}
	for i, want := range wantTitles {
		assert.Equal(t, want, doc.Entries[i].Title)
		assert.Equal(t, "ResolveColorBlue", doc.Entries[i].Color)
		assert.Equal(t, 1, doc.Entries[i].DurationFrames)
	}
}

func TestParseResolveMarkerEDL_Errors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "fcpxml rejected",
			content: `<?xml version="1.0"?><fcpxml version="1.11"></fcpxml>`,
			wantErr: "XML/FCPXML",
		},
		{
			name:    "missing header FCM",
			content: "TITLE: test\n001  001 V C 00:00:00:00 00:00:00:01 00:00:00:00 00:00:00:01\n |M:Intro\n",
			wantErr: "FCM:",
		},
		{
			name:    "missing marker comments",
			content: "TITLE: test\nFCM: NON-DROP FRAME\n001  001 V C 00:00:00:00 00:00:00:01 00:00:00:00 00:00:00:01\n",
			wantErr: "|M:",
		},
		{
			name:    "event missing title",
			content: "TITLE: test\nFCM: NON-DROP FRAME\n001  001 V C 00:00:00:00 00:00:00:01 00:00:00:00 00:00:00:01\n |C:ResolveColorBlue\n",
			wantErr: "no |M: marker comments found",
		},
		{
			name:    "comment without preceding event",
			content: "TITLE: test\nFCM: NON-DROP FRAME\n |M:Orphan\n001  001 V C 00:00:00:00 00:00:00:01 00:00:00:00 00:00:00:01\n |M:Ok\n",
			wantErr: "no preceding event",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := edl.ParseResolveMarkerEDL(tc.content)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}
