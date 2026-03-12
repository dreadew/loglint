package tests

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/dreadew/loglint/pkg/loglint"
)

func TestAnalyzer(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file path")
	}

	testdataDir := filepath.Join(filepath.Dir(currentFile), "..", "testdata")

	analysistest.Run(t, testdataDir, loglint.Analyzer, "basic")
	analysistest.Run(t, testdataDir, loglint.Analyzer, "english")
}
