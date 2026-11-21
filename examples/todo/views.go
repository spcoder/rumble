package main

import (
	_ "embed"
	"strconv"

	. "github.com/spcoder/rumble"
)

const (
	appTitle       = "Todos"
	htmxURL        = "https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js"
	listID         = "todos"
	resetOnSuccess = "if (event.detail.successful) this.reset()"
)

//go:embed style.css
var stylesheet string

func page(todos []todo) Hypertext {
	return Document(DocumentProps{
		Title: appTitle,
		Lang:  "en",
		Head:  []any{Style(stylesheet), Script(Src(htmxURL), Defer)},
		Body: []any{
			Main(
				H1(appTitle),
				addForm(),
				UL(ID(listID), ForEach(todos, item)),
			),
		},
	})
}

func addForm() Hypertext {
	return Form(
		HxPost(todosPath),
		HxTarget("#"+listID),
		HxSwap("beforeend"),
		HxOn(":after-request", resetOnSuccess),
		Label(For(titleField), "New todo"),
		Input(
			ID(titleField),
			Name(titleField),
			Type("text"),
			AutoComplete("off"),
			MaxLength(strconv.Itoa(maxTitleLength)),
			Required,
		),
		Button(Type("submit"), "Add"),
	)
}

func item(t todo) Hypertext {
	return LI(ClassWhen(t.Done, "done"),
		Span(Class("title"), t.Title),
		Button(
			Type("button"),
			HxPost(todoURL(t.ID)+toggleSuffix),
			HxTarget("closest li"),
			HxSwap("outerHTML"),
			If(t.Done, Text("Undo"), Text("Done")),
		),
		Button(
			Type("button"),
			HxDelete(todoURL(t.ID)),
			HxTarget("closest li"),
			HxSwap("outerHTML"),
			Aria("label", "Delete "+t.Title),
			"Delete",
		),
	)
}
