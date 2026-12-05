package notes

import (
	"fmt"
	"strconv"
	"strings"

)

// Select returns the selected subset of notes based on a selector string.
// The selector can be:
//   - empty: returns all notes, single=false
//   - integer index (0-based): returns a single-element slice, single=true
//   - Go slice expression (start:end, :end, start:): returns the sliced subset, single=false
//
// It returns an error for invalid syntax or out-of-range indices.
func Select(notes []Note, selector string) ([]Note, bool, error) {
	if selector == "" {
		return notes, false, nil
	}

	// Try to parse as a single integer index
	idx, err := strconv.Atoi(selector)
	if err == nil {
		// Valid integer: treat as single-item selection
		if idx < 0 || idx >= len(notes) {
			return nil, false, fmt.Errorf("index %d out of range [0, %d)", idx, len(notes))
		}
		return []Note{notes[idx]}, true, nil
	}

	// Try to parse as a slice expression
	parts := strings.Split(selector, ":")
	if len(parts) != 2 {
		return nil, false, fmt.Errorf("invalid selector %q: expected integer index or Go slice expression (start:end)", selector)
	}

	startStr, endStr := parts[0], parts[1]

	// Parse start
	var start int
	if startStr == "" {
		start = 0
	} else {
		var err error
		start, err = strconv.Atoi(startStr)
		if err != nil {
			return nil, false, fmt.Errorf("invalid slice start %q: %w", startStr, err)
		}
		if start < 0 {
			return nil, false, fmt.Errorf("slice start %d cannot be negative", start)
		}
		if start > len(notes) {
			return nil, false, fmt.Errorf("slice start %d out of range [0, %d]", start, len(notes))
		}
	}

	// Parse end
	var end int
	if endStr == "" {
		end = len(notes)
	} else {
		var err error
		end, err = strconv.Atoi(endStr)
		if err != nil {
			return nil, false, fmt.Errorf("invalid slice end %q: %w", endStr, err)
		}
		if end < 0 {
			return nil, false, fmt.Errorf("slice end %d cannot be negative", end)
		}
		if end > len(notes) {
			return nil, false, fmt.Errorf("slice end %d out of range [0, %d]", end, len(notes))
		}
	}

	if start > end {
		return nil, false, fmt.Errorf("slice start %d cannot be greater than end %d", start, end)
	}

	return notes[start:end], false, nil
}
