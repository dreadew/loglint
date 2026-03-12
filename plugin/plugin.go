package main

import (
	"golang.org/x/tools/go/analysis"

	"github.com/dreadew/loglint/pkg/loglint"
)

var AnalyzerPlugin analyzerPlugin //nolint:deadcode,unused

type analyzerPlugin struct{}

func (analyzerPlugin) GetAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{loglint.Analyzer}
}
