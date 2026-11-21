package main

import (
	"slices"
	"sync"
)

type todo struct {
	ID    int
	Title string
	Done  bool
}

type store struct {
	mu     sync.Mutex
	nextID int
	todos  []todo
}

func newStore(titles ...string) *store {
	s := &store{}
	for _, title := range titles {
		s.add(title)
	}
	return s
}

func (s *store) all() []todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.todos)
}

func (s *store) add(title string) todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	t := todo{ID: s.nextID, Title: title}
	s.todos = append(s.todos, t)
	return t
}

func (s *store) toggle(id int) (todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indexOf(id)
	if i < 0 {
		return todo{}, false
	}
	s.todos[i].Done = !s.todos[i].Done
	return s.todos[i], true
}

func (s *store) remove(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indexOf(id)
	if i < 0 {
		return false
	}
	s.todos = slices.Delete(s.todos, i, i+1)
	return true
}

func (s *store) indexOf(id int) int {
	return slices.IndexFunc(s.todos, func(t todo) bool { return t.ID == id })
}
