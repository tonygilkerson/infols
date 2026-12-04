# Frontier Chat

This document captures some of the chat with the frontier model for creating a design doc and plan.

## Getting Started

**[meta]:** To get started, I open a long running chat session with a frontier model like Gemini and tell it what I am doing so it understands the goals and constraints.

**[prompt]:** I am going to develop an app by using agentic coding with a locally hosted LLM (AKA **Qwen3.5-35B-A3B-MTP-GGUF:UD-Q3_K_XL**, AKA local model) on my Mac with 24GB RAM and I want you to help me create design docs and then a plan with milestones that a local model can use to build the application.  Let's start by creating an application description. Here is my description of the app that you can refine and extend:

>This application is a simple CLI, written in Go, used to view notes stored in yaml file (`infols.yaml`).  The notes are small text snippets of information such as, how to run a command or important URLs etc. The goal of the app is to be able to quickly find and view a note.

**[meta]:** I edited the response (mostly removing the fluff) and used it to start the `README.md`.

## App Overview

**[meta]:** Next I want to create an `AGENT.md` for the project. Below is what I used for another Go app but it did much more so some things don't apply. Can you review the AGENT.md below and rewrite it for use in infolist cli.

---
<copy AGENT.md form hevy-report>

## Plans

**[prompt]:** I am ready to create a plan, I want to break the plan down into several milestones and each milestone into a task list that I can prompt the local model to work on one at at time. My estimate is that it will take 2 or 3 milestones made of task list of 5 to 10 tasks each.  Before we get started is more detail you need from me to create this plan?

**[gemini]**: A few quick details will help lock down the plan before I generate the milestones and task lists:

1. **Note entry structure:** What fields do you want each note in `infols.yaml` to have (for example: `id`, `title`, `body` or `command`, `url`, `tags`), and should `infols.yaml` hold a top-level list of notes or a map/object?
2. **Primary CLI commands & flags:** What subcommands or flags do you envision for the read-only version—such as `list`, `view`/`show`, search/tag filtering, `--file` / env var path resolution, and `--yaml` output?
3. **YAML library choice:** Do you want to commit to `go.yaml.in/yaml/v4` or `[github.com/goccy/go-yaml](https://github.com/goccy/go-yaml)` in the plan?

If you don't have strong preferences on any of these yet, say so and I will pick sensible defaults and generate the 2–3 milestones with 5–10 small tasks each.