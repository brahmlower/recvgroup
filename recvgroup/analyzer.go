// Package recvgroup implements a static analysis check that enforces
// contiguous grouping of methods by receiver type within a file.
package recvgroup

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
)

// Config holds the options for the recvgroup analyzer.
type Config struct {
	// SameFile requires that all methods on a type are declared in the same
	// file as the type definition itself.
	SameFile bool `json:"same-file"`
}

// Analyzer is the default analyzer with zero configuration.
var Analyzer = NewAnalyzer(Config{})

// NewAnalyzer returns an analyzer configured by cfg.
func NewAnalyzer(cfg Config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "recvgroup",
		Doc:  "checks that methods on the same receiver type are grouped contiguously within a file",
		URL:  "https://github.com/brahmlower/recvgroup",
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, cfg)
		},
	}
}

func run(pass *analysis.Pass, cfg Config) (any, error) {
	if cfg.SameFile {
		typeFiles := buildTypeFileMap(pass)
		checkSameFile(pass, typeFiles)
	}

	for _, file := range pass.Files {
		checkFile(pass, file)
	}

	return nil, nil
}

// checkFile enforces that methods on the same receiver type appear contiguously
// within a single file.
func checkFile(pass *analysis.Pass, file *ast.File) {
	closed := make(map[string]token.Pos) // type name → pos where its last group ended
	current := ""

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
			continue
		}

		typeName := extractReceiverType(fn)
		if typeName == "" || typeName == current {
			continue
		}

		if closedAt, isClosed := closed[typeName]; isClosed {
			pass.Reportf(fn.Pos(),
				"methods of %s are not grouped: interrupted at line %d",
				typeName, pass.Fset.Position(closedAt).Line)

			continue
		}

		if current != "" {
			closed[current] = fn.Pos()
		}

		current = typeName
	}
}

// checkSameFile enforces that every method is declared in the same file as its
// receiver type definition.
func checkSameFile(pass *analysis.Pass, typeFiles map[string]string) {
	for _, file := range pass.Files {
		methodFile := pass.Fset.Position(file.Pos()).Filename

		for _, decl := range file.Decls {
			checkMethodSameFile(pass, decl, typeFiles, methodFile)
		}
	}
}

func checkMethodSameFile(
	pass *analysis.Pass,
	decl ast.Decl,
	typeFiles map[string]string,
	methodFile string,
) {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv == nil || len(fn.Recv.List) == 0 {
		return
	}

	typeName := extractReceiverType(fn)
	if typeName == "" {
		return
	}

	typeFile, known := typeFiles[typeName]
	if !known || typeFile == methodFile {
		return
	}

	pass.Reportf(fn.Pos(),
		"method on %s must be in the same file as the type declaration",
		typeName)
}

// buildTypeFileMap returns a map from type name to the filename in which it is
// declared, for all type declarations visible in the package.
func buildTypeFileMap(pass *analysis.Pass) map[string]string {
	result := make(map[string]string)

	for _, file := range pass.Files {
		filename := pass.Fset.Position(file.Pos()).Filename

		for _, decl := range file.Decls {
			addTypeDecl(result, filename, decl)
		}
	}

	return result
}

func addTypeDecl(result map[string]string, filename string, decl ast.Decl) {
	genDecl, ok := decl.(*ast.GenDecl)
	if !ok || genDecl.Tok != token.TYPE {
		return
	}

	for _, spec := range genDecl.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if ok {
			result[typeSpec.Name.Name] = filename
		}
	}
}

// extractReceiverType returns the base type name from a method receiver,
// stripping pointer (*) and type parameters ([T, ...]).
func extractReceiverType(fn *ast.FuncDecl) string {
	expr := fn.Recv.List[0].Type

	// strip pointer
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	// strip type parameters: T[A] or T[A, B]
	switch idx := expr.(type) {
	case *ast.IndexExpr:
		expr = idx.X
	case *ast.IndexListExpr:
		expr = idx.X
	}

	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}

	return ""
}
