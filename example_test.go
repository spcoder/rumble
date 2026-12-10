package rumble_test

import (
	"bytes"
	"context"
	"fmt"
	"log"

	. "github.com/spcoder/rumble"
)

type todo struct {
	ID    int
	Title string
	Done  bool
}

func Example() {
	todos := []todo{{1, "Buy <milk>", false}, {2, "Ship it", true}}

	list := UL(ID("todos"),
		ForEach(todos, func(t todo) Hypertext {
			return LI(Class("todo"), ClassWhen(t.Done, "done"),
				Span(t.Title),
				Button(
					HxPost(fmt.Sprintf("/todos/%d/toggle", t.ID)),
					HxTarget("closest li"),
					If(t.Done, Text("Undo"), Text("Done")),
				),
			)
		}),
	)

	fmt.Println(list)
	// Output:
	// <ul id="todos"><li class="todo"><span>Buy &lt;milk&gt;</span><button hx-post="/todos/1/toggle" hx-target="closest li">Done</button></li><li class="todo done"><span>Ship it</span><button hx-post="/todos/2/toggle" hx-target="closest li">Undo</button></li></ul>
}

func ExampleForEach() {
	fruits := []string{"Apple", "Banana"}

	fmt.Println(UL(ForEach(fruits, func(f string) Hypertext { return LI(f) })))
	// Output:
	// <ul><li>Apple</li><li>Banana</li></ul>
}

// With only calls the function when there's a value, so it can read
// through a pointer that may be nil.
func ExampleWith() {
	type user struct{ Name string }
	greeting := func(u *user) Hypertext { return P("Hello, ", u.Name) }

	var guest *user
	fmt.Println(Div(With(guest, greeting)))
	fmt.Println(Div(With(&user{Name: "Ada"}, greeting)))
	fmt.Println(Div(WithElse(guest, greeting, P("Please sign in"))))
	// Output:
	// <div></div>
	// <div><p>Hello, Ada</p></div>
	// <div><p>Please sign in</p></div>
}

// Render writes to any io.Writer, such as an http.ResponseWriter.
func ExampleHypertext_Render() {
	var buf bytes.Buffer
	if err := P("Hello").Render(context.Background(), &buf); err != nil {
		log.Fatal(err)
	}

	fmt.Println(buf.String())
	// Output:
	// <p>Hello</p>
}

// A component can take default attributes that callers override or add to.
func ExampleMergeModifiers() {
	primaryButton := func(label string, mods ...AttributeModifier) Hypertext {
		defaults := []AttributeModifier{Type("button"), Class("btn btn-primary")}
		return Button(MergeModifiers(defaults, mods...), label)
	}

	fmt.Println(primaryButton("Cancel"))
	fmt.Println(primaryButton("Save", Type("submit"), Class("w-full")))
	// Output:
	// <button type="button" class="btn btn-primary">Cancel</button>
	// <button type="submit" class="btn btn-primary w-full">Save</button>
}

// ReplaceClass lets a component's caller replace its default classes
// instead of adding to them, which avoids conflicting utility classes.
func ExampleReplaceClass() {
	card := func(mods ...AttributeModifier) Hypertext {
		return Div(MergeModifiers([]AttributeModifier{Class("card px-4")}, mods...))
	}

	fmt.Println(card(Class("px-6")))
	fmt.Println(card(ReplaceClass("card px-6")))
	// Output:
	// <div class="card px-4 px-6"></div>
	// <div class="card px-6"></div>
}

// Href, Src and Action replace URLs that could run script.
func ExampleHref() {
	fmt.Println(A(Href("/profile"), "Profile"))
	fmt.Println(A(Href("javascript:alert(1)"), "Click"))
	// Output:
	// <a href="/profile">Profile</a>
	// <a href="about:invalid#rumble">Click</a>
}

func ExampleText() {
	fmt.Println(P(Text("<script>alert(1)</script>")))
	fmt.Println(P(Raw("<em>trusted markup</em>")))
	// Output:
	// <p>&lt;script&gt;alert(1)&lt;/script&gt;</p>
	// <p><em>trusted markup</em></p>
}

func ExampleDocument() {
	page := Document(DocumentProps{
		Title: "Todos",
		Lang:  "en",
		Head:  []any{Stylesheet("/app.css")},
		Body:  []any{HxBoost("true"), Main(H1("Todos"))},
	})
	fmt.Println(page)
	// Output:
	// <!doctype html><html lang="en"><head><meta charset="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/><title>Todos</title><link rel="stylesheet" href="/app.css"/></head><body hx-boost="true"><main><h1>Todos</h1></main></body></html>
}

// Script and Style text isn't HTML-escaped, but it can't close its element early.
func ExampleScript() {
	fmt.Println(Script(`if (a < b) { console.log("</script>") }`))
	// Output:
	// <script>if (a < b) { console.log("<\/script>") }</script>
}

// El builds tags that rumble doesn't define, such as custom elements.
func ExampleEl() {
	fmt.Println(El("sl-button", Attr("variant", "primary"), "Save"))
	// Output:
	// <sl-button variant="primary">Save</sl-button>
}
