// Package rumble builds HTML from plain Go function calls.
package rumble

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

// Hypertext is a piece of HTML: text, raw markup, an element, or a group of
// them. Elements are kept as a tree and only turned into markup when String
// or Render is called, so nesting doesn't copy children's markup.
//
// The zero value renders nothing, the same as Nothing.
type Hypertext struct {
	kind kind
	s    string   // content of a text or raw node
	el   *element // element or group of children
}

type kind uint8

const (
	kindNothing kind = iota
	kindText         // s, HTML-escaped when written
	kindRaw          // s, written as is
	kindElement      // el
)

type element struct {
	prefix   string // written before the opening tag, e.g. the doctype
	name     string // tag name; empty for a group of children with no wrapping tag
	void     bool   // void elements have no children and no closing tag
	attrs    attrList
	children []Hypertext
}

type SlotMap map[string]Hypertext

type tagFunc func(args ...any) Hypertext
type tagWhen func(expr bool, args ...any) Hypertext
type attributeModifierFunc func(value string) AttributeModifier
type attributeModifierWhenFunc func(expr bool, value string) AttributeModifier

type attr struct{ name, value string }

// attrList keeps attributes in the order they were first set, so the same
// input always renders the same markup.
type attrList []attr

func (l attrList) get(name string) string {
	for _, a := range l {
		if a.name == name {
			return a.value
		}
	}
	return ""
}

func (l *attrList) set(name, value string) {
	for i := range *l {
		if (*l)[i].name == name {
			(*l)[i].value = value
			return
		}
	}
	*l = append(*l, attr{name, value})
}

// add appends value to a space-separated attribute such as class.
func (l *attrList) add(name, value string) {
	if value == "" {
		return
	}
	if v := l.get(name); v != "" {
		value = v + " " + value
	}
	l.set(name, value)
}

// AttributeModifier sets or adds to an attribute when passed to a tag
// function. Modifiers are applied in the order they're passed, so for
// attributes that are set (rather than added to), the last one wins.
type AttributeModifier struct {
	attributeName string
	value         string
	additive      bool
}

// noModifier is what the *When helpers return when their condition is false.
// It has no attribute name, so it does nothing, and MergeModifiers never lets
// it replace a default.
var noModifier = AttributeModifier{}

func setAttr(name, value string) AttributeModifier {
	return AttributeModifier{attributeName: name, value: value}
}

func addAttr(name, value string) AttributeModifier {
	return AttributeModifier{attributeName: name, value: value, additive: true}
}

func (m AttributeModifier) applyTo(attrs *attrList) {
	switch {
	case m.attributeName == "":
	case m.additive:
		attrs.add(m.attributeName, m.value)
	default:
		attrs.set(m.attributeName, m.value)
	}
}

func attributeModifier(name string) attributeModifierFunc {
	return func(value string) AttributeModifier {
		return setAttr(name, value)
	}
}

func additiveAttributeModifier(name string) attributeModifierFunc {
	return func(value string) AttributeModifier {
		return addAttr(name, value)
	}
}

func additiveAttributeModifierWhen(name string) attributeModifierWhenFunc {
	return func(expr bool, value string) AttributeModifier {
		if !expr {
			return noModifier
		}
		return addAttr(name, value)
	}
}

