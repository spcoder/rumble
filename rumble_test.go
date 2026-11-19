package rumble

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Hypertext must satisfy templ's Component interface.
var _ interface {
	Render(ctx context.Context, w io.Writer) error
} = Hypertext{}

type htmlTest struct {
	name string
	got  Hypertext
	want string
}

func runHTMLTests(t *testing.T, tests []htmlTest) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.got.String(); got != tt.want {
				t.Errorf("\ngot:  %s\nwant: %s", got, tt.want)
			}
		})
	}
}

type stringer string

func (s stringer) String() string { return string(s) }

func TestEscaping(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"string child", Div(`<b>&'"`), `<div>&lt;b&gt;&amp;&#39;&#34;</div>`},
		{"byte child", Div([]byte("<b>")), `<div>&lt;b&gt;</div>`},
		{"Text", Div(Text("<script>alert(1)</script>")), `<div>&lt;script&gt;alert(1)&lt;/script&gt;</div>`},
		{"Text at top level", Text("a < b"), `a &lt; b`},
		{"Raw", Div(Raw("<b>hi</b>")), `<div><b>hi</b></div>`},
		{"RawBytes", Div(RawBytes([]byte("<b>hi</b>"))), `<div><b>hi</b></div>`},
		{"Nbsp", Span(Nbsp()), `<span>&nbsp;</span>`},
		{"attribute value", Div(ID(`"><script>`)), `<div id="&#34;&gt;&lt;script&gt;"></div>`},
		{"CoalesceText", CoalesceText("", "<x>"), `&lt;x&gt;`},
		{"Stringer", Div(stringer("<x>")), `<div>&lt;x&gt;</div>`},
		{"no special characters", P("plain text"), `<p>plain text</p>`},
	})
}

func TestRawBytesCopies(t *testing.T) {
	b := []byte("<b>")
	h := RawBytes(b)
	b[1] = 'i'
	if got := h.String(); got != "<b>" {
		t.Errorf("RawBytes changed after its input was modified: %s", got)
	}
}

func TestAttributeOrderIsDeterministic(t *testing.T) {
	want := `<input id="x" name="y" type="text" value="v" placeholder="p"/>`
	for i := 0; i < 100; i++ {
		got := Input(ID("x"), Name("y"), Type("text"), Value("v"), Placeholder("p")).String()
		if got != want {
			t.Fatalf("render %d\ngot:  %s\nwant: %s", i, got, want)
		}
	}
}

func TestAttributes(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"last set wins, first position kept", Div(ID("a"), Class("c"), ID("b")), `<div id="b" class="c"></div>`},
		{"classes are combined", Div(Class("a"), Class("b")), `<div class="a b"></div>`},
		{"empty class is ignored", Div(Class(""), Class("a"), Class("")), `<div class="a"></div>`},
		{"ClassWhen true", Div(Class("a"), ClassWhen(true, "b")), `<div class="a b"></div>`},
		{"ClassWhen false", Div(Class("a"), ClassWhen(false, "b")), `<div class="a"></div>`},
		{"AttrWhen true", Div(AttrWhen(true, "role", "alert")), `<div role="alert"></div>`},
		{"AttrWhen false", Div(AttrWhen(false, "role", "alert")), `<div></div>`},
		{"boolean attributes", Input(Required(), Disabled(), AutoFocus()), `<input required="required" disabled="disabled" autofocus="autofocus"/>`},
		{"uncalled boolean attributes", Input(Required, Disabled), `<input required="required" disabled="disabled"/>`},
		{"Data", Div(Data("user-id", "7")), `<div data-user-id="7"></div>`},
		{"Aria", Button(Aria("label", "Close"), Aria("expanded", "false")), `<button aria-label="Close" aria-expanded="false"></button>`},
		{"Role and Hidden", Div(Role("alert"), Hidden), `<div role="alert" hidden="hidden"></div>`},
		{"For", Label(For("email"), "Email"), `<label for="email">Email</label>`},
		{"Target", A(Href("/docs"), Target("_blank")), `<a href="/docs" target="_blank"></a>`},
		{"Width and Height", Img(Src("a.png"), Width("16"), Height("9")), `<img src="a.png" width="16" height="9"/>`},
		{"Selected", Option(Value("a"), Selected, "A"), `<option value="a" selected="selected">A</option>`},
		{"SelectedWhen true", Option(Value("a"), SelectedWhen(true)), `<option value="a" selected="selected"></option>`},
		{"SelectedWhen false", Option(Value("a"), SelectedWhen(false)), `<option value="a"></option>`},
		{"Attr", Div(Attr("aria-label", "Close")), `<div aria-label="Close"></div>`},
		{"htmx", Button(HxPost("/save"), HxTarget("#out"), HxSwap("outerHTML"), HxSwapOob("true")), `<button hx-post="/save" hx-target="#out" hx-swap="outerHTML" hx-swap-oob="true"></button>`},
		{"slice of modifiers", Div([]AttributeModifier{ID("a"), Class("b")}), `<div id="a" class="b"></div>`},
		{"zero modifier", Div(AttributeModifier{}), `<div></div>`},
	})
}

