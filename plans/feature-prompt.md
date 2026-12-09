# Features

## Feat 1

I need to to change how the "Description"
field is handled in the notes list. Read
`internal/output/output.go` to understand how
the list of notes is formated. If the
"Description" is more than 80 characters then
truncate it and tack on "..." to show i was
truncated.

If you need to understand how the CLI works you can read `docs/cli-design.md` 
also there is more documentation in the markdown files under `docs/` 

Once you fix the issue add one or two tests in `internal/output/output_test.go` to
test the new functionality.

## Feat 2

I want you to create a plan for the following feature.  For this plan create a file `plans/feature2.md` and list the steps you would need to take for the following feature:

### Feature Description

I want to change how the `-f`, `-name`, `-note` and `-tag` flag works.  Currently if the same flag is found the CLI will take the last one found. For example:

```sh
# This 
infols -name foo -nam bar

# is the same as 
infols -name bar
```

What I want instead is for the filters be be ANDed together, such that `infols -f foo -f bar` would find all notes that have "foo" and "bar" in the name.

* Read the `internal/notes/filter.go` to understand how the current filter logic works.
* If you need to understand how the CLI works you can read `docs/cli-design.md`
* also there is more documentation in the markdown files under `docs/`

Do **NOT** write any code, **ONLY** create a plan and save it in `plans/feature2.md`

### Feat 2 Build 1

Read `plans/feature2.md` and implement the first three stps

1. Repeatable flag values in `cmd/infols/main.go`
2. Slice-based filter options in `internal/notes/filter.go`
3. Wire-up in `cmd/infols/main.go` (`run`)

After you finish make sure you can build but the tests do NOT need to pass.  You will do that next but for now STOP after step 3.

### Feat 2 Build 2

Read `plans/feature2.md` and implement all the remaining steps starting with step `4 Tests`.  In a previous session you implemented the first three steps and in this session you are to finalize the feature.

## Feat 2.5

Read the following:

- `docs/cli-design.md`
- `cmd/infols/main.go`
- `internal/notes/notes.go`

Add a `-path` boolean flag to the CLI in `cmd/infols/main.go` that prints the resolved config file path and exits early:

- Register a `-path` boolean flag (`"print resolved config file path and exit"`) alongside `-file`.
- Resolve the path using `notes.ResolvePath(cfg.file)` before loading notes.
- When `-path` is set, write the resolved path followed by a newline to the output `io.Writer` (`stdout`) and return immediately without loading or formatting notes.
- If `notes.ResolvePath` returns an error, propagate it cleanly so the CLI reports the error and exits non-zero.
- Update `docs/cli.md` to document the `-path` flag.
- Add unit tests in `cmd/infols/main_test.go` using `bytes.Buffer` (and `t.Setenv` / `t.TempDir` as needed) to verify `-path` output and error handling, then run `go test ./...`.

## Feat 3

Read `docs/cli-design.md` to understand the CLI's UX then consider how the UX would change in order to add the ability to "pin" a note. To pin a note simple meant to add a tag of "pin" to the note so that I can easily list all the pined notes later on. Some questions about the design:

* How to select an item to be pinned? 
  * One way would be to add a `-pin` flag that is used in conjunction with the index argument such that if both are present then the note is pined rather than displayed. For example `infols -pin -f foo 1` would pin the first note in the list filterd by `foo`.  This is not a requirement, it is a suggestion. If there is a better option then let me know.

Make a recommendation on how the CLI's user interface should change, write your recommendation to `recommendation.md` then STOP. You do not need to write any code and you do not need to plan out how to do the implementation.
