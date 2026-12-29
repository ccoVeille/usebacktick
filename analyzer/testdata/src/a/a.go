package a

import (
	"encoding/json"
	"strings"
)

func target() {
	// strings that could be simplified

	_ = "foo\"bar" // want `use raw string literal`
	_ = "foo\\bar" // want `use raw string literal`
	_ = "\\u0022" // want `use raw string literal`
	_ = "\\302" // want `use raw string literal`

	_ = strings.Contains(
		"ab",
		"\\n", // want `use raw string literal`
	)

	var dest any
	_ = json.Unmarshal(
		[]byte("{foo: \"bar\"}"), // want `use raw string literal`
		&dest,
	)
}

func stable() {
	// using backticks would be useless as the string literal is already in its simplest form
	_ = "foo bar"

	// already using backticks
	_ = `foo bar`

	// cannot use backticks as the string contains a backtick
	_ = "foo`bar"

	// using new lines in a raw string literal would not improve readability
	_ = "foo\nbar"
}

func notReadable() {
	// even if tab can be represented in a raw string literal, it's not readable, so we don't want to suggest it
	_ = "foo\tbar"

	// Unicode, hex, and octal escape sequences are preserved
	// if someone wants to use them, we don't want to suggest to use backticks
	_ = "foo\u1F601bar"
	_ = "foo\x41bar"
	_ = "foo\u1F601bar"
	_ = "foo\101bar"
	_ = "\302\240"
	_ = "\\u0022\u00a0"
	_ = "\\\u00a0"
}
