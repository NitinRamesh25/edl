package timecode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

type Timecode struct {
	Hours     int
	Minutes   int
	Seconds   int
	Frames    int
	DropFrame bool
	Raw       string
}

func Parse(raw string) (Timecode, error) {
	trimmed := strings.TrimSpace(raw)
	dropFrame := strings.Contains(trimmed, ";")
	normalized := strings.ReplaceAll(trimmed, ";", ":")

	parts := strings.Split(normalized, ":")
	if len(parts) != 4 {
		return Timecode{}, fmt.Errorf("invalid timecode %q: expected HH:MM:SS:FF", raw)
	}

	vals := make([]int, 4)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return Timecode{}, fmt.Errorf("invalid timecode %q: bad component %q", raw, p)
		}
		vals[i] = n
	}

	if vals[1] > 59 || vals[2] > 59 {
		return Timecode{}, fmt.Errorf("invalid timecode %q: minutes/seconds must be < 60", raw)
	}

	return Timecode{
		Hours:     vals[0],
		Minutes:   vals[1],
		Seconds:   vals[2],
		Frames:    vals[3],
		DropFrame: dropFrame,
		Raw:       trimmed,
	}, nil
}

func ToDuration(tc Timecode, fps float64) (time.Duration, error) {
	if fps <= 0 || math.IsNaN(fps) || math.IsInf(fps, 0) {
		return 0, fmt.Errorf("invalid fps %v: must be > 0", fps)
	}

	nominalFPS := int(math.Round(fps))
	totalFrames := (((tc.Hours*60+tc.Minutes)*60 + tc.Seconds) * nominalFPS) + tc.Frames

	if tc.DropFrame && (nominalFPS == 30 || nominalFPS == 60) {
		dropPerMin := 2
		if nominalFPS == 60 {
			dropPerMin = 4
		}
		totalMinutes := tc.Hours*60 + tc.Minutes
		dropped := dropPerMin * (totalMinutes - totalMinutes/10)
		totalFrames -= dropped
		if totalFrames < 0 {
			totalFrames = 0
		}
	}

	seconds := float64(totalFrames) / fps
	return time.Duration(math.Round(seconds * float64(time.Second))), nil
}

func FormatYouTube(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	totalSec := int(d.Seconds())
	hours := totalSec / 3600
	minutes := (totalSec % 3600) / 60
	seconds := totalSec % 60

	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}
