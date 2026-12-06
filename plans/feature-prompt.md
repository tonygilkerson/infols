# Features

## Feat 1

I need to to change how the "Description"
field is handled in the notes list. Read
`internal/output/output.go` to understand how
the list of notes is formated. If the
"Description" is more than 80 characters then
truncate it and tack on "..." to show i was
truncated. If you need to undersand how the
CLI should work you can read
`docs/cli-design.md` also there are more
documentation in the markdown files under
`docs/` Once you fix the issue add one or two
tests in `internal/output/output_test.go` to
test the new functionality.