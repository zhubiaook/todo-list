package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"demo/internal/store"
	"demo/internal/tui"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	path := filepath.Join(home, ".todo-list.json")
	s := store.NewStore(path)

	if len(os.Args) < 2 {
		if err := tui.Run(s); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if os.Args[1] == "-h" || os.Args[1] == "--help" {
		printRootHelp()
		return
	}

	switch os.Args[1] {
	case "add":
		if hasHelp(os.Args[2:]) {
			printAddHelp()
			return
		}
		title := strings.Join(os.Args[2:], " ")
		if title == "" {
			fmt.Fprintln(os.Stderr, "usage: todo add <title>")
			os.Exit(1)
		}
		task := s.Add(title)
		fmt.Printf("Added task %d: %s\n", task.ID, task.Title)
	case "list":
		if hasHelp(os.Args[2:]) {
			printListHelp()
			return
		}
		tasks := s.List()
		printTasks(tasks)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func hasHelp(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}

func printRootHelp() {
	fmt.Print(`Usage: todo [command]

A personal task manager.

Commands:
  add <title>  Create a new task
  list         List all tasks

Run "todo [command] --help" for more information on a command.

Flags:
  -h, --help  Show this help message
`)
}

func printAddHelp() {
	fmt.Print(`Usage: todo add <title>

Create a new task with the given title.

Flags:
  -h, --help  Show this help message
`)
}

func printListHelp() {
	fmt.Print(`Usage: todo list

List all tasks. Pending tasks are shown first, followed by completed tasks.

Flags:
  -h, --help  Show this help message
`)
}

func printTasks(tasks []store.Task) {
	if len(tasks) == 0 {
		return
	}

	for _, t := range tasks {
		if !t.Done {
			fmt.Printf("%d. [ ] %s\n", t.ID, t.Title)
		}
	}

	done := false
	for _, t := range tasks {
		if t.Done && !done {
			fmt.Println()
			fmt.Println("Done:")
			done = true
		}
		if t.Done {
			fmt.Printf("%d. [x] %s\n", t.ID, t.Title)
		}
	}
}
