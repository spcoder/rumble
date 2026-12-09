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

func TestATodoCanBeAddedCompletedAndDeleted(t *testing.T) {
	h := (&app{}).routes()

	res := send(h, http.MethodPost, "/todos", url.Values{"title": {"  Buy <milk>  "}})
	expect(t, res, http.StatusOK, `<span>Buy &lt;milk&gt;</span>`, `hx-post="/todos/1/toggle"`)

	res = send(h, http.MethodGet, "/", nil)
	expect(t, res, http.StatusOK, `<!doctype html>`, `<span>Buy &lt;milk&gt;</span>`)

	res = send(h, http.MethodPost, "/todos/1/toggle", nil)
	expect(t, res, http.StatusOK, `<li class="done"`, `>Undo</button>`)

	res = send(h, http.MethodDelete, "/todos/1", nil)
	expect(t, res, http.StatusOK)
	if res.Body.Len() != 0 {
		t.Errorf("body = %q, want empty so htmx removes the item", res.Body)
	}

	res = send(h, http.MethodGet, "/", nil)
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
	expect(t, send(h, http.MethodDelete, "/todos/9", nil), http.StatusNotFound)
}
