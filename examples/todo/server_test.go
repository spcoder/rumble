package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func request(t *testing.T, h http.Handler, method, target string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func assertResponse(t *testing.T, res *httptest.ResponseRecorder, status int, fragments ...string) {
	t.Helper()
	if res.Code != status {
		t.Fatalf("status = %d, want %d", res.Code, status)
	}

	body := res.Body.String()
	for _, fragment := range fragments {
		if !strings.Contains(body, fragment) {
			t.Errorf("body is missing %s\n%s", fragment, body)
		}
	}
}

func TestIndexRendersThePage(t *testing.T) {
	h := newServer("Buy <milk>").routes()

	res := request(t, h, http.MethodGet, "/", nil)
	assertResponse(t, res, http.StatusOK,
		`<!doctype html>`,
		`<script src="`+htmxURL+`" defer="defer"></script>`,
		`<form hx-post="/todos" hx-target="#todos" hx-swap="beforeend"`,
		`<span class="title">Buy &lt;milk&gt;</span>`,
		`hx-post="/todos/1/toggle"`,
		`hx-delete="/todos/1"`,
	)
}

func TestUnknownPathsAreNotFound(t *testing.T) {
	h := newServer().routes()

	res := request(t, h, http.MethodGet, "/missing", nil)
	assertResponse(t, res, http.StatusNotFound)
}

func TestCreateAddsATodo(t *testing.T) {
	h := newServer().routes()

	res := request(t, h, http.MethodPost, todosPath, url.Values{titleField: {"  Ship it  "}})
	assertResponse(t, res, http.StatusOK, `<li><span class="title">Ship it</span>`)

	res = request(t, h, http.MethodGet, "/", nil)
	assertResponse(t, res, http.StatusOK, `<span class="title">Ship it</span>`)
}

func TestCreateRejectsInvalidTitles(t *testing.T) {
	tests := map[string]string{
		"blank":    "   ",
		"too long": strings.Repeat("a", maxTitleLength+1),
	}

	for name, title := range tests {
		t.Run(name, func(t *testing.T) {
			h := newServer().routes()

			res := request(t, h, http.MethodPost, todosPath, url.Values{titleField: {title}})
			assertResponse(t, res, http.StatusUnprocessableEntity, invalidTitle)
		})
	}
}

func TestToggleFlipsDone(t *testing.T) {
	h := newServer("Ship it").routes()

	res := request(t, h, http.MethodPost, "/todos/1/toggle", nil)
	assertResponse(t, res, http.StatusOK, `<li class="done">`, `>Undo</button>`)

	res = request(t, h, http.MethodPost, "/todos/1/toggle", nil)
	assertResponse(t, res, http.StatusOK, `<li>`, `>Done</button>`)
}

func TestRemoveDeletesTheTodo(t *testing.T) {
	h := newServer("Ship it").routes()

	res := request(t, h, http.MethodDelete, "/todos/1", nil)
	assertResponse(t, res, http.StatusOK)
	if res.Body.Len() != 0 {
		t.Errorf("body = %q, want empty so htmx removes the item", res.Body.String())
	}

	res = request(t, h, http.MethodGet, "/", nil)
	if strings.Contains(res.Body.String(), "Ship it") {
		t.Error("the removed todo is still listed")
	}
}

func TestUnknownTodosAreNotFound(t *testing.T) {
	tests := map[string]struct{ method, target string }{
		"toggle missing": {http.MethodPost, "/todos/9/toggle"},
		"toggle non-id":  {http.MethodPost, "/todos/x/toggle"},
		"remove missing": {http.MethodDelete, "/todos/9"},
		"remove non-id":  {http.MethodDelete, "/todos/x"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := newServer("Ship it").routes()

			res := request(t, h, tt.method, tt.target, nil)
			assertResponse(t, res, http.StatusNotFound)
		})
	}
}
