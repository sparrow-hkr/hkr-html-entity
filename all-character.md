# HTML Entity Character Reference

This file documents common ASCII characters and their HTML entity forms.
The decimal and hexadecimal columns are numeric character references.
The named column lists a commonly supported HTML named reference when one
exists; not every character has a short named reference.

**Important:** HTML has a very large named-character-reference set, and
Unicode contains over a million possible code points. This reference is a
practical printable-ASCII table, not an exhaustive Unicode database.

## HTML-special characters

| Character | Name | Named entity | Decimal | Hexadecimal |
|---|---|---|---|---|
| `&` | Ampersand | `&amp;` | `&#38;` | `&#x26;` |
| `<` | Less-than | `&lt;` | `&#60;` | `&#x3C;` |
| `>` | Greater-than | `&gt;` | `&#62;` | `&#x3E;` |
| `"` | Quotation mark | `&quot;` | `&#34;` | `&#x22;` |
| `'` | Apostrophe | `&apos;`* | `&#39;` | `&#x27;` |

*`&apos;` is supported by modern HTML, though `&#39;` is also commonly used.

## Printable ASCII (0x20–0x7E)

| Character | Name | Decimal | Hexadecimal |
|---|---|---:|---|
| space | Space | `&#32;` | `&#x20;` |
| `!` | Exclamation mark | `&#33;` | `&#x21;` |
| `"` | Quotation mark | `&#34;` | `&#x22;` |
| `#` | Number sign | `&#35;` | `&#x23;` |
| `$` | Dollar sign | `&#36;` | `&#x24;` |
| `%` | Percent sign | `&#37;` | `&#x25;` |
| `&` | Ampersand | `&#38;` | `&#x26;` |
| `'` | Apostrophe | `&#39;` | `&#x27;` |
| `(` | Left parenthesis | `&#40;` | `&#x28;` |
| `)` | Right parenthesis | `&#41;` | `&#x29;` |
| `*` | Asterisk | `&#42;` | `&#x2A;` |
| `+` | Plus sign | `&#43;` | `&#x2B;` |
| `,` | Comma | `&#44;` | `&#x2C;` |
| `-` | Hyphen-minus | `&#45;` | `&#x2D;` |
| `.` | Period | `&#46;` | `&#x2E;` |
| `/` | Slash | `&#47;` | `&#x2F;` |
| `0`–`9` | Digits | `&#48;`–`&#57;` | `&#x30;`–`&#x39;` |
| `:` | Colon | `&#58;` | `&#x3A;` |
| `;` | Semicolon | `&#59;` | `&#x3B;` |
| `<` | Less-than | `&#60;` | `&#x3C;` |
| `=` | Equals sign | `&#61;` | `&#x3D;` |
| `>` | Greater-than | `&#62;` | `&#x3E;` |
| `?` | Question mark | `&#63;` | `&#x3F;` |
| `@` | At sign | `&#64;` | `&#x40;` |
| `A`–`Z` | Uppercase letters | `&#65;`–`&#90;` | `&#x41;`–`&#x5A;` |
| `[` | Left square bracket | `&#91;` | `&#x5B;` |
| `\` | Backslash | `&#92;` | `&#x5C;` |
| `]` | Right square bracket | `&#93;` | `&#x5D;` |
| `^` | Caret | `&#94;` | `&#x5E;` |
| `_` | Underscore | `&#95;` | `&#x5F;` |
| `` ` `` | Grave accent | `&#96;` | `&#x60;` |
| `a`–`z` | Lowercase letters | `&#97;`–`&#122;` | `&#x61;`–`&#x7A;` |
| `{` | Left curly brace | `&#123;` | `&#x7B;` |
| `|` | Vertical bar | `&#124;` | `&#x7C;` |
| `}` | Right curly brace | `&#125;` | `&#x7D;` |
| `~` | Tilde | `&#126;` | `&#x7E;` |

## Common named HTML entities

| Character | Named entity | Unicode |
|---|---|---|
| non-breaking space | `&nbsp;` | U+00A0 |
| © | `&copy;` | U+00A9 |
| ® | `&reg;` | U+00AE |
| ™ | `&trade;` | U+2122 |
| € | `&euro;` | U+20AC |
| £ | `&pound;` | U+00A3 |
| ¥ | `&yen;` | U+00A5 |
| « | `&laquo;` | U+00AB |
| » | `&raquo;` | U+00BB |
| – | `&ndash;` | U+2013 |
| — | `&mdash;` | U+2014 |
| ‘ | `&lsquo;` | U+2018 |
| ’ | `&rsquo;` | U+2019 |
| “ | `&ldquo;` | U+201C |
| ” | `&rdquo;` | U+201D |
| • | `&bull;` | U+2022 |
| … | `&hellip;` | U+2026 |
| × | `&times;` | U+00D7 |
| ÷ | `&divide;` | U+00F7 |
| ± | `&plusmn;` | U+00B1 |

## Unicode notation

A Unicode code point is commonly written as `U+` followed by hexadecimal
digits. For example:

| Character | Code point | Decimal entity | Hex entity |
|---|---|---|---|
| A | U+0041 | `&#65;` | `&#x41;` |
| বাংলা ব | U+09AC | `&#2476;` | `&#x9AC;` |
| 😀 | U+1F600 | `&#128512;` | `&#x1F600;` |

The tool's `html-decimal -chars all` and `html-hex -chars all` modes can
generate numeric references for the actual input text, including Unicode
characters not listed in this reference.
