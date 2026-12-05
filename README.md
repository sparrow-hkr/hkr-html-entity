# hkr-html-entity

A small, dependency-free Go command-line utility for HTML entity and Unicode
text conversion. It supports stdin, direct text, file input, and file output.

> This is a text-conversion utility, not an HTML sanitizer, XSS detector,
> browser emulator, or security boundary. Encoding does not make arbitrary
> content safe in every HTML, attribute, JavaScript, CSS, or URL context.

## Features

| Mode | Description |
|---|---|
| `html-encode` | Standard HTML escaping, or numeric decimal entities with `-chars all` |
| `html-decode` | Decode HTML named, decimal, and hexadecimal entities |
| `html-decimal` | Decimal numeric entities; `special` or `all` |
| `html-hex` | Hexadecimal numeric entities; `special` or `all` |
| `unicode-encode` | Encode Unicode as JSON-compatible `\uXXXX` escapes |
| `unicode-decode` | Decode JSON-compatible Unicode escapes, including surrogate pairs |

Character selection:

- `-chars special`: HTML modes encode the five HTML-special characters
  (`&`, `<`, `>`, `"`, `'`). Unicode mode escapes non-ASCII and control
  characters while leaving ordinary ASCII readable.
- `-chars all`: encode every Unicode code point. In Unicode mode, supplementary
  characters are represented using UTF-16 surrogate pairs.

`-chars` applies to encoding modes. It is ignored by decode modes.

## Requirements

- Go 1.22 or newer
- Linux, macOS, or Windows
- No third-party Go modules

## Project structure

```text
hkr-html-entity/
├── README.md
├── all-character.md
├── go.mod
├── main.go
└── main_test.go
```

## Setup

```bash
git clone <your-repository-url>
cd hkr-html-entity
gofmt -w main.go main_test.go
go test ./...
go build -o hkr-html-entity .
```

If you already have the source directory, skip `git clone`.

Install the binary into your user path:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 hkr-html-entity "$HOME/.local/bin/hkr-html-entity"
```

Ensure `$HOME/.local/bin` is on your `PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Add that export to `~/.bashrc` or `~/.zshrc` to keep it across sessions.

## Usage

### Help and version

```bash
./hkr-html-entity -h
./hkr-html-entity -version
```

### Direct text

```bash
./hkr-html-entity -mode html-encode -text '<tag attr="value">'
./hkr-html-entity -mode html-decode -text '&lt;tag&gt;'
```

### Stdin / pipes

```bash
printf '%s' '<tag>' | ./hkr-html-entity -mode html-encode
printf '%s' 'বাংলা 😀' | ./hkr-html-entity -mode unicode-encode -chars all
printf '%s' '\u09AC\u09BE\u0982\u09B2\u09BE' | ./hkr-html-entity -mode unicode-decode
```

### HTML decimal and hexadecimal

```bash
printf '%s' '<A & B>' | ./hkr-html-entity -mode html-decimal -chars special
printf '%s' 'Hello' | ./hkr-html-entity -mode html-decimal -chars all
printf '%s' '<A & B>' | ./hkr-html-entity -mode html-hex -chars special
printf '%s' 'Hello' | ./hkr-html-entity -mode html-hex -chars all
```

### Unicode

```bash
printf '%s' 'ABC বাংলা 😀' | ./hkr-html-entity -mode unicode-encode -chars special
printf '%s' 'ABC বাংলা 😀' | ./hkr-html-entity -mode unicode-encode -chars all
printf '%s' '\u0048\u0069' | ./hkr-html-entity -mode unicode-decode
```

Unicode decoding accepts JSON-style string escapes, including `\uXXXX` and
valid UTF-16 surrogate pairs. It also recognizes standard JSON escapes such as
`\\`, `\n`, and `\t`.

### Files

```bash
./hkr-html-entity -mode html-decode -in input.txt -out decoded.txt
./hkr-html-entity -mode unicode-encode -chars all -in input.txt -out encoded.txt
```

The output file is created with owner-only permissions where supported.

## Input rules

Exactly one input source is allowed:

1. `-text`
2. `-in`
3. stdin (when piped or redirected)

If no input is supplied in an interactive terminal, the program reports an
error rather than waiting indefinitely. `-text` and `-in` cannot be combined.

## Important browser-context note

HTML entity parsing depends on where text is placed in a document. HTML text
nodes, quoted attributes, script blocks, style blocks, and URLs have different
parsing rules. This program only transforms strings; it does not render HTML
or establish that output is safe. Use context-appropriate output encoding in
the application that creates the page.

## Tests

```bash
go test ./...
go test -race ./...
```

## License

Choose and add a license before redistributing the project.
