package logcall

import (
	"go/ast"
	"go/token"
	"go/types"
)

type LogCall struct {
	Pos        token.Pos
	MessageArg *ast.BasicLit
	RawMessage string
}

type Detector struct {
	typeInfo *types.Info
}

func NewDetector(info *types.Info) *Detector {
	return &Detector{typeInfo: info}
}

func (d *Detector) Detect(node ast.Node) []LogCall {
	var calls []LogCall

	ast.Inspect(node, func(n ast.Node) bool {
		callExpr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if !d.isLogCall(callExpr) {
			return true
		}

		if len(callExpr.Args) == 0 {
			return true
		}

		lit, raw := extractStringLiteral(callExpr.Args[0])
		calls = append(calls, LogCall{
			Pos:        callExpr.Pos(),
			MessageArg: lit,
			RawMessage: raw,
		})

		return true
	})

	return calls
}

func (d *Detector) isLogCall(callExpr *ast.CallExpr) bool {
	sel, ok := callExpr.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	obj := d.typeInfo.ObjectOf(sel.Sel)
	if obj == nil {
		return false
	}

	pkg := obj.Pkg()
	if pkg == nil {
		return false
	}

	return IsLogMethod(pkg.Path(), sel.Sel.Name)
}

func extractStringLiteral(expr ast.Expr) (*ast.BasicLit, string) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil, ""
	}

	raw := lit.Value
	if len(raw) >= 2 {
		raw = raw[1 : len(raw)-1]
	}

	return lit, raw
}
