// Package analyzer implements a static analysis tool that suggests using raw string literals (backticks)
// instead of quoted string literals when it improves readability and does not change the meaning of the string.
package analyzer

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/ccoveille/usebacktick/internal/astutil"
)

// New defines the linter configuration for the go/analysis framework.
func New(settings any) *analysis.Analyzer {
	_ = settings // currently unused, but we keep it for future extensibility

	return &analysis.Analyzer{
		Name: "usebacktick",
		URL:  "https://github.com/ccoVeille/usebacktick",
		Doc:  "reports string literals that can be simplified with raw string literals (backticks).",

		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				regexpPackage := astutil.FindImport(file, "regexp")
				ast.Inspect(file, func(n ast.Node) bool {
					if regexpPackage.IsCallTo(n, "Compile", "MustCompile") {
						// these are already reported by staticcheck S1007
						return false
					}

					lit, skip := quotedStringLiteralValue(n)
					if skip {
						return true
					}

					newLitValue, replaced := useBackticks(lit.Value)
					if !replaced {
						return true
					}

					pass.Report(analysis.Diagnostic{
						Pos:     lit.Pos(),
						Message: "use raw string literal",
						URL:     "https://github.com/ccoVeille/usebacktick",
						SuggestedFixes: []analysis.SuggestedFix{
							{
								Message: "replace with raw string literal",
								TextEdits: []analysis.TextEdit{
									{
										Pos:     lit.Pos(),
										End:     lit.End(),
										NewText: []byte(newLitValue),
									},
								},
							},
						},
					})

					return true
				})
			}

			//nolint:nilnil // We don't need other analyzer to consume results from this analyzer
			return nil, nil
		},
	}
}

func quotedStringLiteralValue(n ast.Node) (*ast.BasicLit, bool) {
	lit, ok := n.(*ast.BasicLit)
	if !ok {
		return nil, true
	}

	if lit.Kind != token.STRING {
		return nil, true
	}

	if strings.HasPrefix(lit.Value, "`") {
		// the string literal is already a raw string literal
		return nil, true
	}

	return lit, false
}

// useBackticks checks if a raw string literal (backticks) can and should be suggested for litValue.
// Returns the new string literal and true if backticks are suitable.
func useBackticks(litValue string) (string, bool) {
	unquoted, err := strconv.Unquote(litValue)
	if err != nil {
		return "", false
	}

	if litValue == `"`+unquoted+`"` {
		// the string literal is already in its simplest form
		// using backticks would bring nothing
		return "", false
	}

	// TAB is allowed by [strconv.CanBackquote] but it's not readable in a raw string literal, so we don't want to suggest it
	if strings.Contains(unquoted, "\t") {
		return "", false
	}

	if !strconv.CanBackquote(unquoted) {
		// if the string literal is not convertible to a raw string, it's impossible to use backticks
		return "", false
	}

	// Only \\ and \" are worth removing. Any other escape sequence still present here
	// (\u, \U, \x, or octal) was likely written on purpose, so we should not suggest a change to backticks.
	//
	// some examples where we can assume the user wanted to use the escape sequence:
	// emoji: "\U0001F601" for 😁
	// unicode version of char: "\u0041" for letter A
	// hexadecimal version of char: "\x41" for letter A
	// octal version of a no-break space: "\302\240"
	if !hasOnlySafeEscapes(litValue) {
		return "", false
	}

	return "`" + unquoted + "`", true
}

// hasOnlySafeEscapes reports whether every escape sequence in s is \\ or \".
func hasOnlySafeEscapes(s string) bool {
	for {
		_, after, found := strings.Cut(s, `\`)
		if !found {
			return true
		}

		if after == "" || (after[0] != '\\' && after[0] != '"') {
			return false
		}

		s = after[1:]
	}
}
