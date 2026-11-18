# rumble

[![Go Reference](https://pkg.go.dev/badge/github.com/spcoder/rumble.svg)](https://pkg.go.dev/github.com/spcoder/rumble)
[![CI](https://github.com/spcoder/rumble/actions/workflows/ci.yml/badge.svg)](https://github.com/spcoder/rumble/actions/workflows/ci.yml)

An HTML builder for Go, made for [htmx](https://htmx.org). Write HTML as plain Go function calls, build components whose default attributes callers can override, and stream the result to an `http.ResponseWriter`.

```go
Ul(Id("todos"),
	ForEach(todos, func(t Todo) Hypertext {
		return Li(Class("todo"), ClassWhen(t.Done, "done"),
			Span(t.Title),
			Button(HxPost(fmt.Sprintf("/todos/%d/toggle", t.ID)), HxTarget("closest li"), "Toggle"),
		)
	}),
)
```

rumble is a single file with no dependencies. It's before version 1.0, so the API may still change.

## Install

```bash
go get github.com/spcoder/rumble
```

It needs Go 1.21 or later.

## Elements, attributes and text

Every HTML element is a function. Pass it attributes, child elements and text in any order:

```go
import . "github.com/spcoder/rumble"

Div(Class("card"), Id("intro"),
	H2("Hello"),
	P("Strings are escaped: <b>"),
)
```

```html
<div class="card" id="intro"><h2>Hello</h2><p>Strings are escaped: &lt;b&gt;</p></div>
```

Attributes render in the order you set them. Setting the same attribute twice keeps the last value, except `Class`, which adds to the list of classes. Numbers and other values are written as text, so `Td(42)` gives `<td>42</td>`.

The examples dot-import rumble so the code reads like HTML. If you'd rather not, import it with a short name and write `r.Div(...)` instead.

For anything rumble doesn't define, such as custom elements, use `El`, and `VoidEl` for elements without a closing tag. Use `Attr` for any attribute:

```go
El("sl-button", Attr("variant", "primary"), "Save")
```

```html
<sl-button variant="primary">Save</sl-button>
```

`Data` and `Aria` set `data-*` and `aria-*` attributes, e.g. `Aria("label", "Close")`.

## Components with defaults callers can override

A component can take default attributes and let callers replace or add to them with `MergeModifiers`:

```go
func PrimaryButton(label string, mods ...AttributeModifier) Hypertext {
	defaults := []AttributeModifier{Type("button"), Class("btn btn-primary")}
	return Button(MergeModifiers(defaults, mods...), label)
}

PrimaryButton("Cancel")
PrimaryButton("Save", Type("submit"), Class("w-full"), HxPost("/save"))
```

```html
<button type="button" class="btn btn-primary">Cancel</button>
<button type="submit" class="btn btn-primary w-full" hx-post="/save">Save</button>
```

The caller's `Type` replaced the default, and their `Class` was added to it. Other attributes are added as usual.

Components can also take named pieces of content with `SlotMap`:

```go
func Card(slots SlotMap) Hypertext {
	return Div(Class("card"),
		Slot(slots, "header", H2("Untitled")),
		Slot(slots, "body", Nothing),
	)
}

Card(SlotMap{"body": P("Hello")})
```

```html
<div class="card"><h2>Untitled</h2><p>Hello</p></div>
```

## htmx

The common htmx attributes are built in: `HxGet`, `HxPost`, `HxDelete`, `HxTarget`, `HxSwap`, `HxTrigger`, `HxIndicator`, `HxConfirm`, `HxInclude`, `HxSwapOob` and `HxBoost`. Use `Attr` for the rest, e.g. `Attr("hx-push-url", "true")`.

## Conditions and loops

```go
Ul(
	ForEach(items, func(it Item) Hypertext {
		return Li(ClassWhen(it.Selected, "selected"), it.Name)
	}),
)

Div(
	If(loggedIn, A(Href("/logout"), "Log out"), A(Href("/login"), "Log in")),
	WhenOne(isAdmin, A(Href("/admin"), "Admin")),
	ImgWhen(user.Avatar != "", Src(user.Avatar), Alt("")),
	Input(Type("checkbox"), CheckedWhen(done), AttrWhen(locked, "disabled", "disabled")),
)
```

`ForEachWithIndex` also passes each item's index, and `When` returns several elements or none. `DivWhen`, `SpanWhen`, `ImgWhen`, `InputWhen` and `ScriptWhen` render their element only when the condition is true.

## Full pages

`Document` writes the doctype, charset, a mobile-friendly viewport and the title for you:

```go
Document(DocumentProps{
	Title: "Todos",
	Lang:  "en",
	Head:  []any{Stylesheet("/app.css"), Script(Src("/htmx.min.js"), Defer)},
	Body:  []any{HxBoost, Main(H1("Todos"), TodoList(todos))},
})
```

Attribute modifiers in `Body`, like `HxBoost` here, are applied to the `<body>` element. You can also build the page yourself with `Html`, `Head` and `Body`.

## Rendering

`String()` returns the HTML. `Render(ctx, w)` writes it to any `io.Writer`, such as an `http.ResponseWriter`:

```go
func todosHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := TodoList(loadTodos()).Render(r.Context(), w); err != nil {
		log.Println(err)
	}
}
```

`Render` has the same signature as [templ](https://templ.guide)'s `Component` interface, so rumble values can be used anywhere a templ component is expected.

## Escaping

Strings, `[]byte`, `Text`, numbers and attribute values are HTML-escaped. `Raw` and `RawBytes` write markup as is, for HTML you trust.

Tag names (`El`), attribute names (`Attr`), and `Data` and `Aria` keys aren't escaped, so they must never come from user input. URLs aren't checked either, so validate any user-supplied `href` or `src`, for example to reject `javascript:` URLs.

## Compared with gomponents and templ

[gomponents](https://www.gomponents.com) takes the same approach, writing HTML as Go function calls, and is more mature and more widely used. [templ](https://templ.guide) has its own template syntax that compiles to Go.

rumble differs from gomponents in three ways:

- **Defaults callers can override.** In gomponents, a component that sets `type="button"` and is passed `Type("submit")` renders both attributes, and browsers use the first. rumble's `MergeModifiers` replaces the default.
- **Looser arguments.** Tag functions take `...any`, so you can pass bare strings, numbers and attributes in any order. The trade-off is that the compiler can't catch a wrong argument; rumble writes unexpected values as text so the mistake shows up in the page.
- **htmx built in**, rather than in a separate package.

If you want compile-time checking of every argument or a larger ecosystem, use gomponents.

## Development

```bash
go test ./...
```

```bash
go test -run '^$' -bench . -benchmem
```

## License

MIT. See [LICENSE](LICENSE).
