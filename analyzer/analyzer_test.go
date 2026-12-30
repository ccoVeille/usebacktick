package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestUseBackticks(t *testing.T) {
	tests := []struct {
		name     string
		litValue string
		want     string
		wantOK   bool
	}{
		{
			name:     "simple escape",
			litValue: `"foo\"bar"`,
			want:     "`foo\"bar`",
			wantOK:   true,
		},
		{
			name:     "backslash escape",
			litValue: `"foo\\bar"`,
			want:     "`foo\\bar`",
			wantOK:   true,
		},
		{
			name:     "already simplest form",
			litValue: `"foobar"`,
			wantOK:   false,
		},
		{
			name:     "already raw string",
			litValue: "`foobar`",
			wantOK:   false,
		},
		{
			name:     "contains tab",
			litValue: `"foo\tbar"`,
			wantOK:   false,
		},
		{
			name:     "not backquotable due to backtick in value",
			litValue: "\"foo`bar\"",
			wantOK:   false,
		},
		{
			name:     "unicode escape sequence preserved",
			litValue: `"foo\u1F601bar"`,
			wantOK:   false,
		},
		{
			name:     "long unicode escape sequence preserved",
			litValue: `"foo\U0001F601bar"`,
			wantOK:   false,
		},
		{
			name:     "hex escape sequence preserved",
			litValue: `"foo\x41bar"`,
			wantOK:   false,
		},
		{
			name:     "octal no-break space preserved",
			litValue: `"\302\240"`,
			wantOK:   false,
		},
		{
			name:     "escaped backslash before unicode-like text",
			litValue: `"\\u0022"`,
			want:     "`\\u0022`",
			wantOK:   true,
		},
		{
			name:     "newline not backquotable",
			litValue: `"foo\nbar\"baz"`,
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := checkIfBackticksAreSuitable(tt.litValue)
			if ok != tt.wantOK {
				t.Fatalf("checkIfBackticksAreSuitable(%q) ok = %v, want %v", tt.litValue, ok, tt.wantOK)
			}

			if ok && got != tt.want {
				t.Fatalf("checkIfBackticksAreSuitable(%q) = %q, want %q", tt.litValue, got, tt.want)
			}
		})
	}
}

func TestCheckIfQuotesAreSuitable(t *testing.T) {
	tests := []struct {
		name     string
		litValue string
		want     string
		wantOK   bool
	}{
		{
			name:     "simple raw string",
			litValue: "`foo`",
			want:     `"foo"`,
			wantOK:   true,
		},
		{
			name:     "raw string with space",
			litValue: "`foo bar`",
			want:     `"foo bar"`,
			wantOK:   true,
		},
		{
			name:     "empty raw string",
			litValue: "``",
			want:     `""`,
			wantOK:   true,
		},
		{
			name:     "raw string with single quote",
			litValue: "`foo'bar`",
			want:     `"foo'bar"`,
			wantOK:   true,
		},
		{
			name:     "raw string with unicode",
			litValue: "`foo 😁 bar`",
			want:     `"foo 😁 bar"`,
			wantOK:   true,
		},
	}

	assertCheckIfQuotesAreSuitable(t, tests)
}

func TestCheckIfQuotesAreNotSuitable(t *testing.T) {
	tests := []struct {
		name     string
		litValue string
		want     string
		wantOK   bool
	}{
		{name: "raw string with double quote", litValue: "`foo\"bar`", wantOK: false},
		{name: "raw string with backslash", litValue: "`foo\\bar`", wantOK: false},
		{name: "raw string with literal backslash n", litValue: "`\\n`", wantOK: false},
		{name: "multiline raw string", litValue: "`foo\nbar`", wantOK: false},
		{name: "raw string with tab", litValue: "`foo\tbar`", wantOK: false},
		{name: "raw string with carriage return", litValue: "`foo\rbar`", wantOK: false},
		{name: "raw string with non-printable unicode", litValue: "`foo\u00a0bar`", wantOK: false},
		{name: "already double-quoted string", litValue: `"foo"`, wantOK: false},
	}

	assertCheckIfQuotesAreSuitable(t, tests)
}

func assertCheckIfQuotesAreSuitable(t *testing.T, tests []struct {
	name     string
	litValue string
	want     string
	wantOK   bool
},
) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := checkIfQuotesAreSuitable(tt.litValue)
			if ok != tt.wantOK {
				t.Fatalf("checkIfQuotesAreSuitable(%q) ok = %v, want %v", tt.litValue, ok, tt.wantOK)
			}

			if ok && got != tt.want {
				t.Fatalf("checkIfQuotesAreSuitable(%q) = %q, want %q", tt.litValue, got, tt.want)
			}
		})
	}
}

func TestBasicStringLiteralValue(t *testing.T) {
	const src = `package p

func f() {
	_ = "double"
	_ = ` + "`raw`" + `
	_ = 42
}
`

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}

	var lits []*ast.BasicLit

	ast.Inspect(file, func(n ast.Node) bool {
		lit, skip := basicStringLiteralValue(n)
		if !skip {
			lits = append(lits, lit)
		}

		return true
	})

	if len(lits) != 2 {
		t.Fatalf("got %d string literals, want 2", len(lits))
	}

	if lits[0].Value != `"double"` {
		t.Fatalf("got first literal %q, want %q", lits[0].Value, `"double"`)
	}

	if lits[1].Value != "`raw`" {
		t.Fatalf("got second literal %q, want %q", lits[1].Value, "`raw`")
	}
}

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		pattern string
		options map[string]string
	}{
		"generic cases": {
			pattern: "a",
		},
		"only-when-needed enabled": {
			pattern: "onlywhenneeded",
			options: map[string]string{OnlyWhenNeededSetting: "true"},
		},
		"only-when-needed disabled": {
			pattern: "noonlywhenneeded",
			options: map[string]string{OnlyWhenNeededSetting: "false"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			a := New(nil)
			for k, v := range tc.options {
				err := a.Flags.Set(k, v)
				if err != nil {
					t.Fatal(err)
				}
			}

			analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), a, tc.pattern)
		})
	}
}
