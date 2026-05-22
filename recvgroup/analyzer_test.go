package recvgroup_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/brahmlower/recvgroup/recvgroup"
)

func testdata(t *testing.T) string {
	t.Helper()

	_, self, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not determine test file path")
	}

	return filepath.Join(filepath.Dir(self), "..", "testdata")
}

func TestAnalyzer(t *testing.T) {
	t.Parallel()
	analysistest.Run(t, testdata(t), recvgroup.Analyzer, "p")
}

func TestAnalyzerSameFile(t *testing.T) {
	t.Parallel()

	a := recvgroup.NewAnalyzer(recvgroup.Config{SameFile: true})
	analysistest.Run(t, testdata(t), a, "samefile")
}
