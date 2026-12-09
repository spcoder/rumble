package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func send(h http.Handler, method, target string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	return res
}

func expect(t *testing.T, res *httptest.ResponseRecorder, status int, fragments ...string) {
	t.Helper()
	if res.Code != status {
		t.Fatalf("status = %d, want %d", res.Code, status)
	}

	for _, fragment := range fragments {
		if !strings.Contains(res.Body.String(), fragment) {
			t.Errorf("body is missing %s\n%s", fragment, res.Body)
		}
	}
}

func expectRedirectHome(t *testing.T, res *httptest.ResponseRecorder) {
	t.Helper()
	expect(t, res, http.StatusSeeOther)
	if location := res.Header().Get("Location"); location != "/" {
		t.Errorf("Location = %q, want /", location)
	}
}

func TestATodoCanBeAddedCompletedAndDeleted(t *testing.T) {
	h := (&app{}).routes()

	expectRedirectHome(t, send(h, http.MethodPost, "/todos", url.Values{"title": {"  Buy <milk>  "}}))
	expect(t, send(h, http.MethodGet, "/", nil), http.StatusOK,
		`<!doctype html>`,
		`<form method="post" action="/todos">`,
		`<span>Buy &lt;milk&gt;</span>`,
		`action="/todos/1/toggle"`,
		`action="/todos/1/delete"`,
	)

	expectRedirectHome(t, send(h, http.MethodPost, "/todos/1/toggle", nil))
	expect(t, send(h, http.MethodGet, "/", nil), http.StatusOK, `<li class="done">`, `>Undo</button>`)

	expectRedirectHome(t, send(h, http.MethodPost, "/todos/1/delete", nil))
	res := send(h, http.MethodGet, "/", nil)
	if strings.Contains(res.Body.String(), "Buy") {
		t.Error("the deleted todo is still listed")
	}
}

func TestBlankTitlesAreRejected(t *testing.T) {
	h := (&app{}).routes()

	res := send(h, http.MethodPost, "/todos", url.Values{"title": {"   "}})
	expect(t, res, http.StatusUnprocessableEntity)
}

func TestUnknownTodosAreNotFound(t *testing.T) {
	h := (&app{}).routes()

	expect(t, send(h, http.MethodPost, "/todos/9/toggle", nil), http.StatusNotFound)
	expect(t, send(h, http.MethodPost, "/todos/9/delete", nil), http.StatusNotFound)
}
