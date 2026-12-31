package edl

import (
	"errors"
	"regexp"
	"strings"
)

var eventLineRe = regexp.MustCompile(`^\d{3}\s+\S+\s+\S+\s+\S+\s+\S+\s+\S+\s+\S+\s+\S+`)

func DetectResolveMarkerEDL(content string) error {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var (
		hasFCM      bool
		hasEvent    bool
		hasMarker   bool
		looksLikeXM bool
	)

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "<?xml") || strings.HasPrefix(trimmed, "<fcpxml") || strings.HasPrefix(trimmed, "<xmeml") {
			looksLikeXM = true
		}
		if strings.HasPrefix(trimmed, "FCM:") {
			hasFCM = true
		}
		if eventLineRe.MatchString(trimmed) {
			hasEvent = true
		}
		if strings.Contains(trimmed, "|M:") {
			hasMarker = true
		}
	}

	if looksLikeXM {
		return errors.New("unsupported format: XML/FCPXML detected; export a DaVinci Resolve EDL with markers instead")
	}
	if !hasFCM || !hasEvent {
		return errors.New("unsupported EDL format: expected DaVinci Resolve EDL headers (FCM:) and numbered events")
	}
	if !hasMarker {
		return errors.New("unsupported EDL: no |M: marker comments found; export markers from DaVinci Resolve (Markers -> EDL)")
	}
	return nil
}
