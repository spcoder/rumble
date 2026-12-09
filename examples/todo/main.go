package main

import (
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	. "github.com/spcoder/rumble"
)

const (
	address           = "localhost:8088"
	readHeaderTimeout = 5 * time.Second
	stylesheet        = `
:root { color-scheme: light dark; font-family: system-ui, sans-serif; }
main { max-width: 32rem; margin: 0 auto; padding: 1rem; }
form, ul { display: grid; gap: 0.5rem; padding: 0; list-style: none; }
input, button { font: inherit; padding: 0.5rem; }
li { display: flex; gap: 0.5rem; align-items: center; }
li span { flex: 1; }
.done span { text-decoration: line-through; }
`
)

type todo struct {
	ID    int
	Title string
	Done  bool
}

type app struct {
	mu     sync.Mutex
	nextID int
	todos  []todo
}

func main() {
	server := &http.Server{
		Addr:              address,
		Handler:           (&app{}).routes(),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	log.Printf("Listening on http://%s", address)
	log.Fatal(server.ListenAndServe())
}

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.index)
	mux.HandleFunc("POST /todos", a.create)
	mux.HandleFunc("POST /todos/{id}/toggle", a.toggle)
	mux.HandleFunc("POST /todos/{id}/delete", a.remove)
	return mux
}

func (a *app) index(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page(a.todos).Render(r.Context(), w); err != nil {
		log.Println(err)
	}
}

func (a *app) create(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		http.Error(w, "A todo needs a title.", http.StatusUnprocessableEntity)
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()
	a.nextID++
	a.todos = append(a.todos, todo{ID: a.nextID, Title: title})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) toggle(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.find(r.PathValue("id"))
	if i < 0 {
		http.NotFound(w, r)
		return
	}

	a.todos[i].Done = !a.todos[i].Done
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) remove(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i := a.find(r.PathValue("id"))
	if i < 0 {
		http.NotFound(w, r)
		return
	}

	a.todos = slices.Delete(a.todos, i, i+1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *app) find(id string) int {
	return slices.IndexFunc(a.todos, func(t todo) bool {
		return strconv.Itoa(t.ID) == id
	})
}

func page(todos []todo) Hypertext {
	return Document(DocumentProps{
		Title: "Todos",
		Lang:  "en",
		Head:  []any{Style(stylesheet)},
		Body: []any{
			Main(
				H1("Todos"),
				Form(
					Method("post"),
					Action("/todos"),
					Label(For("title"), "New todo"),
					Input(ID("title"), Name("title"), AutoComplete("off"), Required),
					Button("Add"),
				),
				UL(ForEach(todos, item)),
			),
		},
	})
}

func item(t todo) Hypertext {
	url := "/todos/" + strconv.Itoa(t.ID)
	return LI(
		ClassWhen(t.Done, "done"),
		Span(t.Title),
		Form(
			Method("post"),
			Action(url+"/toggle"),
			Button(If(t.Done, Text("Undo"), Text("Done"))),
		),
		Form(
			Method("post"),
			Action(url+"/delete"),
			Button(Aria("label", "Delete "+t.Title), "Delete"),
		),
	)
}
