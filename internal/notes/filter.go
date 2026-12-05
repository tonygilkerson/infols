package notes

import (

	"strings"

)

// FilterOptions holds the filter criteria for searching notes.
type FilterOptions struct {
	Query string // -f: search across all fields
	Name  string // -name: filter by name
	Tag   string // -tag: filter by tag
	Note  string // -note: filter by note content
}

// Filter applies case-insensitive substring matching to notes based on the provided options.
// All active filters use AND semantics: a note must satisfy all provided filters to match.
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
func matchesFilters(note Note, opts FilterOptions) bool {
	query := strings.ToLower(opts.Query)
	nameFilter := strings.ToLower(opts.Name)
	tagFilter := strings.ToLower(opts.Tag)
	noteFilter := strings.ToLower(opts.Note)

	if query != "" {
		inName := strings.Contains(strings.ToLower(note.Name), query)
		inDesc := strings.Contains(strings.ToLower(note.Description), query)
		inBody := strings.Contains(strings.ToLower(note.Note), query)
		inTags := tagsContain(note.Tags, query)
		if !inName && !inDesc && !inBody && !inTags {
			return false
		}
	}

	if nameFilter != "" && !strings.Contains(strings.ToLower(note.Name), nameFilter) {
		return false
	}

	if tagFilter != "" && !tagsContain(note.Tags, tagFilter) {
		return false
	}

	if noteFilter != "" && !strings.Contains(strings.ToLower(note.Note), noteFilter) {
		return false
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
