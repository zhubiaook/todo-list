Status: ready-for-agent

## Parent

`.scratch/todo-list-cli/PRD.md`

## What to build

Implement the interactive TUI using Bubble Tea with Lipgloss styling. When `todo` is run with no subcommand, it opens the TUI showing all tasks in two sections: pending on top, completed below.

The TUI uses Elm architecture (Model/Update/View). Model holds the full task list and a cursor index spanning both sections. Update handles key events. View renders the two styled sections.

Key bindings:
- j / Down — move cursor down
- k / Up — move cursor up
- Space — toggle the selected task between pending and completed
- d — delete the selected task (instant, no confirmation)
- q / Escape — quit the TUI

Styling (via Lipgloss):
- Section headers ("Pending", "Done") in bold
- Selected row highlighted with a background color
- Completed tasks displayed dimmed
- Task prefixes: `[ ]` for pending, `[x]` for completed

After a toggle or delete, the TUI stays open. The cursor adjusts gracefully if the affected task was the last in a section.

## Acceptance criteria

- [ ] Running `todo` with no arguments opens the interactive TUI
- [ ] Pending tasks appear in a "Pending" section at the top
- [ ] Completed tasks appear in a "Done" section below
- [ ] j and Down move the cursor down; k and Up move it up
- [ ] Space toggles the selected task's status (pending ↔ completed)
- [ ] d deletes the selected task immediately
- [ ] q and Escape quit the TUI and return to the shell
- [ ] TUI stays open after toggle or delete actions
- [ ] Section headers appear in bold
- [ ] Selected row has a highlighted background
- [ ] Completed tasks appear dimmed with `[x]` prefix
- [ ] Pending tasks appear with `[ ]` prefix
- [ ] Empty sections (no pending or no completed tasks) display gracefully
- [ ] Cursor wraps or clamps correctly when navigating across section boundaries or after deletion

## Blocked by

- `.scratch/todo-list-cli/issues/01-store-add-list.md`
