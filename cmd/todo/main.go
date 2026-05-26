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

	switch os.Args[1] {
	case "add":
		title := strings.Join(os.Args[2:], " ")
		if title == "" {
			fmt.Fprintln(os.Stderr, "usage: todo add <title>")
			os.Exit(1)
		}
		task := s.Add(title)
		fmt.Printf("Added task %d: %s\n", task.ID, task.Title)
	case "list":
		tasks := s.List()
		printTasks(tasks)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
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
