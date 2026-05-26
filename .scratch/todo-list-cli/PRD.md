# PRD: Todo List CLI

## Problem Statement

There is no way to manage personal tasks from the terminal. The user needs a fast, keyboard-driven tool to capture tasks, track what's done, and remove what's no longer needed — all without leaving the shell.

## Solution

A Go CLI application with three interaction modes: a `todo add` subcommand for quick task entry, a `todo list` subcommand for scriptable plain-text output, and an interactive TUI (triggered by `todo` with no subcommand) for toggling and deleting tasks using vim-style key bindings.

## User Stories

1. As a user, I want to add a task by typing `todo add buy milk` after my command, so that I can capture tasks quickly without quoting
2. As a user, I want to add a task with multiple words by typing `todo add walk the dog`, so that the full title is captured from all arguments
3. As a user, I want to see all my tasks by typing `todo list`, so that I can review what's pending and what's done in a scriptable format
4. As a user, I want pending tasks printed first in `todo list`, followed by completed tasks in a separate section, so that I can focus on what's actionable
5. As a user, I want each task to show its integer ID in `todo list`, so that I can reference tasks unambiguously
6. As a user, I want to open an interactive TUI by typing `todo`, so that I can manage tasks with keyboard navigation
7. As a user, I want to see pending tasks in a section at the top of the TUI, so that actionable work is immediately visible
8. As a user, I want to see completed tasks in a separate section below pending ones, so that done work is out of the way but still visible
9. As a user, I want to navigate tasks with j/k or arrow keys, so that I can move through the list efficiently
10. As a user, I want to toggle a task between pending and completed by pressing Space, so that I can mark work done or reopen it
11. As a user, I want to delete a task by pressing d, so that I can remove tasks I no longer need
12. As a user, I want the TUI to stay open after toggling or deleting, so that I can perform multiple actions without reopening
13. As a user, I want to quit the TUI by pressing q or Escape, so that I can return to the shell when I'm done
14. As a user, I want the selected row to be visually highlighted, so that I always know which task I'm acting on
15. As a user, I want pending tasks displayed with a `[ ]` prefix, so that I can distinguish them at a glance
16. As a user, I want completed tasks displayed with a `[x]` prefix, so that I can distinguish them at a glance
17. As a user, I want completed tasks to appear dimmed, so that they recede visually from pending tasks
18. As a user, I want section headers ("Pending", "Done") to appear in bold, so that the two groups are clearly separated
19. As a user, I want task data persisted in `~/.todo-list.json`, so that my tasks survive between sessions
20. As a user, I want each task to have a stable integer ID that never changes, so that references remain consistent even after deletions
21. As a user, I want `todo list` to output plain text with no styling, so that I can pipe it to other commands
22. As a user, I want `todo` with no arguments to open the TUI, so that the most common action has the shortest command

## Implementation Decisions

- **Go module** — the project is a Go 1.26 module named `demo`
- **Three modules**: Store (data persistence and task CRUD), TUI (Bubble Tea interactive view), CLI (command parsing and dispatch)
- **Store interface** — provides Add(title), Toggle(id), Delete(id), List() returning tasks grouped by status. Read/write against a single JSON file
- **JSON schema** — `{"next_id": int, "tasks": [{"id": int, "title": string, "done": bool}]}`
- **IDs** — monotonically increasing integers via `next_id` counter, never reused after deletion
- **TUI library** — Bubble Tea (`charmbracelet/bubbletea`) with Lipgloss (`charmbracelet/lipgloss`) for styling
- **TUI model** — Elm architecture (Model/Update/View). Model holds the full task list and a cursor index. Update handles key events. View renders two styled sections
- **CLI parsing** — os.Args: first argument is subcommand (`add`, `list`). No argument opens TUI
- **`add` subcommand** — joins all trailing arguments with spaces to form the title
- **`list` subcommand** — prints pending tasks (numbered), blank line, "Done:" header, completed tasks (numbered)
- **TUI key bindings** — j/Down (move down), k/Up (move up), Space (toggle), d (delete, no confirmation), q/Esc (quit)
- **TUI selection** — cursor wraps across both sections (pending then completed)
- **Styling** — bold section headers, highlighted background on selected row, dimmed text for completed tasks, `[ ]`/`[x]` prefixes

## Testing Decisions

- **Good test criteria** — tests assert external behavior (what goes in, what comes out), not internal implementation. Tests should not depend on JSON key ordering or internal field names beyond the documented schema
- **Store module** — tested by pointing at a temp file and asserting state after operations: add creates a task, toggle flips done, delete removes, list returns correct grouping, IDs are stable and sequential, file is valid JSON after every mutation
- **CLI module** — tested by invoking the main entry point with various args and asserting stdout output for `list`, exit behavior for `add`, and that the TUI is launched when no subcommand is given
- **TUI module** — not unit tested; verified manually during development

## Out of Scope

- Task attributes beyond title and status (priority, due date, tags, description)
- Multiple task lists or named lists
- Search or filtering
- Undo/redo for deletions
- Import/export
- Syncing or remote storage
- Colors beyond bold/dim/highlight (no custom color themes)
- Configuration file for key bindings or data path

## Further Notes

- The data file path (`~/.todo-list.json`) is hardcoded, not configurable
- `todo list` output format is plain text for pipeability — no ANSI codes in list mode
- CONTEXT.md has been created with the domain glossary
