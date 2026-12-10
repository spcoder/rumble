# Changelog

rumble follows [semantic versioning](https://semver.org). From v1.0.0 on, breaking changes need a new major version and import path.

## v0.11.0 (2026-12-10)

This is now the release candidate for v1.0.0.

### Changed

- `Href`, `Src` and `Action` check URLs. One whose scheme isn't `http`, `https`, `mailto` or `tel`, such as a `javascript:` URL, is written as `about:invalid#rumble`. Relative URLs are kept. Use `Attr` to write a trusted URL with another scheme.

### Added

- `ReplaceClass`, which replaces every class set before it. A component's caller can use it to replace the component's default classes instead of adding to them.

## v0.10.0 (2026-12-09)

Changes from building a real app with v0.9.0. This is now the release candidate for v1.0.0.

### Added

- `With` and `WithElse`, which build content from a value only when it isn't empty, so the content can safely read through a pointer that may be nil.

### Changed

- `Class` and `ClassWhen` take several values and join them with spaces, so a long list of classes can be split across lines. Existing calls work as before; only code that stores them in a variable of type `func(string) AttributeModifier` needs updating.

## v0.9.0 (2026-12-09)

The first tagged release, and the release candidate for v1.0.0. The API is meant to be final, so please report anything that should change before v1.0.0.

If you used an untagged version, these changes affect you:

### Changed

- Tags, attributes and helpers are now functions instead of package variables, so they can't be reassigned and each one is documented.
- Values that took no arguments are now functions: `Nothing()`, `NBSP()`, and the boolean attributes `AutoFocus()`, `Defer()`, `Disabled()` and `Required()`. Tag functions still accept them uncalled, as in `Button(Disabled, "Save")`.
- Renamed `Id` to `ID`, `Html` to `HTML`, `Bold` to `B` and `Italic` to `I`.
- Renamed `InlineStyle` to `StyleAttr`. An attribute whose name is taken by an element gets the `Attr` suffix, like `TitleAttr`.
- Tags whose names are initialisms are all caps, as Go names are: `BR`, `HR`, `WBR`, `DL`, `DT`, `DD`, `TR`, `TH`, `TD`, `BDI`, `BDO`, `RT` and `RP`.
- Other initialisms are all caps too: `Nbsp` is now `NBSP`, `HxSwapOob` is `HxSwapOOB`, and `SrcPng`, `SrcJpeg`, `SrcGif`, `SrcWebp` and `SrcAvif` are `SrcPNG`, `SrcJPEG`, `SrcGIF`, `SrcWebP` and `SrcAVIF`.
- `MergeModifiers` returns `[]AttributeModifier` instead of `[]any`, so a component can pass merged modifiers on to another component.
- `When` returns `Hypertext` instead of `[]Hypertext`, and replaces `WhenOne`.
- `ForEachWithIndex` passes the index first, `func(int, T)`, like a range loop.
- `HxSwapOOB` and `HxBoost` take a value, e.g. `HxSwapOOB("true")` and `HxBoost("true")`.
- `CheckedWhen` renders `checked="checked"`, like the other boolean attributes.
- Text inside `Script` and `Style` is no longer HTML-escaped, which broke code such as `a < b`. `</` is written as `<\/` instead, so the text can't close the element.
- rumble needs Go 1.23 or later, for iterators. The `go` directive no longer names a patch release, so any 1.23 release works.

### Added

- `For`, `Target`, `Width`, `Height` and `Role` attributes, and `Aria` for `aria-*` attributes.
- `Checked`, `Hidden`, `Multiple`, `ReadOnly` and `Selected` boolean attributes.
- `DisabledWhen`, `HiddenWhen`, `ReadOnlyWhen`, `RequiredWhen` and `SelectedWhen`.
- `Area`, `Map` and `Object` elements.
- `Cols`, `ColSpan`, `RowSpan`, `Min`, `Max`, `Step`, `Pattern`, `MinLength`, `MaxLength`, `Accept`, `EncType`, `Loading` and `Download` attributes, and `TitleAttr` for the title attribute.
- `Async`, `NoValidate` and `Open` boolean attributes.
- `HxPut`, `HxPatch`, `HxSelect`, `HxPushURL`, `HxReplaceURL`, `HxVals`, `HxHeaders`, `HxSync`, `HxExt` and `HxDisabledElt`, and `HxOn` for `hx-on:*` attributes.
- `ForEachSeq` and `ForEachSeq2`, which work like `ForEach` for iterators.
- Doc comments for every exported identifier, and a security policy.
- Runnable todo apps built with rumble: one with plain HTML forms in `examples/todo`, and one with htmx in `examples/todo-htmx`.

### Removed

- The aliases `Ol`, `Ul`, `Li`, `Anchor` and `Attribute`. Use `OL`, `UL`, `LI`, `A` and `Attr`.
- `AutoFocusValue` and `HxSwapOobValue`. Use `AutoFocus` and `HxSwapOOB`.
- `Ref` and `InitialScale`, which aren't HTML attributes. Use `Attr` if you need them.
- `CoalesceString` and `CoalesceText`. Use `cmp.Or` from the standard library, e.g. `Text(cmp.Or(a, b))`.
- `DivWhen`, `SpanWhen`, `ImgWhen`, `InputWhen` and `ScriptWhen`. Use `When`, e.g. `When(ok, Div(...))`.
