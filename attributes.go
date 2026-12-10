package rumble

import "encoding/base64"

// Attr sets any attribute. The name isn't escaped, so it must not come from
// user input; the value is escaped. URLs aren't checked, so Attr can write a
// trusted URL that Href, Src or Action would replace.
func Attr(name, value string) AttributeModifier { return setAttr(name, value) }

// AttrWhen sets the attribute only when expr is true.
func AttrWhen(expr bool, name, value string) AttributeModifier {
	if !expr {
		return noModifier
	}
	return setAttr(name, value)
}

// Data sets a data-* attribute. The key isn't escaped, so it must not come
// from user input.
func Data(key, value string) AttributeModifier { return setAttr("data-"+key, value) }

// Aria sets an aria-* attribute, e.g. Aria("label", "Close"). The key isn't
// escaped, so it must not come from user input.
func Aria(key, value string) AttributeModifier { return setAttr("aria-"+key, value) }

// Class adds to the class attribute, so classes from several calls are
// combined. Several values are joined with spaces, which lets a long list be
// split across lines, e.g. Class("flex gap-2", "text-sm text-muted").
func Class(values ...string) AttributeModifier { return addAttr("class", joinNonEmpty(values)) }

// ReplaceClass sets the class attribute, replacing every class set before it.
// A component's caller can use it to replace the component's default classes,
// e.g. when a utility class such as px-4 would conflict with the caller's.
func ReplaceClass(values ...string) AttributeModifier {
	return setAttr("class", joinNonEmpty(values))
}

// ClassWhen adds to the class attribute only when expr is true.
func ClassWhen(expr bool, values ...string) AttributeModifier {
	if !expr {
		return noModifier
	}
	return addAttr("class", joinNonEmpty(values))
}

// ID sets the id attribute.
func ID(value string) AttributeModifier { return setAttr("id", value) }

// Lang sets the lang attribute.
func Lang(value string) AttributeModifier { return setAttr("lang", value) }

// Charset sets the charset attribute.
func Charset(value string) AttributeModifier { return setAttr("charset", value) }

// Content sets the content attribute.
func Content(value string) AttributeModifier { return setAttr("content", value) }

// Name sets the name attribute.
func Name(value string) AttributeModifier { return setAttr("name", value) }

// Value sets the value attribute.
func Value(value string) AttributeModifier { return setAttr("value", value) }

// Type sets the type attribute.
func Type(value string) AttributeModifier { return setAttr("type", value) }

// AutoComplete sets the autocomplete attribute.
func AutoComplete(value string) AttributeModifier { return setAttr("autocomplete", value) }

// AutoCorrect sets the autocorrect attribute.
func AutoCorrect(value string) AttributeModifier { return setAttr("autocorrect", value) }

// Href sets the href attribute. A URL whose scheme isn't http, https, mailto
// or tel, such as a javascript: URL, is replaced with about:invalid#rumble.
// Relative URLs are kept. Use Attr to write a trusted URL as is.
func Href(value string) AttributeModifier { return setAttr("href", checkURL(value)) }

// Rel sets the rel attribute.
func Rel(value string) AttributeModifier { return setAttr("rel", value) }

// Method sets the method attribute.
func Method(value string) AttributeModifier { return setAttr("method", value) }

// Action sets the action attribute. A URL whose scheme isn't http, https, mailto
// or tel, such as a javascript: URL, is replaced with about:invalid#rumble.
// Relative URLs are kept. Use Attr to write a trusted URL as is.
func Action(value string) AttributeModifier { return setAttr("action", checkURL(value)) }

// Placeholder sets the placeholder attribute.
func Placeholder(value string) AttributeModifier { return setAttr("placeholder", value) }

// TabIndex sets the tabindex attribute.
func TabIndex(value string) AttributeModifier { return setAttr("tabindex", value) }

// Rows sets the rows attribute.
func Rows(value string) AttributeModifier { return setAttr("rows", value) }

// Cols sets the cols attribute.
func Cols(value string) AttributeModifier { return setAttr("cols", value) }

// ColSpan sets the colspan attribute.
func ColSpan(value string) AttributeModifier { return setAttr("colspan", value) }

// RowSpan sets the rowspan attribute.
func RowSpan(value string) AttributeModifier { return setAttr("rowspan", value) }

// Min sets the min attribute.
func Min(value string) AttributeModifier { return setAttr("min", value) }

// Max sets the max attribute.
func Max(value string) AttributeModifier { return setAttr("max", value) }

// Step sets the step attribute.
func Step(value string) AttributeModifier { return setAttr("step", value) }

// Pattern sets the pattern attribute.
func Pattern(value string) AttributeModifier { return setAttr("pattern", value) }

// MinLength sets the minlength attribute.
func MinLength(value string) AttributeModifier { return setAttr("minlength", value) }

// MaxLength sets the maxlength attribute.
func MaxLength(value string) AttributeModifier { return setAttr("maxlength", value) }

