package rumble

// HTML builds an html element, preceded by the <!doctype html> declaration.
func HTML(args ...any) Hypertext { return newElement(doctype, "html", false, args) }

// Head builds a head element.
func Head(args ...any) Hypertext { return normalElement("head", args) }

// Body builds a body element.
func Body(args ...any) Hypertext { return normalElement("body", args) }

// Title builds a title element.
func Title(args ...any) Hypertext { return normalElement("title", args) }

// Meta builds a meta element. It's a void element, so children are ignored.
func Meta(args ...any) Hypertext { return voidElement("meta", args) }

// Base builds a base element. It's a void element, so children are ignored.
func Base(args ...any) Hypertext { return voidElement("base", args) }

// Link builds a link element. It's a void element, so children are ignored.
func Link(args ...any) Hypertext { return voidElement("link", args) }

// Stylesheet builds a link element that loads the stylesheet at href.
func Stylesheet(href string) Hypertext { return Link(Rel("stylesheet"), Href(href)) }

// Style builds a style element. Its text isn't HTML-escaped; see the package
// documentation.
func Style(args ...any) Hypertext { return normalElement("style", args) }

// Script builds a script element. Its text isn't HTML-escaped; see the package
// documentation.
func Script(args ...any) Hypertext { return normalElement("script", args) }

// ScriptWhen builds a script element when expr is true, and Nothing otherwise.
func ScriptWhen(expr bool, args ...any) Hypertext { return when(expr, Script, args) }

// NoScript builds a noscript element.
func NoScript(args ...any) Hypertext { return normalElement("noscript", args) }

// Template builds a template element.
func Template(args ...any) Hypertext { return normalElement("template", args) }

// Header builds a header element.
func Header(args ...any) Hypertext { return normalElement("header", args) }

// Footer builds a footer element.
func Footer(args ...any) Hypertext { return normalElement("footer", args) }

// Nav builds a nav element.
func Nav(args ...any) Hypertext { return normalElement("nav", args) }

// Main builds a main element.
func Main(args ...any) Hypertext { return normalElement("main", args) }

// Section builds a section element.
func Section(args ...any) Hypertext { return normalElement("section", args) }

// Article builds an article element.
func Article(args ...any) Hypertext { return normalElement("article", args) }

// Aside builds an aside element.
func Aside(args ...any) Hypertext { return normalElement("aside", args) }

// Address builds an address element.
func Address(args ...any) Hypertext { return normalElement("address", args) }

// HGroup builds an hgroup element.
func HGroup(args ...any) Hypertext { return normalElement("hgroup", args) }

// Search builds a search element.
func Search(args ...any) Hypertext { return normalElement("search", args) }

// H1 builds an h1 element.
func H1(args ...any) Hypertext { return normalElement("h1", args) }

// H2 builds an h2 element.
func H2(args ...any) Hypertext { return normalElement("h2", args) }

// H3 builds an h3 element.
func H3(args ...any) Hypertext { return normalElement("h3", args) }

// H4 builds an h4 element.
func H4(args ...any) Hypertext { return normalElement("h4", args) }

// H5 builds an h5 element.
func H5(args ...any) Hypertext { return normalElement("h5", args) }

// H6 builds an h6 element.
func H6(args ...any) Hypertext { return normalElement("h6", args) }

// Div builds a div element.
func Div(args ...any) Hypertext { return normalElement("div", args) }

// DivWhen builds a div element when expr is true, and Nothing otherwise.
func DivWhen(expr bool, args ...any) Hypertext { return when(expr, Div, args) }

// P builds a p element.
func P(args ...any) Hypertext { return normalElement("p", args) }

// Pre builds a pre element.
func Pre(args ...any) Hypertext { return normalElement("pre", args) }

// BlockQuote builds a blockquote element.
func BlockQuote(args ...any) Hypertext { return normalElement("blockquote", args) }

// HR builds an hr element. It's a void element, so children are ignored.
func HR(args ...any) Hypertext { return voidElement("hr", args) }

// Figure builds a figure element.
func Figure(args ...any) Hypertext { return normalElement("figure", args) }

