package notes

import (
	"fmt"
	"strconv"
	"strings"
)

// Select applies a positional selector to a filtered slice of notes.
//
// It supports 0-based Go slice syntax ("start:end", ":end", "start:") with
// start inclusive and end exclusive, and a single-item selector ("n") that
// selects exactly one note for a full detail view using 0-based indexing
// ("0" selects the first matched note). Both selector forms are 0-based.
//
// It returns the selected notes, whether a single item was chosen, and an
// error for malformed or out-of-range selectors.
func Select(notes []Note, selector string) ([]Note, bool, error) {
	if selector == "" {
		return notes, false, nil
	}

	if !strings.Contains(selector, ":") {
		idx, err := strconv.Atoi(selector)
		if err != nil || idx < 0 {
			return nil, false, fmt.Errorf("invalid selector %q: index must be a non-negative integer or slice like start:end", selector)
		}
		if idx >= len(notes) {
			return nil, false, fmt.Errorf("index %d out of range: %d note(s) matched (0-based)", idx, len(notes))
		}
		return []Note{notes[idx]}, true, nil
	}

	startStr, endStr, ok := strings.Cut(selector, ":")
	if !ok || strings.Contains(endStr, ":") {
		return nil, false, fmt.Errorf("invalid selector %q: expected slice like start:end", selector)
	}

	start, end, err := parseSliceBounds(startStr, endStr, len(notes))
	if err != nil {
		return nil, false, fmt.Errorf("invalid selector %q: %w", selector, err)
	}
	if start > len(notes) || end > len(notes) {
		return nil, false, fmt.Errorf("slice [%s] out of range: %d note(s) matched", selector, len(notes))
	}

	return notes[start:end], false, nil
}

// parseSliceBounds parses the start and end components of a slice selector,
// defaulting an empty start to 0 and an empty end to n.
func parseSliceBounds(startStr, endStr string, n int) (int, int, error) {
	start, err := parseIndex(startStr, 0)
	if err != nil {
		return 0, 0, err
	}
	end, err := parseIndex(endStr, n)
	if err != nil {
		return 0, 0, err
	}
	if start > end {
		return 0, 0, fmt.Errorf("start index %d is greater than end index %d", start, end)
	}
	return start, end, nil
}

// parseIndex parses one optional slice bound, using def when the component is empty.
func parseIndex(s string, def int) (int, error) {
	if s == "" {
		return def, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("bound %q is not a non-negative integer", s)
	}
	if v < 0 {
		return 0, fmt.Errorf("bound %d is negative", v)
	}
	return v, nil
}
