package rules

import (
	"fmt"
	"go/token"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
)

type LowercaseRule struct{}

func NewLowercaseRule() Rule {
	return &LowercaseRule{}
}

func (r *LowercaseRule) Name() string {
	return "lowercase"
}

func (r *LowercaseRule) Check(call logcall.LogCall) []Violation {
	if call.RawMessage == "" {
		return nil
	}

	firstRune, size := utf8.DecodeRuneInString(call.RawMessage)
	if firstRune == utf8.RuneError || !unicode.IsUpper(firstRune) {
		return nil
	}

	fixed := string(unicode.ToLower(firstRune)) + call.RawMessage[size:]
	fixedLiteral := fmt.Sprintf("%q", fixed)

	var suggestedFix *analysis.SuggestedFix
	if call.MessageArg != nil {
		suggestedFix = &analysis.SuggestedFix{
			Message: "lowercase the first letter of the log message",
			TextEdits: []analysis.TextEdit{
				{
					Pos:     call.MessageArg.Pos(),
					End:     token.Pos(int(call.MessageArg.Pos()) + len(call.MessageArg.Value)),
					NewText: []byte(fixedLiteral),
				},
			},
		}
	}

	return []Violation{
		{
			Message:      fmt.Sprintf("log message %q must start with a lowercase letter", call.RawMessage),
			SuggestedFix: suggestedFix,
		},
	}
}
