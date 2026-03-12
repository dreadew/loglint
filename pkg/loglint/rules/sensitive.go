package rules

import (
	"fmt"
	"strings"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
)

type SensitiveDataRule struct {
	patterns []string
}

func NewSensitiveDataRule(patterns []string) Rule {
	lower := make([]string, 0, len(patterns))
	for _, p := range patterns {
		lower = append(lower, strings.ToLower(p))
	}
	return &SensitiveDataRule{patterns: lower}
}

func (r *SensitiveDataRule) Name() string {
	return "no_sensitive_data"
}

func (r *SensitiveDataRule) Check(call logcall.LogCall) []Violation {
	if call.RawMessage == "" {
		return nil
	}

	lower := strings.ToLower(call.RawMessage)

	for _, pattern := range r.patterns {
		if strings.Contains(lower, pattern) {
			return []Violation{
				{
					Message: fmt.Sprintf(
						"log message %q may contain sensitive data (matched pattern %q)",
						call.RawMessage, pattern,
					),
				},
			}
		}
	}

	return nil
}
