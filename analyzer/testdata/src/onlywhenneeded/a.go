package onlywhenneeded

func target() {
	// raw string literals that could be simplified to double-quoted string literals
	_ = `foo`     // want `use quoted string literal`
	_ = `foo bar` // want `use quoted string literal`
	_ = ``        // want `use quoted string literal`
}

func stable() {
	// already using backticks because of double quotes or backslashes
	_ = `foo"bar`
	_ = `foo\bar`
	_ = `\n`
	_ = `foo\tbar`
	_ = `foo\rbar`
	_ = `foo\nbar`
	// TODO: think more cases

	// multiline raw string literal should stay raw
	_ = `foo
bar`
}
