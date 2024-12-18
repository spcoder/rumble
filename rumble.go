package rumble

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
)

type Hypertext struct {
	markup string
	omit   bool
}

type SlotMap map[string]Hypertext

type attributes = map[string]string
type tagFunc func(args ...any) Hypertext
type tagWhen func(expr bool, args ...any) Hypertext
type attributeModifierFunc func(value string) AttributeModifier
type attributeModifierWhenFunc func(expr bool, value string) AttributeModifier

type AttributeModifier struct {
	attributeName string
	additive      bool
	modify        func(attrs attributes)
}

func attributeModifier(name string) attributeModifierFunc {
	return func(value string) AttributeModifier {
		return AttributeModifier{
			attributeName: name,
			additive:      false,
			modify: func(attrs attributes) {
				attrs[name] = value
			},
		}
	}
}

func additiveAttributeModifier(name string) attributeModifierFunc {
	return func(value string) AttributeModifier {
		return AttributeModifier{
			attributeName: name,
			additive:      true,
			modify: func(attrs attributes) {
				v := attrs[name]
				if v == "" {
					attrs[name] = value
				} else {
					attrs[name] = v + " " + value
				}
			},
		}
	}
}

func additiveAttributeModifierWhen(name string) attributeModifierWhenFunc {
	return func(expr bool, value string) AttributeModifier {
		if !expr {
			return AttributeModifier{
				attributeName: name,
				additive:      true,
				modify: func(attrs attributes) {
					return
				},
			}
		}
		return AttributeModifier{
			attributeName: name,
			modify: func(attrs attributes) {
				v := attrs[name]
				if v == "" {
					attrs[name] = value
				} else {
					attrs[name] = v + " " + value
				}
			},
		}
	}
}

func MergeModifiers(baseSlice []AttributeModifier, overrideSlice ...AttributeModifier) []any {
	merged := make([]any, 0)
	for _, o := range baseSlice {
		merged = append(merged, o)
	}

	for _, override := range overrideSlice {
		overridden := false

		for i, base := range baseSlice {
			if !base.additive && !override.additive && base.attributeName == override.attributeName {
				merged[i] = override
				overridden = true
				break
			}
		}

		if !overridden {
			merged = append(merged, override)
		}
	}

	return merged
}

func Slot(m SlotMap, s string, d Hypertext) Hypertext {
	if s == "" {
		return d
	}
	v, ok := m[s]
	if ok {
		return v
	}
	return d
}

func HasSlot(m SlotMap, s string) bool {
	if s == "" {
		return false
	}
	_, ok := m[s]
	return ok
}

func CoelsceText(vs ...string) Hypertext {
	for _, s := range vs {
		if s != "" {
			return Text(s)
		}
	}
	return Nothing
}

func CoelsceString(vs ...string) string {
	for _, s := range vs {
		if s != "" {
			return s
		}
	}
	return ""
}

