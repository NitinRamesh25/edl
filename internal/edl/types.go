package edl

import (
	"time"

	"github.com/NitinRamesh25/edl/internal/timecode"
)

type FrameCountMode string

const (
	FrameCountUnknown FrameCountMode = "UNKNOWN"
	FrameCountNDF     FrameCountMode = "NON-DROP"
	FrameCountDF      FrameCountMode = "DROP"
)

type Timecode = timecode.Timecode

type MarkerEntry struct {
	Index          int
	Reel           string
	Track          string
	Transition     string
	SourceIn       Timecode
	SourceOut      Timecode
	RecordIn       Timecode
	RecordOut      Timecode
	Color          string
	Title          string
	DurationFrames int
	ExtraComments  []string
	LineNumber     int
}

type Document struct {
	Title        string
	FCM          FrameCountMode
	SourceFormat string
	MaxFrameSeen int
	Entries      []MarkerEntry
}

type Chapter struct {
	Index     int
	Offset    time.Duration
	Timestamp string
	Title     string
	Color     string
	Enabled   bool
}
