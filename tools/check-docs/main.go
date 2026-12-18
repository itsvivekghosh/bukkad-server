package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(info os.FileInfo) bool {
		return strings.HasSuffix(info.Name(), ".go") && !strings.HasSuffix(info.Name(), "_test.go") && !strings.HasPrefix(info.Name(), ".")
	}, parser.ParseComments)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing directory: %v\n", err)
		os.Exit(1)
	}

	hasErrors := false
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			if !hasFileHeader(file) {
				report(filepath.Base(filepath.Dir(fset.Position(file.Pos()).Filename)), fset.Position(file.Pos()).Filename, "Missing file-level header comment")
				hasErrors = true
			}
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.IsExported() {
					if fn.Doc == nil || len(fn.Doc.List) == 0 {
						report(filepath.Base(filepath.Dir(fset.Position(fn.Pos()).Filename)), fset.Position(fn.Pos()).Filename, fmt.Sprintf("Missing documentation for exported function: %s", fn.Name.Name))
						hasErrors = true
					}
				}
			}
		}
	}
	if hasErrors {
		os.Exit(1)
	}
}

func hasFileHeader(file *ast.File) bool {
	if file.Doc == nil || len(file.Doc.List) == 0 {
		return false
	}
	// Check for required sections
	content := file.Doc.Text()
	required := []string{"Package", "Key dependencies", "Concurrency"}
	for _, req := range required {
		if !strings.Contains(content, req) {
			return false
		}
	}
	return true
}

func report(location, filename, msg string) {
	fmt.Printf("DOC ERROR [%s] %s: %s\n", location, filename, msg)
}