func TestSrcBase64(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"png", Img(SrcPng([]byte("hi"))), `<img src="data:image/png;base64,aGk="/>`},
		{"padding", Img(SrcJpeg([]byte("a"))), `<img src="data:image/jpeg;base64,YQ=="/>`},
		{"gif", Img(SrcGif(nil)), `<img src="data:image/gif;base64,"/>`},
		{"webp", Img(SrcWebp([]byte("abc"))), `<img src="data:image/webp;base64,YWJj"/>`},
		{"avif", Img(SrcAvif([]byte("abc"))), `<img src="data:image/avif;base64,YWJj"/>`},
	})
}

func TestVoidElements(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"br", Br(), `<br/>`},
		{"hr", Hr(), `<hr/>`},
		{"meta", Meta(Charset("utf-8")), `<meta charset="utf-8"/>`},
		{"link", Link(Rel("icon"), Href("/f.ico")), `<link rel="icon" href="/f.ico"/>`},
		{"Stylesheet", Stylesheet("/app.css"), `<link rel="stylesheet" href="/app.css"/>`},
		{"img ignores children", Img(Src("a.png"), "child", Span("x")), `<img src="a.png"/>`},
		{"input", Input(Type("text")), `<input type="text"/>`},
		{"ImgWhen true", ImgWhen(true, Src("a.png")), `<img src="a.png"/>`},
		{"ImgWhen false", ImgWhen(false, Src("a.png")), ``},
		{"InputWhen true", InputWhen(true, Type("text")), `<input type="text"/>`},
		{"uncalled void tag as child", P("a", Br, "b"), `<p>a<br/>b</p>`},
	})
}

func TestWhenTags(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"DivWhen true", DivWhen(true, Class("a"), "x"), `<div class="a">x</div>`},
		{"DivWhen false", DivWhen(false, Class("a"), "x"), ``},
		{"SpanWhen true", SpanWhen(true, "x"), `<span>x</span>`},
		{"ScriptWhen true", ScriptWhen(true, Src("/a.js"), Defer), `<script src="/a.js" defer="defer"></script>`},
		{"ScriptWhen false", ScriptWhen(false, Src("/a.js")), ``},
	})
}

func TestHTMLDoctype(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"html", HTML(Lang("en"), Title("Hi")), `<!doctype html><html lang="en"><title>Hi</title></html>`},
	})
}