// Accept sets the accept attribute.
func Accept(value string) AttributeModifier { return setAttr("accept", value) }

// EncType sets the enctype attribute.
func EncType(value string) AttributeModifier { return setAttr("enctype", value) }

// Src sets the src attribute. A URL whose scheme isn't http, https, mailto
// or tel, such as a javascript: URL, is replaced with about:invalid#rumble.
// Relative URLs are kept. Use Attr to write a trusted URL as is.
// SrcBase64 and SrcPNG write data URLs.
func Src(value string) AttributeModifier { return setAttr("src", checkURL(value)) }

// Alt sets the alt attribute.
func Alt(value string) AttributeModifier { return setAttr("alt", value) }

// For sets the for attribute.
func For(value string) AttributeModifier { return setAttr("for", value) }

// Target sets the target attribute.
func Target(value string) AttributeModifier { return setAttr("target", value) }

// Width sets the width attribute.
func Width(value string) AttributeModifier { return setAttr("width", value) }

// Height sets the height attribute.
func Height(value string) AttributeModifier { return setAttr("height", value) }

// Role sets the role attribute.
func Role(value string) AttributeModifier { return setAttr("role", value) }

// Loading sets the loading attribute, "lazy" or "eager".
func Loading(value string) AttributeModifier { return setAttr("loading", value) }

// Download sets the download attribute to the file name to save a link as.
// An empty name keeps the name from the URL.
func Download(value string) AttributeModifier { return setAttr("download", value) }

// TitleAttr sets the title attribute, which browsers show as a tooltip. Use
// Title for a title element.
func TitleAttr(value string) AttributeModifier { return setAttr("title", value) }

// StyleAttr sets the style attribute. Use Style for a style element.
func StyleAttr(value string) AttributeModifier { return setAttr("style", value) }

// ShadowRootMode sets the shadowrootmode attribute.
func ShadowRootMode(value string) AttributeModifier { return setAttr("shadowrootmode", value) }

// SrcBase64 sets the src attribute to a data URL holding data.
func SrcBase64(mimeType string, data []byte) AttributeModifier {
	return setAttr("src", "data:"+mimeType+";base64,"+base64.StdEncoding.EncodeToString(data))
}

// SrcPNG sets the src attribute to a data URL holding a PNG image.
func SrcPNG(data []byte) AttributeModifier { return SrcBase64("image/png", data) }

// SrcJPEG sets the src attribute to a data URL holding a JPEG image.
func SrcJPEG(data []byte) AttributeModifier { return SrcBase64("image/jpeg", data) }

// SrcGIF sets the src attribute to a data URL holding a GIF image.
func SrcGIF(data []byte) AttributeModifier { return SrcBase64("image/gif", data) }

// SrcWebP sets the src attribute to a data URL holding a WebP image.
func SrcWebP(data []byte) AttributeModifier { return SrcBase64("image/webp", data) }

// SrcAVIF sets the src attribute to a data URL holding an AVIF image.
func SrcAVIF(data []byte) AttributeModifier { return SrcBase64("image/avif", data) }

func boolAttr(name string) AttributeModifier { return setAttr(name, name) }

func boolAttrWhen(expr bool, name string) AttributeModifier {
	if !expr {
		return noModifier
	}
	return boolAttr(name)
}

// Async sets the async boolean attribute.
func Async() AttributeModifier { return boolAttr("async") }

// AutoFocus sets the autofocus boolean attribute.
func AutoFocus() AttributeModifier { return boolAttr("autofocus") }

// Checked sets the checked boolean attribute.
func Checked() AttributeModifier { return boolAttr("checked") }

// CheckedWhen sets the checked boolean attribute only when expr is true.
func CheckedWhen(expr bool) AttributeModifier { return boolAttrWhen(expr, "checked") }

// Defer sets the defer boolean attribute.
func Defer() AttributeModifier { return boolAttr("defer") }

// Disabled sets the disabled boolean attribute.
func Disabled() AttributeModifier { return boolAttr("disabled") }

// DisabledWhen sets the disabled boolean attribute only when expr is true.
func DisabledWhen(expr bool) AttributeModifier { return boolAttrWhen(expr, "disabled") }

// Hidden sets the hidden boolean attribute.
func Hidden() AttributeModifier { return boolAttr("hidden") }

// HiddenWhen sets the hidden boolean attribute only when expr is true.
func HiddenWhen(expr bool) AttributeModifier { return boolAttrWhen(expr, "hidden") }

// Multiple sets the multiple boolean attribute.
func Multiple() AttributeModifier { return boolAttr("multiple") }

// NoValidate sets the novalidate boolean attribute.
func NoValidate() AttributeModifier { return boolAttr("novalidate") }

// Open sets the open boolean attribute.
func Open() AttributeModifier { return boolAttr("open") }

// ReadOnly sets the readonly boolean attribute.
func ReadOnly() AttributeModifier { return boolAttr("readonly") }

