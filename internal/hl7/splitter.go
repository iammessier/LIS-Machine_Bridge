package hl7

import "strings"

func splitSegments(raw []byte) [][]string {

	rawStr := strings.ReplaceAll(string(raw), "\r\n", "\r")
	rawStr = strings.ReplaceAll(rawStr, "\n", "\r")

	lines := strings.Split(strings.TrimSpace(rawStr), "\r")

	var segments [][]string

	for _, line := range lines {

		if line == "" {
			continue
		}

		segments = append(segments, strings.Split(line, "|"))

	}

	return segments
}