func TestRawTextElements(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"script text isn't HTML-escaped", Script(`if (a < b && c > d) { go("x") }`), `<script>if (a < b && c > d) { go("x") }</script>`},
		{"style text isn't HTML-escaped", Style(`ul > li { content: "&" }`), `<style>ul > li { content: "&" }</style>`},
		{"script can't be closed early", Script(`"</script><b>"`), `<script>"<\/script><b>"</script>`},
		{"style can't be closed early", Style(`a::after { content: "</style>" }`), `<style>a::after { content: "<\/style>" }</style>`},
		{"closing split across children", Script("x = '<", "/script>'"), `<script>x = '<\/script>'</script>`},
		{"closing split across a fragment", Script("<", Fragment("/script>")), `<script><\/script></script>`},
		{"closing after a trusted lt", Script(Raw("<"), "/script>"), `<script><\/script></script>`},
		{"slash not after lt", Script("a", "/b"), `<script>a/b</script>`},
		{"empty text", Script("<", "", "/"), `<script><\/</script>`},
		{"El script", El("SCRIPT", "a < b"), `<SCRIPT>a < b</SCRIPT>`},
		{"Raw is unchanged", Script(Raw("</b>")), `<script></b></script>`},
		{"nested elements are escaped", Script(Span("<")), `<script><span>&lt;</span></script>`},
		{"text after a nested element", Script(Span("x"), "/"), `<script><span>x</span>/</script>`},
		{"other elements are escaped", Div(Script("<"), "<"), `<div><script><</script>&lt;</div>`},
	})
}

func TestChildTypes(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"int", Td(42), `<td>42</td>`},
		{"other numbers", Td(int64(7), " ", uint8(8), " ", 3.5), `<td>7 8 3.5</td>`},
		{"bool is visible, not dropped", Td(true), `<td>true</td>`},
		{"nil is ignored", Td(nil, "x"), `<td>x</td>`},
		{"Nothing is ignored", Td(Nothing(), "x", Nothing), `<td>x</td>`},
		{"zero Hypertext is ignored", Td(Hypertext{}, "x"), `<td>x</td>`},
		{"slice of Hypertext", Ul([]Hypertext{Li("a"), Li("b")}), `<ul><li>a</li><li>b</li></ul>`},
		{"slice of any", Div([]any{Class("c"), "a", Span("b"), 1}), `<div class="c">a<span>b</span>1</div>`},
		{"nested slice of any", Div([]any{[]any{ID("x"), "y"}}), `<div id="x">y</div>`},
		{"uncalled tag", Div(Hr), `<div><hr/></div>`},
		{"uncalled content", Div(Nbsp), `<div>&nbsp;</div>`},
		{"uncalled modifier", Button(Disabled), `<button disabled="disabled"></button>`},
		{"Stringer", Div(stringer("hi")), `<div>hi</div>`},
	})
}

func TestNothing(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"Nothing", Nothing(), ``},
		{"zero value", Hypertext{}, ``},
		{"empty Fragment", Fragment(), ``},
		{"in a tag", Div(Nothing()), `<div></div>`},
	})
	if Nothing() != (Hypertext{}) {
		t.Error("Nothing should equal the zero Hypertext")
	}
}

func TestFragment(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"mixed children", Fragment("a<", Span("b"), 1, []byte("&")), `a&lt;<span>b</span>1&amp;`},
		{"modifiers are ignored", Fragment(Class("x"), "a"), `a`},
		{"nested in a tag", Div(Fragment(Span("a"), Span("b"))), `<div><span>a</span><span>b</span></div>`},
	})
}