//goland:noinspection ALL
var (
	Lang           = attributeModifier("lang")
	Charset        = attributeModifier("charset")
	Content        = attributeModifier("content")
	InitialScale   = attributeModifier("initial-scale")
	Class          = additiveAttributeModifier("class")
	ClassWhen      = additiveAttributeModifierWhen("class")
	Id             = attributeModifier("id")
	Name           = attributeModifier("name")
	Value          = attributeModifier("value")
	Type           = attributeModifier("type")
	Required       = Attribute("required", "required")
	AutoFocus      = Attribute("autofocus", "autofocus")
	AutoFocusValue = attributeModifier("autofocus")
	AutoComplete   = attributeModifier("autocomplete")
	AutoCorrect    = attributeModifier("autocorrect")
	Defer          = Attribute("defer", "defer")
	Disabled       = Attribute("disabled", "disabled")
	Href           = attributeModifier("href")
	Ref            = attributeModifier("ref")
	Rel            = attributeModifier("rel")
	Method         = attributeModifier("method")
	Action         = attributeModifier("action")
	Placeholder    = attributeModifier("placeholder")
	TabIndex       = attributeModifier("tabindex")
	Rows           = attributeModifier("rows")
	Src            = attributeModifier("src")
	Alt            = attributeModifier("alt")
	InlineStyle    = attributeModifier("style")

	ShadowRootMode = attributeModifier("shadowrootmode")

	AttrWhen = func(expr bool, name, value string) AttributeModifier {
		if !expr {
			return AttributeModifier{
				attributeName: name,
				additive:      false,
				modify: func(attrs attributes) {
					return
				},
			}
		}
		return AttributeModifier{
			attributeName: name,
			modify: func(attrs attributes) {
				attrs[name] = value
			},
		}
	}

	SrcBase64 = func(mimeType string, data []byte) AttributeModifier {
		return AttributeModifier{
			attributeName: "src",
			modify: func(attrs attributes) {
				var buf strings.Builder
				enc := base64.NewEncoder(base64.StdEncoding, &buf)
				_, err := enc.Write(data)
				if err != nil {
					attrs["src"] = "invalid base64 data"
					return
				}
				// you cannot defer writing close because it won't write any final padding if needed
				err = enc.Close()
				if err != nil {
					attrs["src"] = "invalid base64 data"
					return
				}
				attrs["src"] = fmt.Sprintf("data:%s;base64,%s", mimeType, buf.String())
			},
		}
	}

	SrcPng = func(data []byte) AttributeModifier {
		return SrcBase64("image/png", data)
	}

	SrcJpeg = func(data []byte) AttributeModifier {
		return SrcBase64("image/jpeg", data)
	}

	SrcGif = func(data []byte) AttributeModifier {
		return SrcBase64("image/gif", data)
	}

	SrcWebp = func(data []byte) AttributeModifier {
		return SrcBase64("image/webp", data)
	}

	SrcAvif = func(data []byte) AttributeModifier {
		return SrcBase64("image/avif", data)
	}

	Data = func(key, value string) AttributeModifier {
		name := fmt.Sprintf("data-%s", key)
		return AttributeModifier{
			attributeName: name,
			additive:      false,
			modify: func(attrs attributes) {
				attrs[name] = value
			},
		}
	}

	CheckedWhen = func(expr bool) AttributeModifier {
		return AttributeModifier{
			attributeName: "checked",
			additive:      false,
			modify: func(attrs attributes) {
				if expr {
					attrs["checked"] = "true"
				}
			},
		}
	}

	HxGet          = attributeModifier("hx-get")
	HxPost         = attributeModifier("hx-post")
	HxDelete       = attributeModifier("hx-delete")
	HxTrigger      = attributeModifier("hx-trigger")
	HxTarget       = attributeModifier("hx-target")
	HxSwap         = attributeModifier("hx-swap")
	HxSwapOob      = Attribute("hx-swap-oob", "true")
	HxSwapOobValue = attributeModifier("hx-swap-oob")
	HxIndicator    = attributeModifier("hx-indicator")
	HxConfirm      = attributeModifier("hx-confirm")
	HxInclude      = attributeModifier("hx-include")
	HxBoost        = Attribute("hx-boost", "true")

	OnClick   = attributeModifier("onclick")
	OnChange  = attributeModifier("onchange")
	OnInput   = attributeModifier("oninput")
	OnKeyDown = attributeModifier("onkeydown")

	Attribute = func(name, value string) AttributeModifier {
		return AttributeModifier{
			attributeName: name,
			modify: func(attrs attributes) {
				attrs[name] = value
			},
		}
	}

	Attr = Attribute

	Html       = normalTag("html", "<!doctype html>")
	Meta       = normalTag("meta")
	Title      = normalTag("title")
	Link       = voidTag("link")
	Script     = normalTag("script")
	ScriptWhen = whenTag("script")
	Style      = normalTag("style")

	Header = normalTag("header")
	Footer = normalTag("footer")
	Nav    = normalTag("nav")

	Template = normalTag("template")

	A        = normalTag("a")
	Anchor   = normalTag("a")
	Div      = normalTag("div")
	DivWhen  = whenTag("div")
	Span     = normalTag("span")
	SpanWhen = whenTag("span")
	H1       = normalTag("h1")
	H2       = normalTag("h2")
	H3       = normalTag("h3")
	P        = normalTag("p")

	Pre    = normalTag("pre")
	Bold   = normalTag("b")
	Italic = normalTag("i")
	Code   = normalTag("code")
	Small  = normalTag("small")

	Br = normalTag("br")
	Hr = normalTag("hr")

	Form     = normalTag("form")
	Button   = normalTag("button")
	Fieldset = normalTag("fieldset")
	Label    = normalTag("label")
	Dfn      = normalTag("dfn")

	Img       = voidTag("img")
	ImgWhen   = whenTag("img")
	Input     = voidTag("input")
	InputWhen = whenTag("input")
	TextArea  = normalTag("textarea")
	Select    = normalTag("select")
	Option    = normalTag("option")

	Table = normalTag("table")
	TBody = normalTag("tbody")
	THead = normalTag("thead")
	TFoot = normalTag("tfoot")

	Tr = normalTag("tr")
	Td = normalTag("td")
	Th = normalTag("th")

	Ol = normalTag("ol")
	OL = normalTag("ol")
	Ul = normalTag("ul")
	UL = normalTag("ul")
	Li = normalTag("li")
	LI = normalTag("li")

	Stylesheet = func(href string) Hypertext {
		return Link(Rel("stylesheet"), Href(href))
	}

	Nbsp = Raw("&nbsp;")

	Text = func(s string) Hypertext {
		return Hypertext{markup: s}
	}

	Nothing = Hypertext{markup: "", omit: true}

	Fragment = func(args ...any) Hypertext {
		children := make([]any, 0)
		for _, arg := range args {
			if barr, ok := arg.([]byte); ok {
				children = append(children, html.EscapeString(string(barr)))
			} else if h, ok := arg.(Hypertext); ok {
				children = append(children, h)
			} else if arr, ok := arg.([]Hypertext); ok {
				for _, a := range arr {
					children = append(children, a)
				}
			} else if s, ok := arg.(string); ok {
				children = append(children, html.EscapeString(s))
			}
		}

		var buf bytes.Buffer

		for _, child := range children {
			buf.WriteString(render(child))
		}

		return Hypertext{markup: buf.String()}
	}
)

