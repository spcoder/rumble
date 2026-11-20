# Changelog

rumble follows [semantic versioning](https://semver.org). From v1.0.0 on, breaking changes need a new major version and import path.

## v0.9.0 (2026-11-19)

The first tagged release, and the release candidate for v1.0.0. The API is meant to be final, so please report anything that should change before v1.0.0.

If you used an untagged version, these changes affect you:

### Changed

- Tags, attributes and helpers are now functions instead of package variables, so they can't be reassigned and each one is documented.
- Values that took no arguments are now functions: `Nothing()`, `Nbsp()`, and the boolean attributes `AutoFocus()`, `Defer()`, `Disabled()` and `Required()`. Tag functions still accept them uncalled, as in `Button(Disabled, "Save")`.
- Renamed `Id` to `ID`, `Html` to `HTML`, `Bold` to `B` and `Italic` to `I`.
- Tags whose names are initialisms are all caps, as Go names are: `BR`, `HR`, `WBR`, `DL`, `DT`, `DD`, `TR`, `TH`, `TD`, `BDI`, `BDO`, `RT` and `RP`.
- `MergeModifiers` returns `[]AttributeModifier` instead of `[]any`, so a component can pass merged modifiers on to another component.
- `When` returns `Hypertext` instead of `[]Hypertext`, and replaces `WhenOne`.
- `ForEachWithIndex` passes the index first, `func(int, T)`, like a range loop.
- `HxSwapOob` and `HxBoost` take a value, e.g. `HxSwapOob("true")` and `HxBoost("true")`.
- `CheckedWhen` renders `checked="checked"`, like the other boolean attributes.
- Text inside `Script` and `Style` is no longer HTML-escaped, which broke code such as `a < b`. `</` is written as `<\/` instead, so the text can't close the element.
- rumble needs Go 1.23 or later, for iterators. The `go` directive no longer names a patch release, so any 1.23 release works.

### Added

- `For`, `Target`, `Width`, `Height` and `Role` attributes, and `Aria` for `aria-*` attributes.
- `Checked`, `Hidden`, `Multiple`, `ReadOnly` and `Selected` boolean attributes.
- `DisabledWhen`, `HiddenWhen`, `ReadOnlyWhen`, `RequiredWhen` and `SelectedWhen`.
- `HxPut` and `HxPatch`.
- `ForEachSeq` and `ForEachSeq2`, which work like `ForEach` for iterators.
- Doc comments for every exported identifier, and a security policy.

### Removed

- The aliases `Ol`, `Ul`, `Li`, `Anchor` and `Attribute`. Use `OL`, `UL`, `LI`, `A` and `Attr`.
- `AutoFocusValue` and `HxSwapOobValue`. Use `AutoFocus` and `HxSwapOob`.
- `Ref` and `InitialScale`, which aren't HTML attributes. Use `Attr` if you need them.
- `CoalesceString`. Use `cmp.Or` from the standard library.
