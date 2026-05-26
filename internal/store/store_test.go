package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestJSONValidAfterMutations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo-list.json")
	s := NewStore(path)

	assertValidJSON := func() {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("file read error: %v", err)
		}
		if !json.Valid(raw) {
			t.Fatalf("invalid JSON: %s", raw)
		}
	}

	s.Add("first")
	assertValidJSON()
	s.Add("second")
	assertValidJSON()
	s.Toggle(1)
	assertValidJSON()
	s.Delete(2)
	assertValidJSON()
}

func TestPersistenceAcrossInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo-list.json")

	s1 := NewStore(path)
	s1.Add("buy milk")
	s1.Add("walk dog")

	s2 := NewStore(path)
	tasks := s2.List()
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].Title != "buy milk" || tasks[1].Title != "walk dog" {
		t.Errorf("expected 'buy milk','walk dog', got %q,%q", tasks[0].Title, tasks[1].Title)
	}
}

func TestListCreationOrder(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "todo-list.json"))
	s.Add("first")
	s.Add("second")
	s.Add("third")

	tasks := s.List()
	titles := make([]string, len(tasks))
	for i, t := range tasks {
		titles[i] = t.Title
	}

	want := []string{"first", "second", "third"}
	for i := range want {
		if titles[i] != want[i] {
			t.Errorf("expected %v, got %v", want, titles)
		}
	}
}

func TestDeleteRemovesTask(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "todo-list.json"))
	s.Add("first")
	s.Add("second")

	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}

	tasks := s.List()
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].ID != 2 || tasks[0].Title != "second" {
		t.Errorf("expected remaining task ID 2 'second', got ID %d %q", tasks[0].ID, tasks[0].Title)
	}
}

func TestToggleFlipsStatus(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "todo-list.json"))
	s.Add("buy milk")

	if err := s.Toggle(1); err != nil {
		t.Fatal(err)
	}

	tasks := s.List()
	if !tasks[0].Done {
		t.Error("expected task to be done after toggle")
	}
}

func TestAddSequentialIDs(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "todo-list.json"))

	t1 := s.Add("first")
	t2 := s.Add("second")
	t3 := s.Add("third")

	if t1.ID != 1 || t2.ID != 2 || t3.ID != 3 {
		t.Errorf("expected IDs 1,2,3 got %d,%d,%d", t1.ID, t2.ID, t3.ID)
	}
}

func TestAddCreatesTask(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "todo-list.json"))

	task := s.Add("buy milk")

	if task.ID != 1 {
		t.Errorf("expected ID 1, got %d", task.ID)
	}
	if task.Title != "buy milk" {
		t.Errorf("expected title 'buy milk', got %q", task.Title)
	}
	if task.Done {
		t.Error("expected Done to be false")
	}
}

func TestNewStoreCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "todo-list.json")

	_ = NewStore(path)

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected file to exist: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}

	tasks, ok := result["tasks"].([]any)
	if !ok || len(tasks) != 0 {
		t.Fatal("expected empty tasks array")
	}
}
