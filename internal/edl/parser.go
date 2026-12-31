package edl

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/NitinRamesh25/edl/internal/timecode"
)

func ParseResolveMarkerEDL(content string) (*Document, error) {
	if err := DetectResolveMarkerEDL(content); err != nil {
		return nil, err
	}

	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	doc := &Document{
		FCM:          FrameCountUnknown,
		SourceFormat: "davinci-resolve-marker-edl",
	}

	var current *MarkerEntry

	flush := func() error {
		if current == nil {
			return nil
		}
		if strings.TrimSpace(current.Title) == "" {
			return fmt.Errorf("line %d: event %03d missing |M: marker title", current.LineNumber, current.Index)
		}
		doc.Entries = append(doc.Entries, *current)
		current = nil
		return nil
	}

	trackMaxFrame := func(tc Timecode) {
		if tc.Frames > doc.MaxFrameSeen {
			doc.MaxFrameSeen = tc.Frames
		}
	}

	for i, rawLine := range lines {
		lineNum := i + 1
		line := strings.TrimRight(rawLine, " \t")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, "TITLE:") {
			doc.Title = strings.TrimSpace(strings.TrimPrefix(trimmed, "TITLE:"))
			continue
		}
		if strings.HasPrefix(trimmed, "FCM:") {
			fcmVal := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(trimmed, "FCM:")))
			switch {
			case strings.Contains(fcmVal, "NON-DROP"):
				doc.FCM = FrameCountNDF
			case strings.Contains(fcmVal, "DROP"):
				doc.FCM = FrameCountDF
			}
			continue
		}

		if strings.HasPrefix(trimmed, "|") {
			if current == nil {
				return nil, fmt.Errorf("line %d: marker comment %q has no preceding event", lineNum, trimmed)
			}
			parseCommentLine(trimmed, current)
			continue
		}

		fields := strings.Fields(trimmed)
		if len(fields) >= 8 && isEventIndex(fields[0]) {
			if err := flush(); err != nil {
				return nil, err
			}
			idx, _ := strconv.Atoi(fields[0])

			srcIn, err := timecode.Parse(fields[4])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNum, err)
			}
			srcOut, err := timecode.Parse(fields[5])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNum, err)
			}
			recIn, err := timecode.Parse(fields[6])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNum, err)
			}
			recOut, err := timecode.Parse(fields[7])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNum, err)
			}

			for _, tc := range []Timecode{srcIn, srcOut, recIn, recOut} {
				trackMaxFrame(tc)
			}

			current = &MarkerEntry{
				Index:      idx,
				Reel:       fields[1],
				Track:      fields[2],
				Transition: fields[3],
				SourceIn:   srcIn,
				SourceOut:  srcOut,
				RecordIn:   recIn,
				RecordOut:  recOut,
				LineNumber: lineNum,
			}
			continue
		}
	}

	if err := flush(); err != nil {
		return nil, err
	}
	if len(doc.Entries) == 0 {
		return nil, fmt.Errorf("no marker entries parsed from EDL")
	}
	return doc, nil
}

func isEventIndex(s string) bool {
	if len(s) != 3 {
		return false
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

func parseCommentLine(line string, entry *MarkerEntry) {
	// Handles pipe-delimited tokens like: |C:ResolveColorBlue |M:Boss Fight: Vita et Mors |D:1
	parts := strings.Split(line, "|")
	matchedAny := false

	for _, p := range parts {
		token := strings.TrimSpace(p)
		if token == "" {
			continue
		}
		switch {
		case strings.HasPrefix(token, "C:"):
			entry.Color = strings.TrimSpace(strings.TrimPrefix(token, "C:"))
			matchedAny = true
		case strings.HasPrefix(token, "D:"):
			durStr := strings.TrimSpace(strings.TrimPrefix(token, "D:"))
			if d, err := strconv.Atoi(durStr); err == nil {
				entry.DurationFrames = d
			}
			matchedAny = true
		case strings.HasPrefix(token, "M:"):
			// Preserve colons inside marker titles (e.g. "Boss Fight: Vita et Mors")
			title := strings.TrimSpace(strings.TrimPrefix(token, "M:"))
			// Strip trailing |C: or |D: if a single segment ever crammed them together
			if idx := strings.Index(title, " |C:"); idx >= 0 {
				title = strings.TrimSpace(title[:idx])
			}
			if idx := strings.Index(title, " |D:"); idx >= 0 {
				title = strings.TrimSpace(title[:idx])
			}
			entry.Title = title
			matchedAny = true
		}
	}

	if !matchedAny {
		entry.ExtraComments = append(entry.ExtraComments, line)
	}
}
