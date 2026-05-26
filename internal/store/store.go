package store

import (
	"encoding/json"
	"os"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type fileData struct {
	NextID int    `json:"next_id"`
	Tasks  []Task `json:"tasks"`
}

type Store struct {
	path string
	data fileData
}

func NewStore(path string) *Store {
	s := &Store{path: path}
	s.load()
	return s
}

func (s *Store) load() {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		s.data = fileData{NextID: 1, Tasks: []Task{}}
		s.save()
		return
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		s.data = fileData{NextID: 1, Tasks: []Task{}}
	}
}

func (s *Store) Add(title string) Task {
	task := Task{ID: s.data.NextID, Title: title}
	s.data.NextID++
	s.data.Tasks = append(s.data.Tasks, task)
	s.save()
	return task
}

func (s *Store) Delete(id int) error {
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			s.data.Tasks = append(s.data.Tasks[:i], s.data.Tasks[i+1:]...)
			s.save()
			return nil
		}
	}
	return os.ErrNotExist
}

func (s *Store) Toggle(id int) error {
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			s.data.Tasks[i].Done = !s.data.Tasks[i].Done
			s.save()
			return nil
		}
	}
	return os.ErrNotExist
}

func (s *Store) List() []Task {
	return s.data.Tasks
}

func (s *Store) save() {
	raw, _ := json.MarshalIndent(s.data, "", "  ")
	os.WriteFile(s.path, raw, 0644)
}
