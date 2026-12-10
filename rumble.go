// Package rumble builds HTML from plain Go function calls.
//
//	card := Div(Class("card"), H2("Hello"), P("Strings are escaped: <b>"))
//	card.String() // <div class="card"><h2>Hello</h2><p>Strings are escaped: &lt;b&gt;</p></div>
//
// Tag functions such as Div, and El for any other tag, accept any mix of:
//   - AttributeModifier, []AttributeModifier: applied to the element's attributes
//   - Hypertext, []Hypertext: added as children
//   - string, []byte: added as escaped text
//   - an uncalled function such as BR, Nothing or Disabled: called with no
//     arguments, and its result handled as above
//   - []any: each item is handled as above
//   - nil: ignored
//   - anything else (numbers, bools, fmt.Stringer, ...): formatted with
//     fmt.Sprint and added as escaped text, so mistakes show up in the page
//     instead of disappearing. A pointer such as *int is written as its
//     address, so dereference it, or use With when it may be nil
//
// Void elements such as Img, Input and BR ignore children.
//
// Strings, Text and attribute values are HTML-escaped. Raw, tag names,
// attribute names, Data and Aria keys, and HxOn events are not, so they must
// never come from user input. Href, Src and Action replace a URL whose scheme
// isn't http, https, mailto or tel, such as javascript:, with
// about:invalid#rumble. Other attributes, including Attr, don't check URLs.
//
// Text inside Script and Style isn't HTML-escaped, because browsers don't
// decode entities there. Instead "</" is written as "<\/", which means the
// same in JavaScript strings and CSS, so the text can't end the element
// early. It's still code, so it must never come from user input either.
package rumble

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"iter"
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

const doctype = "<!doctype html>"

type element struct {
	prefix   string // written before the opening tag, e.g. the doctype
	name     string // tag name; empty for a group of children with no wrapping tag
	void     bool   // void elements have no children and no closing tag
	rawText  bool
	attrs    attrList
	children []Hypertext
}

// SlotMap holds named pieces of content passed to a component. Read them
// with Slot and HasSlot.
type SlotMap map[string]Hypertext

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
//
// The zero value does nothing.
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

func joinNonEmpty(values []string) string {
	if len(values) == 1 {
		return values[0]
	}

	var b strings.Builder
	for _, v := range values {
		if v == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(v)
	}
	return b.String()
}

// invalidURL replaces URLs that checkURL rejects. Browsers treat it as an
// error, so it does nothing when followed or loaded.
const invalidURL = "about:invalid#rumble"

var safeURLSchemes = map[string]bool{"http": true, "https": true, "mailto": true, "tel": true}

// checkURL returns value if it's relative or its scheme is safe, and
// invalidURL otherwise.
func checkURL(value string) string {
	scheme, ok := urlScheme(value)
	if !ok || safeURLSchemes[scheme] {
		return value
	}
	return invalidURL
}

// urlScheme returns the lowercased scheme of value as a browser would read
// it: leading spaces and control characters are skipped, and tabs and
// newlines are ignored, so "\tJava\nScript:" has the scheme javascript.
func urlScheme(value string) (string, bool) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, value)
	cleaned = strings.TrimLeftFunc(cleaned, func(r rune) bool { return r <= ' ' })

	end := strings.IndexAny(cleaned, ":/?#")
	if end <= 0 || cleaned[end] != ':' {
		return "", false
	}
	return strings.ToLower(cleaned[:end]), true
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

