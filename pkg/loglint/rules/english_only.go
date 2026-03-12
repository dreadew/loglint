package rules

import (
	"fmt"
	"unicode"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
)

type EnglishOnlyRule struct{}

func NewEnglishOnlyRule() Rule {
	return &EnglishOnlyRule{}
}

func (r *EnglishOnlyRule) Name() string {
	return "english_only"
}

func (r *EnglishOnlyRule) Check(call logcall.LogCall) []Violation {
	if call.RawMessage == "" {
		return nil
	}

	for _, ch := range call.RawMessage {
		if isNonLatinLetter(ch) {
			return []Violation{
				{
					Message: fmt.Sprintf(
						"log message %q must use English (Latin) characters only",
						call.RawMessage,
					),
				},
			}
		}
	}

	return nil
}

func isNonLatinLetter(r rune) bool {
	if !unicode.IsLetter(r) {
		return false
	}
	return r > 0x00FF
}
