# Infols CLI

**Infols CLI** command-line tool written in Go for searching, filtering, and viewing short reference notes stored in a YAML file (`infols.yaml`). Designed for terminal workflows, it helps users retrieve commands, URLs, flags, and quick operational snippets without opening a browser or note app.

## Core Purpose & Workflow

* **Primary Use Case:** Quickly locate and read concise text snippets straight from the shell.
* **Terminal ergonomics:** Prioritizes quick startup, clear output formatting (human-readable terminal views and structured modes like YAML), and predictable exit codes for scripting or piping.

## Key Capabilities (Initial Scope)

* **List & Browse:** View available notes at a glance with titles, tags, or brief summaries.
* **Search & Filter:** Narrow down notes by keyword, tag, or matching fields so relevant snippets surface fast.
* **Inspect / View:** Print full note details—including body text, URLs, and tags—in a clean terminal layout.
* **Config & File Resolution:** Locate `infols.yaml` via sensible defaults, CLI flags, or environment variables, with clear errors when the file is missing or malformed.

## Design Boundaries (Local Agentic Build)

* **Read-First Simplicity:** Keep the initial release focused on loading, querying, and displaying `infols.yaml` rather than building a complex TUI, sync engine, or multi-file database.
* **Modular Go Structure:** Separate YAML parsing/validation, search/filtering logic, and CLI/output formatting into focused packages so small, verifiable tasks fit comfortably inside a local model's context window on a 24GB Mac.