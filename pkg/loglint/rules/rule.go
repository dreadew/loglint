package rules

import (
	"golang.org/x/tools/go/analysis"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
)

type Violation struct {
	Message      string
	SuggestedFix *analysis.SuggestedFix
}

type Rule interface {
	Name() string
	Check(call logcall.LogCall) []Violation
}