func TestControlFlow(t *testing.T) {
	items := []string{"a", "<b>"}
	runHTMLTests(t, []htmlTest{
		{"If true", If(true, Text("yes"), Text("no")), `yes`},
		{"If false", If(false, Text("yes"), Text("no")), `no`},
		{"When true", Div(When(true, Span("a"), Span("b"))), `<div><span>a</span><span>b</span></div>`},
		{"When false", Div(When(false, Span("a"))), `<div></div>`},
		{"When with nothing", Div(When(true)), `<div></div>`},
		{"ForEach", Ul(ForEach(items, func(s string) Hypertext { return Li(s) })), `<ul><li>a</li><li>&lt;b&gt;</li></ul>`},
		{"ForEach empty", Ul(ForEach([]string{}, func(s string) Hypertext { return Li(s) })), `<ul></ul>`},
		{"ForEachWithIndex", Ul(ForEachWithIndex(items, func(i int, s string) Hypertext { return Li(i, ":", s) })), `<ul><li>0:a</li><li>1:&lt;b&gt;</li></ul>`},
		{"ForEachSeq", Ul(ForEachSeq(slices.Values(items), func(s string) Hypertext { return Li(s) })), `<ul><li>a</li><li>&lt;b&gt;</li></ul>`},
		{"ForEachSeq empty", Ul(ForEachSeq(slices.Values([]string{}), func(s string) Hypertext { return Li(s) })), `<ul></ul>`},
		{"ForEachSeq2", Ul(ForEachSeq2(slices.All(items), func(i int, s string) Hypertext { return Li(i, ":", s) })), `<ul><li>0:a</li><li>1:&lt;b&gt;</li></ul>`},
		{"ForEachSeq2 empty", Ul(ForEachSeq2(maps.All(map[string]int{}), func(k string, v int) Hypertext { return Li(k, v) })), `<ul></ul>`},
	})
}

func TestMergeModifiers(t *testing.T) {
	defaults := []AttributeModifier{Type("button"), Class("btn")}
	runHTMLTests(t, []htmlTest{
		{"no overrides", Button(MergeModifiers(defaults), "Go"), `<button type="button" class="btn">Go</button>`},
		{"override replaces default in place", Button(MergeModifiers(defaults, Type("submit")), "Go"), `<button type="submit" class="btn">Go</button>`},
		{"classes are combined", Button(MergeModifiers(defaults, Class("wide")), "Go"), `<button type="button" class="btn wide">Go</button>`},
		{"new attributes are added", Button(MergeModifiers(defaults, HxPost("/save")), "Go"), `<button type="button" class="btn" hx-post="/save">Go</button>`},
		{"ClassWhen on both sides is combined", Div(MergeModifiers([]AttributeModifier{ClassWhen(true, "a")}, ClassWhen(true, "b"))), `<div class="a b"></div>`},
		{"false AttrWhen keeps the default", Button(MergeModifiers(defaults, AttrWhen(false, "type", "submit"))), `<button type="button" class="btn"></button>`},
		{"true AttrWhen replaces the default", Button(MergeModifiers(defaults, AttrWhen(true, "type", "submit"))), `<button type="submit" class="btn"></button>`},
		{"false CheckedWhen keeps the default", Input(MergeModifiers([]AttributeModifier{CheckedWhen(true)}, CheckedWhen(false))), `<input checked="checked"/>`},
		{"later override wins", Button(MergeModifiers(defaults, Type("submit"), Type("reset"))), `<button type="reset" class="btn"></button>`},
	})
}

func TestMergeModifiersComposes(t *testing.T) {
	button := func(label string, mods ...AttributeModifier) Hypertext {
		return Button(MergeModifiers([]AttributeModifier{Type("button"), Class("btn")}, mods...), label)
	}
	dangerButton := func(label string, mods ...AttributeModifier) Hypertext {
		return button(label, MergeModifiers([]AttributeModifier{Class("btn-danger"), HxConfirm("Sure?")}, mods...)...)
	}

	runHTMLTests(t, []htmlTest{
		{"defaults from both components", dangerButton("Delete"), `<button type="button" class="btn btn-danger" hx-confirm="Sure?">Delete</button>`},
		{"caller overrides the inner component", dangerButton("Delete", HxConfirm("Really?"), Type("submit")), `<button type="submit" class="btn btn-danger" hx-confirm="Really?">Delete</button>`},
	})
}

