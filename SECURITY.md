# Security

## Supported versions

Security fixes are made for the latest release.

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub: open the repository's **Security** tab and choose **Report a vulnerability**. Don't open a public issue.

You'll get a reply within a week. Once a fix is released, the report is published as a GitHub security advisory.

## What rumble guarantees

These are security bugs, and worth reporting:

- Strings, `[]byte`, `Text`, numbers and other values passed as children are HTML-escaped, so they can't add markup.
- Attribute values are HTML-escaped, so they can't end the attribute or the tag.
- Text inside `Script` and `Style` can't close the element.
- `Href`, `Src` and `Action` write a URL whose scheme isn't `http`, `https`, `mailto` or `tel` as `about:invalid#rumble`, so `javascript:` and other script URLs can't run. Relative URLs are kept.

These are not guarantees, and are documented as the caller's responsibility:

- `Raw` and `RawBytes` write markup as is.
- Tag names (`El`, `VoidEl`), attribute names (`Attr`), `Data` and `Aria` keys, and `HxOn` events aren't escaped.
- URLs in `Attr` and other attributes, such as `HxGet`, aren't checked.
- Text inside `Script`, `Style` and event attributes such as `OnClick` and `HxOn` is code. rumble doesn't make user input safe to run there.
