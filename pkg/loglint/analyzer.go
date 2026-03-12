package loglint

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
)

const analyzerName = "loglint"
const analyzerDoc = `loglint checks log messages for style and security violations.

Rules:
  lowercase         — messages must start with a lowercase letter
  english_only      — messages must use Latin characters only
  no_special_chars  — messages must not contain special characters or emoji
  no_sensitive_data — messages must not reference sensitive data keywords`

var configFlag string

var Analyzer = &analysis.Analyzer{
	Name:     analyzerName,
	Doc:      analyzerDoc,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func init() {
	Analyzer.Flags.StringVar(&configFlag, "config", ".loglint.yaml",
		"path to the loglint YAML configuration file")
}

func run(pass *analysis.Pass) (interface{}, error) {
	cfg, err := LoadConfig(configFlag)
	if err != nil {
		cfg = DefaultConfig()
	}

	runner := NewRunner(cfg)
	detector := logcall.NewDetector(pass.TypesInfo)

	nodeFilter := []ast.Node{(*ast.File)(nil)}
	inspectorPass := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	inspectorPass.Preorder(nodeFilter, func(n ast.Node) {
		file, ok := n.(*ast.File)
		if !ok {
			return
		}

		calls := detector.Detect(file)
		results := runner.Run(calls)

		for _, result := range results {
			for _, violation := range result.Violations {
				diag := analysis.Diagnostic{
					Pos:     result.Call.Pos,
					Message: violation.Message,
				}

				if violation.SuggestedFix != nil {
					diag.SuggestedFixes = []analysis.SuggestedFix{*violation.SuggestedFix}
				}

				pass.Report(diag)
			}
		}
	})

	return nil, nil
}
