package algorithms_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	moduleRe  = regexp.MustCompile(`(?m)^<!-- doc-verify:module (.+) -->$`)
	packageRe = regexp.MustCompile(`(?m)^<!-- doc-verify:package (\S+) (.+) -->$`)
)

func TestREADMEExists(t *testing.T) {
	if _, err := os.Stat("README.md"); err != nil {
		t.Fatalf("README.md must exist for agent-facing documentation: %v", err)
	}
}

func TestREADMEDocVerifyMatchesCode(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	content := string(readme)

	modMatch := moduleRe.FindStringSubmatch(content)
	if len(modMatch) != 2 {
		t.Fatal("README.md must contain <!-- doc-verify:module ... --> marker")
	}
	documentedModule := modMatch[1]

	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	actualModule := strings.TrimSpace(strings.TrimPrefix(strings.Split(string(goMod), "\n")[0], "module "))
	if documentedModule != actualModule {
		t.Fatalf("README module %q does not match go.mod module %q", documentedModule, actualModule)
	}

	matches := packageRe.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		t.Fatal("README.md must contain <!-- doc-verify:package ... --> markers")
	}

	for _, match := range matches {
		pkg := match[1]
		documented := strings.Fields(match[2])
		actual, err := exportedFuncs(filepath.Join(".", pkg))
		if err != nil {
			t.Fatalf("package %s: %v", pkg, err)
		}

		for _, name := range documented {
			if !actual[name] {
				t.Errorf("README documents %s.%s but no exported function exists", pkg, name)
			}
		}

		for name := range actual {
			found := false
			for _, doc := range documented {
				if doc == name {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("exported function %s.%s is missing from README doc-verify marker", pkg, name)
			}
		}
	}
}

func exportedFuncs(dir string) (map[string]bool, error) {
	names := make(map[string]bool)
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return nil, err
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || !fn.Name.IsExported() {
					continue
				}
				if fn.Recv == nil {
					names[fn.Name.Name] = true
				}
			}
		}
	}
	return names, nil
}
