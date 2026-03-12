package loglint

import (
	"github.com/dreadew/loglint/pkg/loglint/logcall"
	"github.com/dreadew/loglint/pkg/loglint/rules"
)

type Runner struct {
	activeRules []rules.Rule
}

func NewRunner(cfg *Config) *Runner {
	var active []rules.Rule

	if cfg.Rules.Lowercase {
		active = append(active, rules.NewLowercaseRule())
	}

	if cfg.Rules.EnglishOnly {
		active = append(active, rules.NewEnglishOnlyRule())
	}

	if cfg.Rules.NoSpecialChars {
		active = append(active, rules.NewNoSpecialCharsRule())
	}

	if cfg.Rules.NoSensitiveData {
		active = append(active, rules.NewSensitiveDataRule(cfg.SensitivePatterns))
	}

	return &Runner{activeRules: active}
}

type RunResult struct {
	Call       logcall.LogCall
	Violations []rules.Violation
}

func (r *Runner) Run(calls []logcall.LogCall) []RunResult {
	var results []RunResult

	for _, call := range calls {
		var violations []rules.Violation

		for _, rule := range r.activeRules {
			violations = append(violations, rule.Check(call)...)
		}

		if len(violations) > 0 {
			results = append(results, RunResult{
				Call:       call,
				Violations: violations,
			})
		}
	}

	return results
}
