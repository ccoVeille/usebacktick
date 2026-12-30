// Package analyzer implements a static analysis tool that suggests using raw string literals (backticks)
// instead of quoted string literals when it improves readability and does not change the meaning of the string,
// and quoted string literals when raw string literals are unnecessary.
package analyzer

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/ccoveille/usebacktick/internal/astutil"
)

// OnlyWhenNeededSetting is the flag name for reporting raw string literals that can use double quotes.
const OnlyWhenNeededSetting = "only-when-needed"

// New defines the linter configuration for the go/analysis framework.
func New(_ any) *analysis.Analyzer {
	l := &linter{}

	a := &analysis.Analyzer{
		Name: "usebacktick",
		URL:  "https://github.com/ccoVeille/usebacktick",
		Doc:  "reports string literals that can be simplified with raw string literals (backticks) or quoted string literals.",

		Run: l.run,
	}

	a.Flags.BoolVar(&l.onlyWhenNeeded, OnlyWhenNeededSetting, false,
		"Checks that basic literals are using quotes when no escaping is needed.")

	return a
}

type linter struct {
	onlyWhenNeeded bool
}

func (l *linter) run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		regexpPackage := astutil.FindImport(file, "regexp")

		ast.Inspect(file, func(n ast.Node) bool {
			if regexpPackage.IsCallTo(n, "Compile", "MustCompile") {
				// these are already reported by staticcheck S1007
				return false
			}

			lit, skip := basicStringLiteralValue(n)
			if skip {
				return true
			}

			l.checkStringLiteral(pass, lit)

			return true
		})
	}

	//nolint:nilnil // We don't need other analyzer to consume results from this analyzer
	return nil, nil
}

func (l *linter) checkStringLiteral(pass *analysis.Pass, lit *ast.BasicLit) {
	if len(lit.Value) == 0 {
		return
	}

	switch lit.Value[0] {
	case '"':
		newLitValue, ok := checkIfBackticksAreSuitable(lit.Value)
		if !ok {
			return
		}

		reportDiagnostic(pass, lit, "use raw string literal", "replace with raw string literal", newLitValue)
	case '`':
		if !l.onlyWhenNeeded {
			return
		}

		newLitValue, ok := checkIfQuotesAreSuitable(lit.Value)
		if !ok {
			return
		}

		reportDiagnostic(pass, lit, "use quoted string literal", "replace with quoted string literal", newLitValue)
	default:
		// Ignore any non-standard string literal prefix.
	}
}

func basicStringLiteralValue(n ast.Node) (*ast.BasicLit, bool) {
	lit, ok := n.(*ast.BasicLit)
	if !ok {
		return nil, true
	}

	if lit.Kind != token.STRING {
		return nil, true
	}

	return lit, false
}

// checkIfBackticksAreSuitable checks if a raw string literal (backticks) can and should be suggested for litValue.
// Returns the new string literal and true if backticks are suitable.
func checkIfBackticksAreSuitable(litValue string) (string, bool) {
	if !strings.HasPrefix(litValue, `"`) {
		return "", false
	}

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

// checkIfQuotesAreSuitable checks if a quoted string literal (quotes) can and should be suggested for litValue.
// Returns the new string literal and true if quotes are suitable.
func checkIfQuotesAreSuitable(litValue string) (string, bool) {
	if !strings.HasPrefix(litValue, "`") {
		return "", false
	}

	unquoted, err := strconv.Unquote(litValue)
	if err != nil {
		return "", false
	}

	if strings.Contains(litValue, "\r") {
		// Carriage returns are discarded in raw string literals.
		return "", false
	}

	quoted := strconv.Quote(unquoted)
	if quoted != `"`+unquoted+`"` {
		// If quoting requires escaping (e.g., `"`, `\`, `\n`, `\t`, or non-printable runes),
		// keep the raw string literal.
		return "", false
	}

	return quoted, true
}

func reportDiagnostic(pass *analysis.Pass, lit *ast.BasicLit, message, fixMessage, newText string) {
	pass.Report(analysis.Diagnostic{
		Pos:     lit.Pos(),
		Message: message,
		URL:     "https://github.com/ccoVeille/usebacktick",
		SuggestedFixes: []analysis.SuggestedFix{
			{
				Message: fixMessage,
				TextEdits: []analysis.TextEdit{
					{
						Pos:     lit.Pos(),
						End:     lit.End(),
						NewText: []byte(newText),
					},
				},
			},
		},
	})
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