// MergeModifiers combines a component's default modifiers with the caller's.
// An override replaces the default that sets the same attribute; additive
// modifiers such as Class are always kept, so their values are combined.
//
// The result can be passed straight to a tag function, or on to another
// component that takes modifiers.
func MergeModifiers(defaults []AttributeModifier, overrides ...AttributeModifier) []AttributeModifier {
	merged := make([]AttributeModifier, 0, len(defaults)+len(overrides))
	merged = append(merged, defaults...)

	for _, override := range overrides {
		overridden := false

		if override.attributeName != "" && !override.additive {
			for i, base := range defaults {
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

// Slot returns the content named name in m, or fallback if m has none.
func Slot(m SlotMap, name string, fallback Hypertext) Hypertext {
	if name == "" {
		return fallback
	}
	v, ok := m[name]
	if !ok {
		return fallback
	}
	return v
}

// HasSlot reports whether m has content named name.
func HasSlot(m SlotMap, name string) bool {
	if name == "" {
		return false
	}
	_, ok := m[name]
	return ok
}

// DocumentProps configures Document.
type DocumentProps struct {
	// Title is the page title. It's always written.
	Title string
	// Description is written as a description meta tag if it isn't empty.
	Description string
	// Lang is the html element's lang attribute, e.g. "en", if it isn't empty.
	Lang string
	// Head holds extra head elements, such as stylesheets and scripts. They
	// come after the charset, viewport, title and description.
	Head []any
	// Body holds the body's contents. Attribute modifiers in it apply to the
	// body element, e.g. HxBoost("true") or Class("dark").
	Body []any
}

// Document builds a complete HTML page: the doctype, a head with the charset,
// a mobile-friendly viewport, the title and description, then the body.
func Document(p DocumentProps) Hypertext {
	return HTML(AttrWhen(p.Lang != "", "lang", p.Lang),
		Head(
			Meta(Charset("utf-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Title(p.Title),
			When(p.Description != "", Meta(Name("description"), Content(p.Description))),
			p.Head,
		),
		Body(p.Body),
	)
}

// Text is plain text. It's HTML-escaped when rendered; use Raw for markup.
func Text(s string) Hypertext {
	return Hypertext{kind: kindText, s: s}
}

// Raw is markup that's written as is, without escaping. Never pass it user input.
func Raw(markup string) Hypertext {
	return Hypertext{kind: kindRaw, s: markup}
}

// RawBytes is like Raw for a byte slice. The bytes are copied.
func RawBytes(markup []byte) Hypertext {
	return Raw(string(markup))
}

// Nothing renders as an empty string. It returns the zero Hypertext.
func Nothing() Hypertext {
	return Hypertext{}
}

// NBSP is a non-breaking space, &nbsp;.
func NBSP() Hypertext {
	return Raw("&nbsp;")
}

// Fragment groups its arguments without a wrapping element. It accepts
// the same children as a tag function; attribute modifiers are ignored.
func Fragment(args ...any) Hypertext {
	el := &element{}
	el.collect(args)
	return Hypertext{kind: kindElement, el: el}
}

// If returns t when expr is true and f otherwise. Both are built before If
// is called, so use WithElse or a plain if statement when building the unused
// one would be expensive or unsafe, such as reading through a nil pointer.
func If(expr bool, t Hypertext, f Hypertext) Hypertext {
	if expr {
		return t
	}
	return f
}

// When returns content when expr is true, and Nothing otherwise. Like If,
// the content is built before When is called, so use With or a plain if
// statement when building it would read through a nil pointer.
func When(expr bool, content ...Hypertext) Hypertext {
	if !expr {
		return Nothing()
	}
	return group(content)
}

// With returns fn(value) when value isn't its type's zero value, such as nil,
// "" or 0, and Nothing otherwise. fn is only called when there's a value, so
// it can safely read through a pointer. Zero counts as missing, so pass a
// pointer when 0 is a real value.
func With[T comparable](value T, fn func(T) Hypertext) Hypertext {
	return WithElse(value, fn, Nothing())
}

// WithElse is like With, but returns otherwise when value is its type's zero
// value. Like If, otherwise is built before WithElse is called.
func WithElse[T comparable](value T, fn func(T) Hypertext, otherwise Hypertext) Hypertext {
	var zero T
	if value == zero {
		return otherwise
	}
	return fn(value)
}

// ForEach calls fn for each item in list and groups the results.
func ForEach[T any](list []T, fn func(T) Hypertext) Hypertext {
	children := make([]Hypertext, 0, len(list))
	for _, item := range list {
		children = append(children, fn(item))
	}
	return group(children)
}

// ForEachWithIndex is like ForEach, but also passes fn each item's index,
// in the same order as a range loop.
func ForEachWithIndex[T any](list []T, fn func(int, T) Hypertext) Hypertext {
	children := make([]Hypertext, 0, len(list))
	for i, item := range list {
		children = append(children, fn(i, item))
	}
	return group(children)
}

// ForEachSeq is like ForEach for an iterator, such as maps.Values or rows
// streamed from a database.
func ForEachSeq[T any](seq iter.Seq[T], fn func(T) Hypertext) Hypertext {
	var children []Hypertext
	for item := range seq {
		children = append(children, fn(item))
	}
	return group(children)
}

// ForEachSeq2 is like ForEachSeq for an iterator of pairs, such as
// slices.All or maps.All. Maps are iterated in a different order each time,
// so sort them first, for example with slices.Sorted(maps.Keys(m)), when the
// markup should be the same on every render.
func ForEachSeq2[K, V any](seq iter.Seq2[K, V], fn func(K, V) Hypertext) Hypertext {
	var children []Hypertext
	for k, v := range seq {
		children = append(children, fn(k, v))
	}
	return group(children)
}

func group(children []Hypertext) Hypertext {
	if len(children) == 0 {
		return Nothing()
	}
	return Hypertext{kind: kindElement, el: &element{children: children}}
}

// El builds an element with any tag name, for tags rumble doesn't define,
// such as custom elements. It takes the same arguments as the other tag
// functions. The name isn't escaped, so it must never come from user input.
func El(name string, args ...any) Hypertext {
	return normalElement(name, args)
}

// VoidEl is like El for a void element, which has no children and no closing
// tag. Children are ignored.
func VoidEl(name string, args ...any) Hypertext {
	return voidElement(name, args)
}

func normalElement(name string, args []any) Hypertext {
	return newElement("", name, false, args)
}

func voidElement(name string, args []any) Hypertext {
	return newElement("", name, true, args)
}

func newElement(prefix, name string, void bool, args []any) Hypertext {
	el := &element{prefix: prefix, name: name, void: void, rawText: isRawTextElement(name)}
	if !void && len(args) > 0 {
		el.children = make([]Hypertext, 0, len(args))
	}
	el.collect(args)
	return Hypertext{kind: kindElement, el: el}
}

func isRawTextElement(name string) bool {
	return strings.EqualFold(name, "script") || strings.EqualFold(name, "style")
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
		case func(...any) Hypertext:
			e.addChild(v())
		case func() Hypertext:
			e.addChild(v())
		case func() AttributeModifier:
			v().applyTo(&e.attrs)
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
	h.writeTo(&w, false)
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
	h.writeTo(&w, false)
	return w.err
}

type stringWriter interface {
	io.Writer
	io.StringWriter
}

// writer remembers the first write error and skips everything after it.
type writer struct {
	w       stringWriter
	err     error
	afterLT bool
}

func (w *writer) str(s string) {
	if w.err != nil {
		return
	}
	_, w.err = w.w.WriteString(s)
	w.afterLT = strings.HasSuffix(s, "<")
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
	w.afterLT = false
	if !strings.ContainsAny(s, `&'<>"`) {
		_, w.err = w.w.WriteString(s)
		return
	}
	_, w.err = htmlEscaper.WriteString(w.w, s)
}

var rawTextEscaper = strings.NewReplacer(`</`, `<\/`)

func (w *writer) rawText(s string) {
	if w.err != nil || s == "" {
		return
	}
	if w.afterLT && s[0] == '/' {
		w.str(`\`)
	}
	if w.err != nil {
		return
	}
	if !strings.Contains(s, "</") {
		w.str(s)
		return
	}
	_, w.err = rawTextEscaper.WriteString(w.w, s)
	w.afterLT = strings.HasSuffix(s, "<")
}

func (h Hypertext) writeTo(w *writer, inRawText bool) {
	switch h.kind {
	case kindText:
		if inRawText {
			w.rawText(h.s)
			return
		}
		w.escaped(h.s)
	case kindRaw:
		w.str(h.s)
	case kindElement:
		h.el.writeTo(w, inRawText)
	}
}

func (e *element) writeTo(w *writer, inRawText bool) {
	if e.prefix != "" {
		w.str(e.prefix)
	}

	if e.name != "" {
		inRawText = e.rawText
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
		child.writeTo(w, inRawText)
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
