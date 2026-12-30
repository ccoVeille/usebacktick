package noonlywhenneeded

func target() {
	_ = "foo\"bar" // want `use raw string literal`
}

func stable() {
	_ = `foo`
	_ = `foo bar`
	_ = `foo"bar`
}
