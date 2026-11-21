package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	. "github.com/spcoder/rumble"
)

const (
	todosPath      = "/todos"
	toggleSuffix   = "/toggle"
	idParam        = "id"
	titleField     = "title"
	maxTitleLength = 200
)

var invalidTitle = fmt.Sprintf("A todo needs a title of at most %d characters.", maxTitleLength)

type server struct {
	store *store
}

func newServer(titles ...string) *server {
	return &server{store: newStore(titles...)}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("POST "+todosPath, s.create)
	mux.HandleFunc("POST "+todosPath+"/{"+idParam+"}"+toggleSuffix, s.toggle)
	mux.HandleFunc("DELETE "+todosPath+"/{"+idParam+"}", s.remove)
	return mux
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	render(w, r, page(s.store.all()))
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSpace(r.FormValue(titleField))
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		http.Error(w, invalidTitle, http.StatusUnprocessableEntity)
		return
	}

	render(w, r, item(s.store.add(title)))
}

func (s *server) toggle(w http.ResponseWriter, r *http.Request) {
	id, ok := todoID(r)
	if !ok {
		http.NotFound(w, r)
		return
	}

	t, ok := s.store.toggle(id)
	if !ok {
		http.NotFound(w, r)
		return
	}

	render(w, r, item(t))
}

func (s *server) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := todoID(r)
	if !ok || !s.store.remove(id) {
		http.NotFound(w, r)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func todoID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue(idParam))
	return id, err == nil
}

func todoURL(id int) string {
	return todosPath + "/" + strconv.Itoa(id)
}

func render(w http.ResponseWriter, r *http.Request, h Hypertext) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Render(r.Context(), w); err != nil {
		log.Println(err)
	}
}
