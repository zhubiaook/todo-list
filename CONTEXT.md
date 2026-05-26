# Todo List

A personal task manager with a CLI interface.

## Glossary

### Task

A single actionable item. Has a **title** (freeform text) and a **status** (pending or completed). Identified by a unique integer assigned at creation that never changes.

### Pending

The default status of a newly created task. Represents work not yet done.

### Completed

A task that has been marked as done. Displayed separately from pending tasks.

### Task List

The full collection of tasks, stored in a single JSON file. Contains all tasks regardless of status.

### TUI

The interactive terminal interface. Shows the task list in two sections (pending above, completed below). Supports toggling status and deleting tasks via keyboard.

### Subcommand

A non-interactive shell command. `add` creates a task from bare text arguments. `list` prints all tasks as plain text to stdout.