func TestSlots(t *testing.T) {
	m := SlotMap{"title": Text("Hello")}
	if got := Slot(m, "title", Text("default")).String(); got != "Hello" {
		t.Errorf("Slot found = %q", got)
	}
	if got := Slot(m, "missing", Text("default")).String(); got != "default" {
		t.Errorf("Slot missing = %q", got)
	}
	if got := Slot(m, "", Text("default")).String(); got != "default" {
		t.Errorf("Slot empty name = %q", got)
	}
	if !HasSlot(m, "title") || HasSlot(m, "missing") || HasSlot(m, "") {
		t.Error("HasSlot gave the wrong answer")
	}
}

func TestCoalesceText(t *testing.T) {
	if got := CoalesceText("", "a", "b").String(); got != "a" {
		t.Errorf("CoalesceText = %q", got)
	}
	if got := CoalesceText("", ""); got != Nothing() {
		t.Errorf("CoalesceText all empty = %#v", got)
	}
}

func TestDeepNesting(t *testing.T) {
	want := `<div class="level">some text <div class="level">some text <span>leaf</span></div></div>`
	if got := benchDeep(2).String(); got != want {
		t.Errorf("\ngot:  %s\nwant: %s", got, want)
	}
	// Deep enough to catch accidental quadratic behaviour or stack problems.
	if got := benchDeep(10000).String(); !strings.HasSuffix(got, "</div>") {
		t.Error("deep tree didn't render completely")
	}
}

func TestRenderMatchesString(t *testing.T) {
	page := benchPage(benchRows(200)) // larger than the 4 KB write buffer
	want := page.String()

	writers := map[string]func() (io.Writer, func() string){
		"bytes.Buffer": func() (io.Writer, func() string) {
			var b bytes.Buffer
			return &b, b.String
		},
		"strings.Builder": func() (io.Writer, func() string) {
			var b strings.Builder
			return &b, b.String
		},
		"bufio.Writer": func() (io.Writer, func() string) {
			var b bytes.Buffer
			bw := bufio.NewWriter(&b)
			return bw, func() string { bw.Flush(); return b.String() }
		},
		"plain io.Writer": func() (io.Writer, func() string) {
			var b bytes.Buffer
			return struct{ io.Writer }{&b}, b.String
		},
	}

	for name, newWriter := range writers {
		t.Run(name, func(t *testing.T) {
			w, result := newWriter()
			if err := page.Render(context.Background(), w); err != nil {
				t.Fatal(err)
			}
			if got := result(); got != want {
				t.Errorf("Render output differs from String (len %d vs %d)", len(got), len(want))
			}
		})
	}
}

func TestRenderIsRepeatable(t *testing.T) {
	h := Div(Class("a"), Span("b"), ForEach([]int{1, 2}, func(i int) Hypertext { return I(i) }))
	if first, second := h.String(), h.String(); first != second {
		t.Errorf("rendering twice gave different output:\n%s\n%s", first, second)
	}
}

type failingWriter struct{ writes int }

var errWrite = errors.New("write failed")

func (f *failingWriter) Write(p []byte) (int, error) {
	f.writes++
	return 0, errWrite
}

func TestRenderReturnsWriteErrors(t *testing.T) {
	for name, h := range map[string]Hypertext{
		"small": Div("x"),
		"large": benchPage(benchRows(200)),
	} {
		t.Run(name, func(t *testing.T) {
			w := &failingWriter{}
			if err := h.Render(context.Background(), w); !errors.Is(err, errWrite) {
				t.Fatalf("got error %v, want %v", err, errWrite)
			}
			if w.writes != 1 {
				t.Errorf("kept writing after an error: %d writes", w.writes)
			}
		})
	}
}

type failingStringWriter struct{ failingWriter }

func (f *failingStringWriter) WriteString(s string) (int, error) { return f.Write([]byte(s)) }

