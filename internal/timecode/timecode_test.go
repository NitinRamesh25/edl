package timecode_test

import (
	"testing"
	"time"

	"github.com/NitinRamesh25/edl/internal/timecode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAndFormatYouTube(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		fps     float64
		wantDur time.Duration
		wantYT  string
		wantDF  bool
		wantErr bool
	}{
		{
			name:    "zero ndf 60fps",
			raw:     "00:00:00:00",
			fps:     60,
			wantDur: 0,
			wantYT:  "0:00",
		},
		{
			name:    "minutes and frames 60fps",
			raw:     "00:05:04:30",
			fps:     60,
			wantDur: 5*time.Minute + 4*time.Second + 500*time.Millisecond,
			wantYT:  "5:04",
		},
		{
			name:    "over one hour",
			raw:     "01:02:03:00",
			fps:     60,
			wantDur: time.Hour + 2*time.Minute + 3*time.Second,
			wantYT:  "1:02:03",
		},
		{
			name:    "drop frame semicolon",
			raw:     "00:01:00;02",
			fps:     29.97,
			wantDur: 60*time.Second + 60*time.Millisecond,
			wantYT:  "1:00",
			wantDF:  true,
		},
		{
			name:    "invalid format",
			raw:     "00:00:00",
			fps:     60,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := timecode.Parse(tc.raw)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantDF, parsed.DropFrame)

			dur, err := timecode.ToDuration(parsed, tc.fps)
			require.NoError(t, err)
			assert.InDelta(t, float64(tc.wantDur), float64(dur), float64(50*time.Millisecond))
			assert.Equal(t, tc.wantYT, timecode.FormatYouTube(dur))
		})
	}
}
