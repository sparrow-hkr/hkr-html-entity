package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

const version = "1.0.0"

func encodeNumeric(s string, base int, chars string) string {
	var b strings.Builder
	for _, r := range s {
		encode := chars == "all" || isHTMLSpecial(r)
		if encode {
			if base == 10 {
				fmt.Fprintf(&b, "&#%d;", r)
			} else {
				fmt.Fprintf(&b, "&#x%X;", r)
			}
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isHTMLSpecial(r rune) bool {
	switch r {
	case '&', '<', '>', '"', '\'':
		return true
	default:
		return false
	}
}

// Unicode special mode escapes non-ASCII and control characters.
// All mode escapes every Unicode code point as UTF-16 \uXXXX units.
func encodeUnicode(s, chars string) string {
	var b strings.Builder
	for _, r := range s {
		encode := chars == "all" || r > unicode.MaxASCII || unicode.IsControl(r)
		if !encode {
			b.WriteRune(r)
			continue
		}

		// Encode UTF-16 code units so supplementary-plane characters
		// are represented by a valid surrogate pair.
		for _, unit := range utf16.Encode([]rune{r}) {
			fmt.Fprintf(&b, `\u%04X`, unit)
		}
	}
	return b.String()
}

func decodeUnicode(s string) (string, error) {
	// Treat the input as the contents of a JSON string so standard escapes
	// and UTF-16 surrogate pairs are decoded consistently.
	var out string
	if err := json.Unmarshal([]byte(`"`+s+`"`), &out); err != nil {
		return "", fmt.Errorf("invalid Unicode escape sequence: %w", err)
	}
	return out, nil
}

func convert(mode, chars, input string) (string, error) {
	switch mode {
	case "html-encode":
		if chars == "special" {
			return html.EscapeString(input), nil
		}
		return encodeNumeric(input, 10, "all"), nil
	case "html-decode":
		return html.UnescapeString(input), nil
	case "html-decimal":
		return encodeNumeric(input, 10, chars), nil
	case "html-hex":
		return encodeNumeric(input, 16, chars), nil
	case "unicode-encode":
		return encodeUnicode(input, chars), nil
	case "unicode-decode":
		return decodeUnicode(input)
	default:
		return "", fmt.Errorf("unknown mode %q", mode)
	}
}

func readInput(textValue, inputFile string, textSet bool) ([]byte, error) {
	sources := 0
	if textSet {
		sources++
	}
	if inputFile != "" {
		sources++
	}
	if sources > 1 {
		return nil, errors.New("choose only one input source: -text, -in, or stdin")
	}

	if textSet {
		return []byte(textValue), nil
	}
	if inputFile != "" {
		return os.ReadFile(inputFile)
	}

	info, err := os.Stdin.Stat()
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, errors.New("no input provided; use -text, -in, or pipe data through stdin")
	}
	return io.ReadAll(os.Stdin)
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hkr-html-entity", flag.ContinueOnError)
	fs.SetOutput(stderr)

	mode := fs.String("mode", "html-encode", "html-encode|html-decode|html-decimal|html-hex|unicode-encode|unicode-decode")
	chars := fs.String("chars", "special", "character selection: special|all (encoding modes only)")
	textValue := fs.String("text", "", "text to convert")
	inputFile := fs.String("in", "", "read input from file")
	outputFile := fs.String("out", "", "write output to file")
	showVersion := fs.Bool("version", false, "show version")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "hkr-html-entity %s\n", version)
		return 0
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}
	if *chars != "special" && *chars != "all" {
		fmt.Fprintln(stderr, "invalid -chars value: use special or all")
		return 2
	}

	textSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "text" {
			textSet = true
		}
	})

	data, err := readInput(*textValue, *inputFile, textSet)
	if err != nil {
		fmt.Fprintln(stderr, "input error:", err)
		return 1
	}
	if !utf8.Valid(data) {
		fmt.Fprintln(stderr, "input error: input is not valid UTF-8")
		return 1
	}

	result, err := convert(*mode, *chars, string(data))
	if err != nil {
		fmt.Fprintln(stderr, "conversion error:", err)
		return 1
	}

	if *outputFile != "" {
		if err := os.WriteFile(*outputFile, []byte(result), 0600); err != nil {
			fmt.Fprintln(stderr, "output error:", err)
			return 1
		}
		return 0
	}

	if _, err := io.WriteString(stdout, result); err != nil {
		fmt.Fprintln(stderr, "output error:", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
