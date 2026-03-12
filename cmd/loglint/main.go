package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/dreadew/loglint/pkg/loglint"
)

func main() {
	singlechecker.Main(loglint.Analyzer)
}
