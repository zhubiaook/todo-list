Status: ready-for-agent

## Parent

`.scratch/todo-list-cli/PRD.md`

## What to build

Implement the Store module and the `add`/`list` subcommands end-to-end. The Store reads and writes a JSON file at `~/.todo-list.json` with this schema:

```json
{
  "next_id": 4,
  "tasks": [
    {"id": 1, "title": "buy milk", "done": false},
    {"id": 2, "title": "walk the dog", "done": true}
  ]
}
```

The CLI entry point parses `os.Args`: if the first argument is `add`, join all trailing args with spaces as the title, create a task via the Store, and exit. If the first argument is `list`, load all tasks from the Store and print pending tasks (numbered with `[ ]` prefix), a blank line, a "Done:" header, then completed tasks (numbered with `[x]` prefix) to stdout. If the file does not exist yet, treat it as empty.

IDs are monotonically increasing integers via `next_id`, never reused after deletion.

## Acceptance criteria

- [ ] `todo add buy milk` creates a task with title "buy milk" and status pending
- [ ] `todo add walk the dog` creates a task with title "walk the dog" (multi-word, no quotes)
- [ ] Each task gets a unique integer ID that never changes
- [ ] `todo list` prints pending tasks first, blank line, "Done:" header, then completed tasks
- [ ] `todo list` output is plain text with no ANSI codes (pipe-friendly)
- [ ] `~/.todo-list.json` is created automatically if it does not exist
- [ ] `~/.todo-list.json` remains valid JSON after every mutation
- [ ] Store tests cover: add, toggle, delete, list, sequential IDs, file creation, valid JSON after mutations
- [ ] CLI tests cover: `add` with single and multi-word titles, `list` output format, missing data file

## Blocked by

None — can start immediately.