// ReadOnlyWhen sets the readonly boolean attribute only when expr is true.
func ReadOnlyWhen(expr bool) AttributeModifier { return boolAttrWhen(expr, "readonly") }

// Required sets the required boolean attribute.
func Required() AttributeModifier { return boolAttr("required") }

// RequiredWhen sets the required boolean attribute only when expr is true.
func RequiredWhen(expr bool) AttributeModifier { return boolAttrWhen(expr, "required") }

// Selected sets the selected boolean attribute.
func Selected() AttributeModifier { return boolAttr("selected") }

// SelectedWhen sets the selected boolean attribute only when expr is true.
func SelectedWhen(expr bool) AttributeModifier { return boolAttrWhen(expr, "selected") }

// OnClick sets the onclick attribute.
func OnClick(value string) AttributeModifier { return setAttr("onclick", value) }

// OnChange sets the onchange attribute.
func OnChange(value string) AttributeModifier { return setAttr("onchange", value) }

// OnInput sets the oninput attribute.
func OnInput(value string) AttributeModifier { return setAttr("oninput", value) }

// OnKeyDown sets the onkeydown attribute.
func OnKeyDown(value string) AttributeModifier { return setAttr("onkeydown", value) }

// HxGet sets the htmx hx-get attribute.
func HxGet(value string) AttributeModifier { return setAttr("hx-get", value) }

// HxPost sets the htmx hx-post attribute.
func HxPost(value string) AttributeModifier { return setAttr("hx-post", value) }

// HxPut sets the htmx hx-put attribute.
func HxPut(value string) AttributeModifier { return setAttr("hx-put", value) }

// HxPatch sets the htmx hx-patch attribute.
func HxPatch(value string) AttributeModifier { return setAttr("hx-patch", value) }

// HxDelete sets the htmx hx-delete attribute.
func HxDelete(value string) AttributeModifier { return setAttr("hx-delete", value) }

// HxTrigger sets the htmx hx-trigger attribute.
func HxTrigger(value string) AttributeModifier { return setAttr("hx-trigger", value) }

// HxTarget sets the htmx hx-target attribute.
func HxTarget(value string) AttributeModifier { return setAttr("hx-target", value) }

// HxSwap sets the htmx hx-swap attribute.
func HxSwap(value string) AttributeModifier { return setAttr("hx-swap", value) }

// HxSwapOOB sets the htmx hx-swap-oob attribute, e.g. "true" or "outerHTML:#id".
func HxSwapOOB(value string) AttributeModifier { return setAttr("hx-swap-oob", value) }

// HxIndicator sets the htmx hx-indicator attribute.
func HxIndicator(value string) AttributeModifier { return setAttr("hx-indicator", value) }

// HxConfirm sets the htmx hx-confirm attribute.
func HxConfirm(value string) AttributeModifier { return setAttr("hx-confirm", value) }

// HxInclude sets the htmx hx-include attribute.
func HxInclude(value string) AttributeModifier { return setAttr("hx-include", value) }

// HxBoost sets the htmx hx-boost attribute, "true" or "false".
func HxBoost(value string) AttributeModifier { return setAttr("hx-boost", value) }

// HxSelect sets the htmx hx-select attribute.
func HxSelect(value string) AttributeModifier { return setAttr("hx-select", value) }

// HxPushURL sets the htmx hx-push-url attribute, e.g. "true" or a URL.
func HxPushURL(value string) AttributeModifier { return setAttr("hx-push-url", value) }

// HxReplaceURL sets the htmx hx-replace-url attribute, e.g. "true" or a URL.
func HxReplaceURL(value string) AttributeModifier { return setAttr("hx-replace-url", value) }

// HxVals sets the htmx hx-vals attribute, which takes JSON such as
// {"id": 1}.
func HxVals(value string) AttributeModifier { return setAttr("hx-vals", value) }

// HxHeaders sets the htmx hx-headers attribute, which takes JSON such as
// {"X-Token": "abc"}.
func HxHeaders(value string) AttributeModifier { return setAttr("hx-headers", value) }

// HxSync sets the htmx hx-sync attribute.
func HxSync(value string) AttributeModifier { return setAttr("hx-sync", value) }

// HxExt sets the htmx hx-ext attribute.
func HxExt(value string) AttributeModifier { return setAttr("hx-ext", value) }

// HxDisabledElt sets the htmx hx-disabled-elt attribute.
func HxDisabledElt(value string) AttributeModifier { return setAttr("hx-disabled-elt", value) }

// HxOn sets an htmx hx-on attribute, which runs code when event fires, e.g.
// HxOn("click", "...") for hx-on:click. Start htmx events with a colon, as in
// HxOn(":after-request", "..."). The event isn't escaped, so it must not come
// from user input.
func HxOn(event, code string) AttributeModifier { return setAttr("hx-on:"+event, code) }