// MergeModifiers combines a component's default modifiers with the caller's.
// An override replaces the default that sets the same attribute; additive
// modifiers such as Class are always kept, so their values are combined.
// Pass the result straight to a tag function.
func MergeModifiers(baseSlice []AttributeModifier, overrideSlice ...AttributeModifier) []any {
	merged := make([]any, 0, len(baseSlice)+len(overrideSlice))
	for _, base := range baseSlice {
		merged = append(merged, base)
	}

	for _, override := range overrideSlice {
		overridden := false

		if override.attributeName != "" && !override.additive {
			for i, base := range baseSlice {
				if !base.additive && base.attributeName == override.attributeName {
					merged[i] = override
					overridden = true
					break
				}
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

// CoalesceText returns the first non-empty string as escaped text, or Nothing
// if they're all empty.
func CoalesceText(vs ...string) Hypertext {
	for _, s := range vs {
		if s != "" {
			return Text(s)
		}
	}
	return Nothing
}

// CoalesceString returns the first non-empty string, or "" if they're all empty.
func CoalesceString(vs ...string) string {
	for _, s := range vs {
		if s != "" {
			return s
		}
	}
	return ""
}

// Deprecated: misspelled; use CoalesceText.
func CoelsceText(vs ...string) Hypertext { return CoalesceText(vs...) }

// Deprecated: misspelled; use CoalesceString.
func CoelsceString(vs ...string) string { return CoalesceString(vs...) }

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

	// AttrWhen sets the attribute only when expr is true.
	AttrWhen = func(expr bool, name, value string) AttributeModifier {
		if !expr {
			return noModifier
		}
		return setAttr(name, value)
	}

	SrcBase64 = func(mimeType string, data []byte) AttributeModifier {
		return setAttr("src", "data:"+mimeType+";base64,"+base64.StdEncoding.EncodeToString(data))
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

	// Data sets a data-* attribute. The key isn't escaped, so it must not
	// come from user input.
	Data = func(key, value string) AttributeModifier {
		return setAttr("data-"+key, value)
	}

	CheckedWhen = func(expr bool) AttributeModifier {
		if !expr {
			return noModifier
		}
		return setAttr("checked", "true")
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

	// Attribute sets any attribute. The name isn't escaped, so it must not
	// come from user input; the value is escaped.
	Attribute = func(name, value string) AttributeModifier {
		return setAttr(name, value)
	}

	Attr = Attribute

	Html       = normalTag("html", "<!doctype html>")
	Meta       = voidTag("meta")
	Title      = normalTag("title")
	Link       = voidTag("link")
	Script     = normalTag("script")
	ScriptWhen = whenTag(Script)
	Style      = normalTag("style")

	Header = normalTag("header")
	Footer = normalTag("footer")
	Nav    = normalTag("nav")

	Template = normalTag("template")

	A        = normalTag("a")
	Anchor   = normalTag("a")
	Div      = normalTag("div")
	DivWhen  = whenTag(Div)
	Span     = normalTag("span")
	SpanWhen = whenTag(Span)
	H1       = normalTag("h1")
	H2       = normalTag("h2")
	H3       = normalTag("h3")
	P        = normalTag("p")

	Pre    = normalTag("pre")
	Bold   = normalTag("b")
	Italic = normalTag("i")
	Code   = normalTag("code")
	Small  = normalTag("small")

	Br = voidTag("br")
	Hr = voidTag("hr")

	Form     = normalTag("form")
	Button   = normalTag("button")
	Fieldset = normalTag("fieldset")
	Label    = normalTag("label")
	Dfn      = normalTag("dfn")

	Img       = voidTag("img")
	ImgWhen   = whenTag(Img)
	Input     = voidTag("input")
	InputWhen = whenTag(Input)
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

	// Text is plain text. It's HTML-escaped when rendered; use Raw for markup.
	Text = func(s string) Hypertext {
		return Hypertext{kind: kindText, s: s}
	}

	// Nothing renders as an empty string.
	Nothing = Hypertext{}

	// Fragment groups its arguments without a wrapping element. It accepts
	// the same children as a tag function; attribute modifiers are ignored.
	Fragment = func(args ...any) Hypertext {
		el := &element{}
		el.collect(args)
		return Hypertext{kind: kindElement, el: el}
	}
)

// Raw is markup that's written as is, without escaping. Never pass it user input.
func Raw(markup string) Hypertext {
	return Hypertext{kind: kindRaw, s: markup}
}

// RawBytes is like Raw for a byte slice. The bytes are copied.
func RawBytes(markup []byte) Hypertext {
	return Raw(string(markup))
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
	children := make([]Hypertext, 0, len(list))
	for _, item := range list {
		children = append(children, fn(item))
	}
	return group(children)
}

func ForEachWithIndex[T any](list []T, fn func(T, int) Hypertext) Hypertext {
	children := make([]Hypertext, 0, len(list))
	for i, item := range list {
		children = append(children, fn(item, i))
	}
	return group(children)
}

func group(children []Hypertext) Hypertext {
	if len(children) == 0 {
		return Nothing
	}
	return Hypertext{kind: kindElement, el: &element{children: children}}
}

func whenTag(tag tagFunc) tagWhen {
	return func(expr bool, args ...any) Hypertext {
		if !expr {
			return Nothing
		}
		return tag(args...)
	}
}

// normalTag returns a tag function for an element with children and a
// closing tag. beforeStrings are written before the opening tag.
//
// Tag functions accept, in any order and mix:
//   - AttributeModifier, []AttributeModifier: applied to the element's attributes
//   - Hypertext, []Hypertext: added as children
//   - string, []byte: added as escaped text
//   - an uncalled tag function such as Br: called with no arguments
//   - []any (as returned by MergeModifiers): each item is handled as above
//   - nil: ignored
//   - anything else (numbers, bools, fmt.Stringer, ...): formatted with
//     fmt.Sprint and added as escaped text, so mistakes show up in the page
//     instead of disappearing
func normalTag(name string, beforeStrings ...string) tagFunc {
	prefix := strings.Join(beforeStrings, "")
	return func(args ...any) Hypertext {
		el := &element{prefix: prefix, name: name}
		if len(args) > 0 {
			el.children = make([]Hypertext, 0, len(args))
		}
		el.collect(args)
		return Hypertext{kind: kindElement, el: el}
	}
}

// voidTag returns a tag function for a void element such as img or br, which
// has no children or closing tag. It accepts the same arguments as a normal
// tag function, but children are ignored.
func voidTag(name string) tagFunc {
	return func(args ...any) Hypertext {
		el := &element{name: name, void: true}
		el.collect(args)
		return Hypertext{kind: kindElement, el: el}
	}
}

func (e *element) collect(args []any) {
	for _, arg := range args {
		switch v := arg.(type) {
		case nil:
		case AttributeModifier:
			v.applyTo(&e.attrs)
		case []AttributeModifier:
			for _, m := range v {
				m.applyTo(&e.attrs)
			}
		case []any:
			e.collect(v)
		case Hypertext:
			e.addChild(v)
		case []Hypertext:
			for _, h := range v {
				e.addChild(h)
			}
		case string:
			e.addChild(Text(v))
		case []byte:
			e.addChild(Text(string(v)))
		case tagFunc:
			e.addChild(v())
		case int:
			e.addChild(Text(strconv.Itoa(v)))
		default:
			e.addChild(Text(fmt.Sprint(v)))
		}
	}
}

func (e *element) addChild(h Hypertext) {
	if e.void || h.kind == kindNothing {
		return
	}
	e.children = append(e.children, h)
}

// String renders the markup.
func (h Hypertext) String() string {
	switch h.kind {
	case kindNothing:
		return ""
	case kindRaw:
		return h.s
	}
	buf := stringBuffers.Get().(*bytes.Buffer)
	buf.Reset()
	w := writer{w: buf}
	h.writeTo(&w)
	s := buf.String()
	if buf.Cap() <= maxPooledBuffer {
		stringBuffers.Put(buf)
	}
	return s
}

// stringBuffers lets String reuse its scratch buffer instead of growing a new
// one every call. Unusually large buffers aren't kept.
var stringBuffers = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

const maxPooledBuffer = 1 << 20

var bufferedWriters = sync.Pool{
	New: func() any { return bufio.NewWriterSize(nil, 4096) },
}

// Render writes the markup to w. It has the same signature as templ's
// Component interface, so Hypertext can be used wherever one is expected.
func (h Hypertext) Render(ctx context.Context, w io.Writer) error {
	switch v := w.(type) {
	case *bufio.Writer:
		return h.renderTo(v)
	case *bytes.Buffer:
		return h.renderTo(v)
	case *strings.Builder:
		return h.renderTo(v)
	}

	// Rendering makes many small writes, so buffer them for writers that
	// might not, such as files and network connections.
	bw := bufferedWriters.Get().(*bufio.Writer)
	bw.Reset(w)
	defer func() {
		bw.Reset(nil)
		bufferedWriters.Put(bw)
	}()
	if err := h.renderTo(bw); err != nil {
		return err
	}
	return bw.Flush()
}

func (h Hypertext) renderTo(sw stringWriter) error {
	w := writer{w: sw}
	h.writeTo(&w)
	return w.err
}

type stringWriter interface {
	io.Writer
	io.StringWriter
}

// writer remembers the first write error and skips everything after it.
type writer struct {
	w   stringWriter
	err error
}

func (w *writer) str(s string) {
	if w.err == nil {
		_, w.err = w.w.WriteString(s)
	}
}

// htmlEscaper makes the same replacements as html.EscapeString, but can
// write straight to a writer.
var htmlEscaper = strings.NewReplacer(
	`&`, "&amp;",
	`'`, "&#39;",
	`<`, "&lt;",
	`>`, "&gt;",
	`"`, "&#34;",
)

func (w *writer) escaped(s string) {
	if w.err != nil {
		return
	}
	if !strings.ContainsAny(s, `&'<>"`) {
		_, w.err = w.w.WriteString(s)
		return
	}
	_, w.err = htmlEscaper.WriteString(w.w, s)
}

func (h Hypertext) writeTo(w *writer) {
	switch h.kind {
	case kindText:
		w.escaped(h.s)
	case kindRaw:
		w.str(h.s)
	case kindElement:
		h.el.writeTo(w)
	}
}

func (e *element) writeTo(w *writer) {
	if e.prefix != "" {
		w.str(e.prefix)
	}

	if e.name != "" {
		w.str("<")
		w.str(e.name)
		for _, a := range e.attrs {
			w.str(" ")
			w.str(a.name)
			w.str(`="`)
			w.escaped(a.value)
			w.str(`"`)
		}
		if e.void {
			w.str("/>")
			return
		}
		w.str(">")
	}

	for _, child := range e.children {
		child.writeTo(w)
		if w.err != nil {
			return
		}
	}

	if e.name != "" {
		w.str("</")
		w.str(e.name)
		w.str(">")
	}
}