// FigCaption builds a figcaption element.
func FigCaption(args ...any) Hypertext { return normalElement("figcaption", args) }

// OL builds an ol element.
func OL(args ...any) Hypertext { return normalElement("ol", args) }

// UL builds a ul element.
func UL(args ...any) Hypertext { return normalElement("ul", args) }

// LI builds an li element.
func LI(args ...any) Hypertext { return normalElement("li", args) }

// Menu builds a menu element.
func Menu(args ...any) Hypertext { return normalElement("menu", args) }

// DL builds a dl element.
func DL(args ...any) Hypertext { return normalElement("dl", args) }

// DT builds a dt element.
func DT(args ...any) Hypertext { return normalElement("dt", args) }

// DD builds a dd element.
func DD(args ...any) Hypertext { return normalElement("dd", args) }

// A builds an a element.
func A(args ...any) Hypertext { return normalElement("a", args) }

// Span builds a span element.
func Span(args ...any) Hypertext { return normalElement("span", args) }

// SpanWhen builds a span element when expr is true, and Nothing otherwise.
func SpanWhen(expr bool, args ...any) Hypertext { return when(expr, Span, args) }

// Strong builds a strong element.
func Strong(args ...any) Hypertext { return normalElement("strong", args) }

// Em builds an em element.
func Em(args ...any) Hypertext { return normalElement("em", args) }

// B builds a b element.
func B(args ...any) Hypertext { return normalElement("b", args) }

// I builds an i element.
func I(args ...any) Hypertext { return normalElement("i", args) }

// U builds a u element.
func U(args ...any) Hypertext { return normalElement("u", args) }

// S builds an s element.
func S(args ...any) Hypertext { return normalElement("s", args) }

// Small builds a small element.
func Small(args ...any) Hypertext { return normalElement("small", args) }

// Mark builds a mark element.
func Mark(args ...any) Hypertext { return normalElement("mark", args) }

// Code builds a code element.
func Code(args ...any) Hypertext { return normalElement("code", args) }

// Kbd builds a kbd element.
func Kbd(args ...any) Hypertext { return normalElement("kbd", args) }

// Samp builds a samp element.
func Samp(args ...any) Hypertext { return normalElement("samp", args) }

// Var builds a var element.
func Var(args ...any) Hypertext { return normalElement("var", args) }

// Sub builds a sub element.
func Sub(args ...any) Hypertext { return normalElement("sub", args) }

// Sup builds a sup element.
func Sup(args ...any) Hypertext { return normalElement("sup", args) }

// Abbr builds an abbr element.
func Abbr(args ...any) Hypertext { return normalElement("abbr", args) }

// Cite builds a cite element.
func Cite(args ...any) Hypertext { return normalElement("cite", args) }

// Q builds a q element.
func Q(args ...any) Hypertext { return normalElement("q", args) }

// Dfn builds a dfn element.
func Dfn(args ...any) Hypertext { return normalElement("dfn", args) }

// Time builds a time element.
func Time(args ...any) Hypertext { return normalElement("time", args) }

// Del builds a del element.
func Del(args ...any) Hypertext { return normalElement("del", args) }

// Ins builds an ins element.
func Ins(args ...any) Hypertext { return normalElement("ins", args) }

// BDI builds a bdi element.
func BDI(args ...any) Hypertext { return normalElement("bdi", args) }

// BDO builds a bdo element.
func BDO(args ...any) Hypertext { return normalElement("bdo", args) }

// Ruby builds a ruby element.
func Ruby(args ...any) Hypertext { return normalElement("ruby", args) }

// RT builds an rt element.
func RT(args ...any) Hypertext { return normalElement("rt", args) }

// RP builds an rp element.
func RP(args ...any) Hypertext { return normalElement("rp", args) }

// BR builds a br element. It's a void element, so children are ignored.
func BR(args ...any) Hypertext { return voidElement("br", args) }

// WBR builds a wbr element. It's a void element, so children are ignored.
func WBR(args ...any) Hypertext { return voidElement("wbr", args) }

// Form builds a form element.
func Form(args ...any) Hypertext { return normalElement("form", args) }