func Raw(markup string) Hypertext {
	return Hypertext{markup: markup}
}

func RawBytes(markup []byte) Hypertext {
	return Hypertext{markup: string(markup)}
}

func If(expr bool, t Hypertext, f Hypertext) Hypertext {
	if expr {
		return t
	}
	return f
}

func When(expr bool, content ...Hypertext) []Hypertext {
	if !expr {
		return nil
	}
	return content
}

func WhenOne(expr bool, content Hypertext) Hypertext {
	if !expr {
		return Nothing
	}
	return content
}

func ForEach[T any](list []T, fn func(T) Hypertext) Hypertext {
	str := make([]string, 0)
	for _, item := range list {
		mu := fn(item)
		str = append(str, mu.markup)
	}
	return Hypertext{markup: strings.Join(str, "")}
}

func ForEachWithIndex[T any](list []T, fn func(T, int) Hypertext) Hypertext {
	str := make([]string, 0)
	for i, item := range list {
		mu := fn(item, i)
		str = append(str, mu.markup)
	}
	return Hypertext{markup: strings.Join(str, "")}
}

func whenTag(name string) tagWhen {
	return func(expr bool, args ...any) Hypertext {
		if !expr {
			return Nothing
		}
		return normalTag(name)(args...)
	}
}

func normalTag(name string, beforeStrings ...string) tagFunc {
	return func(args ...any) Hypertext {
		attrs := make(attributes)

		modifiers := make([]AttributeModifier, 0)
		children := make([]any, 0)

		for _, arg := range args {
			if m, ok := arg.(AttributeModifier); ok {
				modifiers = append(modifiers, m)
			} else if arr, ok := arg.([]AttributeModifier); ok {
				for _, a := range arr {
					modifiers = append(modifiers, a)
				}
			} else if barr, ok := arg.([]byte); ok {
				children = append(children, html.EscapeString(string(barr)))
			} else if arr, ok := arg.([]any); ok {
				for _, a := range arr {
					if m, ok := a.(AttributeModifier); ok {
						modifiers = append(modifiers, m)
					}
				}
			} else if h, ok := arg.(Hypertext); ok {
				children = append(children, h)
			} else if arr, ok := arg.([]Hypertext); ok {
				for _, a := range arr {
					children = append(children, a)
				}
			} else if s, ok := arg.(string); ok {
				children = append(children, html.EscapeString(s))
			} else if i, ok := arg.(int); ok {
				children = append(children, i)
			}
		}

		for _, modifier := range modifiers {
			modifier.modify(attrs)
		}

		var buf bytes.Buffer

		for _, beforeString := range beforeStrings {
			buf.WriteString(beforeString)
		}

		buf.WriteString("<")
		buf.WriteString(name)

		for k, v := range attrs {
			buf.WriteString(" ")
			buf.WriteString(k)
			buf.WriteString(`="`)
			buf.WriteString(html.EscapeString(v))
			buf.WriteString(`"`)
		}

		buf.WriteString(">")

		for _, child := range children {
			buf.WriteString(render(child))
		}

		buf.WriteString("</")
		buf.WriteString(name)
		buf.WriteString(">")

		return Hypertext{markup: buf.String()}
	}
}

func voidTag(name string) tagFunc {
	return func(args ...any) Hypertext {
		attrs := make(attributes)

		modifiers := make([]AttributeModifier, 0)

		for _, arg := range args {
			if m, ok := arg.(AttributeModifier); ok {
				modifiers = append(modifiers, m)
			} else if arr, ok := arg.([]AttributeModifier); ok {
				for _, a := range arr {
					modifiers = append(modifiers, a)
				}
			} else if arr, ok := arg.([]any); ok {
				for _, a := range arr {
					if m, ok := a.(AttributeModifier); ok {
						modifiers = append(modifiers, m)
					}
				}
			}
		}

		for _, modifier := range modifiers {
			modifier.modify(attrs)
		}

		var buf bytes.Buffer
		buf.WriteString("<")
		buf.WriteString(name)

		for k, v := range attrs {
			buf.WriteString(" ")
			buf.WriteString(k)
			buf.WriteString(`="`)
			buf.WriteString(html.EscapeString(v))
			buf.WriteString(`"`)
		}

		buf.WriteString("/>")

		return Hypertext{markup: buf.String()}
	}
}

func (h Hypertext) String() string {
	if !h.omit {
		return h.markup
	}
	return ""
}

func (h Hypertext) Render(ctx context.Context, w io.Writer) error {
	_, err := w.Write([]byte(h.String()))
	return err
}

func render(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case Hypertext:
		if v.omit {
			return ""
		}
		return v.markup
	case tagFunc:
		return v().markup
	default:
		return fmt.Sprint(v)
	}
}
