package rules

import (
	"fmt"
	"unicode"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
)

var forbiddenASCII = map[rune]bool{
	'!': true, '?': true, ';': true, ':': true, '.': true,
	',': true, '@': true, '#': true, '$': true, '%': true,
	'^': true, '&': true, '*': true, '(': true, ')': true,
	'[': true, ']': true, '{': true, '}': true, '|': true,
	'\\': true, '~': true, '`': true, '<': true, '>': true,
}

type NoSpecialCharsRule struct{}

func NewNoSpecialCharsRule() Rule {
	return &NoSpecialCharsRule{}
}

func (r *NoSpecialCharsRule) Name() string {
	return "no_special_chars"
}

func (r *NoSpecialCharsRule) Check(call logcall.LogCall) []Violation {
	if call.RawMessage == "" {
		return nil
	}

	for _, ch := range call.RawMessage {
		if isForbidden(ch) {
			return []Violation{
				{
					Message: fmt.Sprintf(
						"log message %q must not contain special characters or emoji (found %q)",
						call.RawMessage, ch,
					),
				},
			}
		}
	}

	return nil
}

func isForbidden(r rune) bool {
	if r < 128 {
		return forbiddenASCII[r]
	}

	if unicode.Is(unicode.S, r) {
		return true
	}

	if r >= 0x1F300 && r <= 0x1FFFF {
		return true
	}

	if r >= 0x1F100 && r <= 0x1F2FF {
		return true
	}

	if r >= 0x2700 && r <= 0x27BF {
		return true
	}

	return false
}
