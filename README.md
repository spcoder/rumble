# rumble

[![Go Reference](https://pkg.go.dev/badge/github.com/spcoder/rumble.svg)](https://pkg.go.dev/github.com/spcoder/rumble)
[![CI](https://github.com/spcoder/rumble/actions/workflows/ci.yml/badge.svg)](https://github.com/spcoder/rumble/actions/workflows/ci.yml)

An HTML builder for Go. Write HTML as plain Go function calls, build components whose default
attributes callers can override, and stream the result to an `http.ResponseWriter`.

```go
UL(ID("todos"),
	ForEach(todos, func(t Todo) Hypertext {
		return LI(Class("todo"), ClassWhen(t.Done, "done"),
			Span(t.Title),
			Form(Method("post"), Action(fmt.Sprintf("/todos/%d/toggle", t.ID)),
				Button("Toggle"),
			),
		)
	}),
)
```

rumble has no dependencies. v0.11.0 is the release candidate for v1.0.0: the API is meant to be
final, so please [open an issue](https://github.com/spcoder/rumble/issues) if something should
change before then.

## Install

```bash
go get github.com/spcoder/rumble
```

It needs Go 1.23 or later.

## Example apps

Two todo apps, each in one file, add, complete and delete todos the same way, so you can compare
them:

- [examples/todo](examples/todo/main.go) uses plain HTML forms. Each change posts a form, and the
  server redirects back to the page.
- [examples/todo-htmx](examples/todo-htmx/main.go) uses htmx. Each change swaps in an HTML fragment
  from the server, without reloading the page.

Run one from a clone of this repository and open http://localhost:8088:

```bash
go run ./examples/todo
```

```bash
go run ./examples/todo-htmx
```

## Elements, attributes and text

Every HTML element is a function, with two exceptions covered below. Pass it attributes, child
elements and text in any order:

```go
import . "github.com/spcoder/rumble"

Div(Class("card"), ID("intro"),
	H2("Hello"),
	P("Strings are escaped: <b>"),
)
```

```html
<div class="card" id="intro"><h2>Hello</h2><p>Strings are escaped: &lt;b&gt;</p></div>
```

Attributes render in the order you set them. Setting the same attribute twice keeps the last value,
except `Class`, which adds to the list of classes. Numbers and other values are written as text, so
`TD(42)` gives `<td>42</td>`. A pointer such as `*int` is written as its address, so dereference it,
or use `With` when it may be nil.

`Class` takes several values and joins them with spaces, so a long list of utility classes can be
split across lines. A list you use in several places can live in a constant:

```go
const errorText = "text-sm font-bold text-danger"

P(Class(errorText), err.Error())
UL(Class(
	"grid gap-4",
	"md:grid-cols-2 lg:grid-cols-3",
))
```

Boolean attributes such as `Disabled`, `Required` and `Checked` are functions with no arguments. Tag
functions accept them, like `BR` and `Nothing`, without the call, and the common ones have a `When`
version, such as `DisabledWhen`:

```go
Button(Disabled, "Save")
Input(Type("email"), Required, ReadOnlyWhen(true))
```

```html
<button disabled="disabled">Save</button>
<input type="email" required="required" readonly="readonly"/>
```

The examples dot-import rumble so the code reads like HTML. staticcheck warns about dot imports
(ST1001), so allow rumble in your `staticcheck.conf`:

```toml
dot_import_whitelist = ["github.com/spcoder/rumble"]
```

A dot import also won't compile if your package declares a name rumble uses, such as `Title` or
`Header`, so keep your views in their own package. If you'd rather not dot-import, import rumble
with a short name and write `r.Div(...)` instead.

For anything rumble doesn't define, such as custom elements, use `El`, and `VoidEl` for elements
without a closing tag. `<slot>` and `<data>` need `El` too, because `Slot` and `Data` are taken by
other helpers. Use `Attr` for any attribute:

```go
El("sl-button", Attr("variant", "primary"), "Save")
```

```html
<sl-button variant="primary">Save</sl-button>
```

`Data` and `Aria` set `data-*` and `aria-*` attributes, e.g. `Aria("label", "Close")`.

## Components with defaults callers can override

A component can take default attributes and let callers replace or add to them with
`MergeModifiers`:

```go
func PrimaryButton(label string, mods ...AttributeModifier) Hypertext {
	defaults := []AttributeModifier{Type("button"), Class("btn btn-primary")}
	return Button(MergeModifiers(defaults, mods...), label)
}

PrimaryButton("Cancel")
PrimaryButton("Save", Type("submit"), Class("w-full"), ID("save"))
```

```html
<button type="button" class="btn btn-primary">Cancel</button>
<button type="submit" class="btn btn-primary w-full" id="save">Save</button>
```

The caller's `Type` replaced the default, and their `Class` was added to it. Other attributes are
added as usual.

Because classes are added, a caller's `px-6` doesn't override a default `px-4`: both are written,
and the order of rules in the stylesheet decides which wins. To replace the default classes instead,
pass `ReplaceClass` with every class you want:

```go
PrimaryButton("Save", ReplaceClass("btn btn-primary px-6"))
```

```html
<button type="button" class="btn btn-primary px-6">Save</button>
```

Components can also take named pieces of content with `SlotMap`:

```go
func Card(slots SlotMap) Hypertext {
	return Div(Class("card"),
		Slot(slots, "header", H2("Untitled")),
		Slot(slots, "body", Nothing()),
	)
}

Card(SlotMap{"body": P("Hello")})
```

```html
<div class="card"><h2>Untitled</h2><p>Hello</p></div>
```

## Conditions and loops

```go
UL(
	ForEach(items, func(it Item) Hypertext {
		return LI(ClassWhen(it.Selected, "selected"), it.Name)
	}),
)

Div(
	If(loggedIn, A(Href("/logout"), "Log out"), A(Href("/login"), "Log in")),
	When(isAdmin, A(Href("/admin"), "Admin")),
	When(user.Avatar != "", Img(Src(user.Avatar), Alt(""))),
	WithElse(order.Shipment, shipmentStatus, P("Not shipped yet")),
	Input(Type("checkbox"), CheckedWhen(done), DisabledWhen(locked), AttrWhen(locked, "title", "Locked")),
)
```

`ForEachWithIndex` also passes each item's index, first, like a range loop. `ForEachSeq` and
`ForEachSeq2` do the same for iterators, such as rows streamed from a database or `maps.All`. Maps
are iterated in a different order each time, so sort them first when the markup should be the same
on every render.

`When` renders its content only when the condition is true. Like `If`, its content is built either
way, so `When(user != nil, P(user.Name))` panics when `user` is nil. `With` calls a function only
when a value isn't empty (`nil`, `""` or `0`) and passes it the value, so `shipmentStatus` above is
never called with nil. `WithElse` also takes content for the empty case. Zero counts as empty, so
use a pointer when zero is a real value. For any other condition, use a plain `if` in a helper
function.

## Full pages

`Document` writes the doctype, charset, a mobile-friendly viewport and the title for you:

```go
Document(DocumentProps{
	Title: "Todos",
	Lang:  "en",
	Head:  []any{Stylesheet("/app.css"), Script(Src("/app.js"), Defer)},
	Body:  []any{Class("app"), Main(H1("Todos"), TodoList(todos))},
})
```

Attribute modifiers in `Body`, like `Class` here, are applied to the `<body>` element. You can also
build the page yourself with `HTML`, `Head` and `Body`.

## Rendering

`String()` returns the HTML. `Render(ctx, w)` writes it to any `io.Writer`, such as an
`http.ResponseWriter`:

```go
func todosHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := TodoList(loadTodos()).Render(r.Context(), w); err != nil {
		log.Println(err)
	}
}
```

`Render` has the same signature as [templ](https://templ.guide)'s `Component` interface, so rumble
values can be used anywhere a templ component is expected.

## htmx

The common [htmx](https://htmx.org) attributes are built in: `HxGet`, `HxPost`, `HxPut`, `HxPatch`,
`HxDelete`, `HxTarget`, `HxSwap`, `HxSwapOOB`, `HxSelect`, `HxTrigger`, `HxIndicator`, `HxConfirm`,
`HxInclude`, `HxVals`, `HxHeaders`, `HxPushURL`, `HxReplaceURL`, `HxSync`, `HxExt`, `HxDisabledElt`
and `HxBoost`. `HxOn` runs code on an event:

```go
Form(HxPost("/todos"), HxOn(":after-request", "this.reset()"))
```

```html
<form hx-post="/todos" hx-on::after-request="this.reset()"></form>
```

Use `Attr` for the rest, e.g. `Attr("hx-params", "none")`.

## Escaping

Strings, `[]byte`, `Text`, numbers and attribute values are HTML-escaped. `Raw` and `RawBytes` write
markup as is, for HTML you trust.

Tag names (`El`), attribute names (`Attr`), `Data` and `Aria` keys, and `HxOn` events aren't
escaped, so they must never come from user input.

`Href`, `Src` and `Action` check URLs. One whose scheme isn't `http`, `https`, `mailto` or `tel`,
such as a `javascript:` URL, is written as `about:invalid#rumble`, and relative URLs are kept.
`Attr` doesn't check URLs, so use it for a URL you trust with another scheme, such as
`Attr("href", "sms:+15555550100")`. Other attributes that take URLs, such as `HxGet`, aren't
checked, so validate any user-supplied URL you pass them.

Text inside `Script` and `Style` isn't HTML-escaped, because browsers don't decode entities there,
so `Script("if (a < b) go()")` works as written. `</` is written as `<\/` instead, so the text can't
close the element. It's still code, so never put user input in it.

See [SECURITY.md](SECURITY.md) for what rumble guarantees and how to report a vulnerability.

## Compared with gomponents and templ

[gomponents](https://www.gomponents.com) takes the same approach, writing HTML as Go function calls,
and is more mature and more widely used. [templ](https://templ.guide) has its own template syntax
that compiles to Go.

rumble differs from gomponents in three ways:

- **Defaults callers can override.** In gomponents, a component that sets `type="button"` and is
  passed `Type("submit")` renders both attributes, and browsers use the first. rumble's
  `MergeModifiers` replaces the default.
- **Looser arguments.** Tag functions take `...any`, so you can pass bare strings, numbers and
  attributes in any order. The trade-off is that the compiler can't catch a wrong argument; rumble
  writes unexpected values as text so the mistake shows up in the page.
- **htmx built in**, rather than in a separate package.

If you want compile-time checking of every argument or a larger ecosystem, use gomponents.

## Development

```bash
go test ./...
```

```bash
go test -run '^$' -bench . -benchmem
```

```bash
go test -run '^$' -fuzz '^FuzzTextEscaping$' -fuzztime 30s
```

See [CHANGELOG.md](CHANGELOG.md) for what changed in each version and [RELEASING.md](RELEASING.md)
for how to release one.

## License

MIT. See [LICENSE](LICENSE).
