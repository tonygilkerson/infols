package notes

import (
	"strings"
)

// FilterOptions holds the filter criteria for searching notes.
// Each field may hold multiple values; empty strings are ignored. Every
// value in a field must match (AND), and all filter kinds combine with AND.
type FilterOptions struct {
	Query []string // -f: search across all fields
	Name  []string // -name: filter by name
	Tag   []string // -tag: filter by tag
	Note  []string // -note: filter by note content
}

// Filter applies case-insensitive substring matching to notes based on the provided options.
// All active filters use AND semantics: a note must satisfy every value of every
// provided filter to match.
func Filter(notes []Note, opts FilterOptions) []Note {
	var result []Note

	for _, note := range notes {
		if matchesFilters(note, opts) {
			result = append(result, note)
		}
	}

	return result
}

// matchesFilters checks if a note satisfies all active filter criteria.
// Every non-empty value within a field must match; empty values are skipped.
func matchesFilters(note Note, opts FilterOptions) bool {
	for _, q := range opts.Query {
		query := strings.ToLower(q)
		if query == "" {
			continue
		}
		inName := strings.Contains(strings.ToLower(note.Name), query)
		inDesc := strings.Contains(strings.ToLower(note.Description), query)
		inBody := strings.Contains(strings.ToLower(note.Note), query)
		inTags := tagsContain(note.Tags, query)
		if !inName && !inDesc && !inBody && !inTags {
			return false
		}
	}

	for _, n := range opts.Name {
		nameFilter := strings.ToLower(n)
		if nameFilter == "" {
			continue
		}
		if !strings.Contains(strings.ToLower(note.Name), nameFilter) {
			return false
		}
	}

	for _, t := range opts.Tag {
		tagFilter := strings.ToLower(t)
		if tagFilter == "" {
			continue
		}
		if !tagsContain(note.Tags, tagFilter) {
			return false
		}
	}

	for _, n := range opts.Note {
		noteFilter := strings.ToLower(n)
		if noteFilter == "" {
			continue
		}
		if !strings.Contains(strings.ToLower(note.Note), noteFilter) {
			return false
		}
	}

	return true
}

func tagsContain(tags []string, needle string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), needle) {
			return true
		}
	}
	return false
}