func TestWriterStopsAfterFirstError(t *testing.T) {
	fw := &failingStringWriter{}
	w := writer{w: fw, afterLT: true}
	w.rawText("/script>")
	w.str("<b>")
	w.escaped("<b>")
	w.rawText("x")
	if !errors.Is(w.err, errWrite) {
		t.Fatalf("got error %v, want %v", w.err, errWrite)
	}
	if fw.writes != 1 {
		t.Errorf("kept writing after an error: %d writes", fw.writes)
	}
}

func TestConcurrentRendering(t *testing.T) {
	page := benchPage(benchRows(50))
	want := page.String()

	var wg sync.WaitGroup
	errs := make(chan string, 16)
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				if got := page.String(); got != want {
					errs <- "String"
					return
				}
				var b bytes.Buffer
				if err := page.Render(context.Background(), struct{ io.Writer }{&b}); err != nil || b.String() != want {
					errs <- "Render"
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Errorf("%s gave different output when called concurrently", e)
	}
}

type tagFunc = func(...any) Hypertext

func TestTagNames(t *testing.T) {
	normal := map[string]tagFunc{
		"head": Head, "body": Body, "title": Title, "style": Style, "script": Script,
		"noscript": NoScript, "template": Template,
		"header": Header, "footer": Footer, "nav": Nav, "main": Main, "section": Section,
		"article": Article, "aside": Aside, "address": Address, "hgroup": HGroup, "search": Search,
		"h1": H1, "h2": H2, "h3": H3, "h4": H4, "h5": H5, "h6": H6,
		"div": Div, "p": P, "pre": Pre, "blockquote": BlockQuote, "figure": Figure,
		"figcaption": FigCaption, "ol": Ol, "ul": Ul, "li": Li, "menu": Menu, "dl": Dl, "dt": Dt, "dd": Dd,
		"a": A, "span": Span, "strong": Strong, "em": Em, "b": B, "i": I, "u": U, "s": S,
		"small": Small, "mark": Mark, "code": Code, "kbd": Kbd, "samp": Samp, "var": Var,
		"sub": Sub, "sup": Sup, "abbr": Abbr, "cite": Cite, "q": Q, "dfn": Dfn, "time": Time,
		"del": Del, "ins": Ins, "bdi": Bdi, "bdo": Bdo, "ruby": Ruby, "rt": Rt, "rp": Rp,
		"form": Form, "fieldset": Fieldset, "legend": Legend, "label": Label, "button": Button,
		"textarea": TextArea, "select": Select, "option": Option, "optgroup": OptGroup,
		"datalist": DataList, "output": Output, "progress": Progress, "meter": Meter,
		"picture": Picture, "video": Video, "audio": Audio, "iframe": IFrame, "canvas": Canvas,
		"table": Table, "caption": Caption, "colgroup": ColGroup, "thead": THead, "tbody": TBody,
		"tfoot": TFoot, "tr": Tr, "th": Th, "td": Td,
		"details": Details, "summary": Summary, "dialog": Dialog,
	}
	void := map[string]tagFunc{
		"meta": Meta, "base": Base, "link": Link, "hr": Hr, "br": Br, "wbr": Wbr,
		"input": Input, "img": Img, "source": Source, "track": Track, "embed": Embed, "col": Col,
	}

	check := func(name string, tag tagFunc, want string) {
		t.Helper()
		if got := tag("x").String(); got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	for name, tag := range normal {
		check(name, tag, "<"+name+">x</"+name+">")
	}
	for name, tag := range void {
		check(name, tag, "<"+name+"/>")
	}
	check("html", HTML, "<!doctype html><html>x</html>")
}

func TestAttributeNames(t *testing.T) {
	valued := map[string]func(string) AttributeModifier{
		"id": ID, "lang": Lang, "charset": Charset, "content": Content, "name": Name,
		"value": Value, "type": Type, "autocomplete": AutoComplete, "autocorrect": AutoCorrect,
		"href": Href, "rel": Rel, "method": Method, "action": Action, "placeholder": Placeholder,
		"tabindex": TabIndex, "rows": Rows, "src": Src, "alt": Alt, "style": InlineStyle,
		"shadowrootmode": ShadowRootMode, "onclick": OnClick, "onchange": OnChange,
		"oninput": OnInput, "onkeydown": OnKeyDown,
		"hx-get": HxGet, "hx-post": HxPost, "hx-put": HxPut, "hx-patch": HxPatch,
		"hx-delete": HxDelete, "hx-trigger": HxTrigger, "hx-target": HxTarget, "hx-swap": HxSwap,
		"hx-swap-oob": HxSwapOob, "hx-indicator": HxIndicator, "hx-confirm": HxConfirm,
		"hx-include": HxInclude, "hx-boost": HxBoost,
	}
	boolean := map[string]func() AttributeModifier{
		"autofocus": AutoFocus, "checked": Checked, "defer": Defer, "disabled": Disabled,
		"hidden": Hidden, "multiple": Multiple, "readonly": ReadOnly, "required": Required,
		"selected": Selected,
	}
	booleanWhen := map[string]func(bool) AttributeModifier{
		"checked": CheckedWhen, "disabled": DisabledWhen, "hidden": HiddenWhen,
		"readonly": ReadOnlyWhen, "required": RequiredWhen, "selected": SelectedWhen,
	}

	check := func(name string, got Hypertext, want string) {
		t.Helper()
		if s := got.String(); s != want {
			t.Errorf("%s: got %s, want %s", name, s, want)
		}
	}
	for name, mod := range valued {
		check(name, Div(mod("v")), `<div `+name+`="v"></div>`)
	}
	for name, mod := range boolean {
		check(name, Div(mod()), `<div `+name+`="`+name+`"></div>`)
	}
	for name, mod := range booleanWhen {
		check(name+" true", Div(mod(true)), `<div `+name+`="`+name+`"></div>`)
		check(name+" false", Div(mod(false)), `<div></div>`)
	}
}

func TestEl(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"custom element", El("my-widget", Class("x"), Data("id", "1"), "hi <there>"), `<my-widget class="x" data-id="1">hi &lt;there&gt;</my-widget>`},
		{"no arguments", El("slot"), `<slot></slot>`},
		{"nested", El("svg", Attr("viewBox", "0 0 1 1"), El("path", Attr("d", "M0 0"))), `<svg viewBox="0 0 1 1"><path d="M0 0"></path></svg>`},
		{"void", VoidEl("area", Href("/"), Alt("Home"), "ignored"), `<area href="/" alt="Home"/>`},
		{"merged modifiers", El("x-btn", MergeModifiers([]AttributeModifier{Type("button")}, Type("submit"))), `<x-btn type="submit"></x-btn>`},
	})
}

func TestDocument(t *testing.T) {
	runHTMLTests(t, []htmlTest{
		{"minimal", Document(DocumentProps{Title: "Home"}),
			`<!doctype html><html><head>` +
				`<meta charset="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/>` +
				`<title>Home</title></head><body></body></html>`},
		{"everything", Document(DocumentProps{
			Title:       "Tom & Jerry",
			Description: `A "classic"`,
			Lang:        "en",
			Head:        []any{Stylesheet("/app.css"), Script(Src("/htmx.js"), Defer)},
			Body:        []any{HxBoost("true"), Class("dark"), Main(H1("Hi"))},
		}),
			`<!doctype html><html lang="en"><head>` +
				`<meta charset="utf-8"/><meta name="viewport" content="width=device-width, initial-scale=1"/>` +
				`<title>Tom &amp; Jerry</title><meta name="description" content="A &#34;classic&#34;"/>` +
				`<link rel="stylesheet" href="/app.css"/><script src="/htmx.js" defer="defer"></script>` +
				`</head><body hx-boost="true" class="dark"><main><h1>Hi</h1></main></body></html>`},
	})
}