// Fieldset builds a fieldset element.
func Fieldset(args ...any) Hypertext { return normalElement("fieldset", args) }

// Legend builds a legend element.
func Legend(args ...any) Hypertext { return normalElement("legend", args) }

// Label builds a label element.
func Label(args ...any) Hypertext { return normalElement("label", args) }

// Button builds a button element.
func Button(args ...any) Hypertext { return normalElement("button", args) }

// Input builds an input element. It's a void element, so children are ignored.
func Input(args ...any) Hypertext { return voidElement("input", args) }

// InputWhen builds an input element when expr is true, and Nothing otherwise.
func InputWhen(expr bool, args ...any) Hypertext { return when(expr, Input, args) }

// TextArea builds a textarea element.
func TextArea(args ...any) Hypertext { return normalElement("textarea", args) }

// Select builds a select element.
func Select(args ...any) Hypertext { return normalElement("select", args) }

// Option builds an option element.
func Option(args ...any) Hypertext { return normalElement("option", args) }

// OptGroup builds an optgroup element.
func OptGroup(args ...any) Hypertext { return normalElement("optgroup", args) }

// DataList builds a datalist element.
func DataList(args ...any) Hypertext { return normalElement("datalist", args) }

// Output builds an output element.
func Output(args ...any) Hypertext { return normalElement("output", args) }

// Progress builds a progress element.
func Progress(args ...any) Hypertext { return normalElement("progress", args) }

// Meter builds a meter element.
func Meter(args ...any) Hypertext { return normalElement("meter", args) }

// Img builds an img element. It's a void element, so children are ignored.
func Img(args ...any) Hypertext { return voidElement("img", args) }

// ImgWhen builds an img element when expr is true, and Nothing otherwise.
func ImgWhen(expr bool, args ...any) Hypertext { return when(expr, Img, args) }

// Picture builds a picture element.
func Picture(args ...any) Hypertext { return normalElement("picture", args) }

// Source builds a source element. It's a void element, so children are ignored.
func Source(args ...any) Hypertext { return voidElement("source", args) }

// Video builds a video element.
func Video(args ...any) Hypertext { return normalElement("video", args) }

// Audio builds an audio element.
func Audio(args ...any) Hypertext { return normalElement("audio", args) }

// Track builds a track element. It's a void element, so children are ignored.
func Track(args ...any) Hypertext { return voidElement("track", args) }

// IFrame builds an iframe element.
func IFrame(args ...any) Hypertext { return normalElement("iframe", args) }

// Embed builds an embed element. It's a void element, so children are ignored.
func Embed(args ...any) Hypertext { return voidElement("embed", args) }

// Canvas builds a canvas element.
func Canvas(args ...any) Hypertext { return normalElement("canvas", args) }

// Table builds a table element.
func Table(args ...any) Hypertext { return normalElement("table", args) }

// Caption builds a caption element.
func Caption(args ...any) Hypertext { return normalElement("caption", args) }

// ColGroup builds a colgroup element.
func ColGroup(args ...any) Hypertext { return normalElement("colgroup", args) }

// Col builds a col element. It's a void element, so children are ignored.
func Col(args ...any) Hypertext { return voidElement("col", args) }

// THead builds a thead element.
func THead(args ...any) Hypertext { return normalElement("thead", args) }

// TBody builds a tbody element.
func TBody(args ...any) Hypertext { return normalElement("tbody", args) }

// TFoot builds a tfoot element.
func TFoot(args ...any) Hypertext { return normalElement("tfoot", args) }

// TR builds a tr element.
func TR(args ...any) Hypertext { return normalElement("tr", args) }

// TH builds a th element.
func TH(args ...any) Hypertext { return normalElement("th", args) }

// TD builds a td element.
func TD(args ...any) Hypertext { return normalElement("td", args) }

// Details builds a details element.
func Details(args ...any) Hypertext { return normalElement("details", args) }

// Summary builds a summary element.
func Summary(args ...any) Hypertext { return normalElement("summary", args) }

// Dialog builds a dialog element.
func Dialog(args ...any) Hypertext { return normalElement("dialog", args) }
