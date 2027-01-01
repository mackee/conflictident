// Package conflictident provides an analyzer that finds identifiers declared
// in a function that hide an import or a package scope identifier.
package conflictident

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer is analysis.Analyzer settings for conflictident
var Analyzer = &analysis.Analyzer{
	Name: "conflictident",
	Doc:  Doc,
	Run:  run,
}

// Doc is description for the CLI
const Doc = "conflictident is linter that discover conflicts ident"

func run(pass *analysis.Pass) (any, error) {
	dir, err := os.Getwd()
	if err != nil {
		dir = ""
	}
	for _, file := range pass.Files {
		fileScope := pass.TypesInfo.Scopes[file]
		check := func(ident *ast.Ident) {
			if ident.Name == "_" {
				return
			}
			hidden := lookup(pass.Pkg.Scope(), fileScope, ident.Name)
			if hidden == nil {
				return
			}
			pos := pass.Fset.Position(hidden.Pos())
			pos.Filename = strings.TrimPrefix(pos.Filename, dir+string(filepath.Separator))
			pass.Reportf(ident.Pos(), "conflict identifier name of '%s' by %s.", ident.Name, pos)
		}

		// Signatures that have a body. Parameter names in other signatures, such
		// as an interface method or a func type, hide nothing.
		signatures := map[*ast.FuncType]bool{}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				signatures[n.Type] = true
			case *ast.FuncLit:
				signatures[n.Type] = true
			case *ast.FuncType:
				return signatures[n]
			case *ast.TypeSwitchStmt:
				// The type checker has no single object for v in "switch v := x.(type)".
				if assign, ok := n.Assign.(*ast.AssignStmt); ok {
					if ident, ok := assign.Lhs[0].(*ast.Ident); ok {
						check(ident)
					}
				}
			case *ast.Ident:
				if isLocal(pass.TypesInfo.Defs[n], pass.Pkg.Scope()) {
					check(n)
				}
			}
			return true
		})
	}
	return nil, nil
}

// isLocal reports whether obj is declared in a function. Fields and methods
// have no parent scope, and labels have their own name space.
func isLocal(obj types.Object, pkgScope *types.Scope) bool {
	if obj == nil || obj.Parent() == nil || obj.Parent() == pkgScope {
		return false
	}
	switch obj.(type) {
	case *types.PkgName, *types.Label:
		return false
	}
	return true
}

// lookup returns the import or the package scope identifier of the name.
// Functions are not reported.
func lookup(pkgScope, fileScope *types.Scope, name string) types.Object {
	if obj, ok := fileScope.Lookup(name).(*types.PkgName); ok {
		return obj
	}
	switch obj := pkgScope.Lookup(name).(type) {
	case nil, *types.Func:
		return nil
	default:
		return obj
	}
}
