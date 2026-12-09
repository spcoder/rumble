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
	htmxURL           = "https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js"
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
	mux.HandleFunc("DELETE /todos/{id}", a.remove)
	return mux
}

func (a *app) index(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	render(w, r, page(a.todos))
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
	t := todo{ID: a.nextID, Title: title}
	a.todos = append(a.todos, t)
	render(w, r, item(t))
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
	render(w, r, item(a.todos[i]))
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
		Head:  []any{Style(stylesheet), Script(Src(htmxURL), Defer)},
		Body: []any{
			Main(
				H1("Todos"),
				Form(
					HxPost("/todos"),
					HxTarget("#todos"),
					HxSwap("beforeend"),
					HxOn(":after-request", "if (event.detail.successful) this.reset()"),
					Label(For("title"), "New todo"),
					Input(ID("title"), Name("title"), AutoComplete("off"), Required),
					Button("Add"),
				),
				UL(ID("todos"), ForEach(todos, item)),
			),
		},
	})
}

func item(t todo) Hypertext {
	url := "/todos/" + strconv.Itoa(t.ID)
	return LI(
		ClassWhen(t.Done, "done"),
		HxTarget("this"),
		HxSwap("outerHTML"),
		Span(t.Title),
		Button(HxPost(url+"/toggle"), If(t.Done, Text("Undo"), Text("Done"))),
		Button(HxDelete(url), Aria("label", "Delete "+t.Title), "Delete"),
	)
}

func render(w http.ResponseWriter, r *http.Request, h Hypertext) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Render(r.Context(), w); err != nil {
		log.Println(err)
	}
}
