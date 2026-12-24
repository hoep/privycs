package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// rows.Next() returns false both at the end of a list and when the connection
// breaks in between. Every loop over it must be followed by a look at Err,
// otherwise half a list passes for the whole one.
func TestRowLoopsCheckErr(t *testing.T) {
	for _, dir := range []string{".", "../../internal/gateway/repository", "../../internal/gateway/services"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, dir+"/"+e.Name(), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, pos := range uncheckedRowLoops(file) {
				t.Errorf("%s: the loop ends without a check of Err()", fset.Position(pos))
			}
		}
	}
}

// uncheckedRowLoops returns the loops over X.Next() after which the function
// neither calls X.Err() nor hands X to logIncompleteRead before the next loop
// over a variable of the same name.
func uncheckedRowLoops(file *ast.File) []token.Pos {
	var open []token.Pos
	for _, decl := range file.Decls {
		pending := map[string]token.Pos{}
		ast.Inspect(decl, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ForStmt:
				if name := nextReceiver(x.Cond); name != "" {
					if pos, ok := pending[name]; ok {
						open = append(open, pos)
					}
					pending[name] = x.Pos()
				}
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Err" {
					if id, ok := sel.X.(*ast.Ident); ok {
						delete(pending, id.Name)
					}
				}
				if fn, ok := x.Fun.(*ast.Ident); ok && fn.Name == "logIncompleteRead" {
					for _, arg := range x.Args {
						if id, ok := arg.(*ast.Ident); ok {
							delete(pending, id.Name)
						}
					}
				}
			}
			return true
		})
		for _, pos := range pending {
			open = append(open, pos)
		}
	}
	return open
}

func nextReceiver(cond ast.Expr) string {
	call, ok := cond.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Next" {
		return ""
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return ""
	}
	return id.Name
}

func TestUncheckedRowLoopsFindsTheGap(t *testing.T) {
	src := `package p
func a() { for rows.Next() {} }
func b() { for rows.Next() {}; _ = rows.Err() }
func c() { for rows.Next() {}; for rows.Next() {}; _ = rows.Err() }
func d() { for r.Next() {}; logIncompleteRead("x", r, nil) }`
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(uncheckedRowLoops(file)); got != 2 {
		t.Fatalf("found %d unchecked loops, want 2", got)
	}
}

// A connection that breaks after the first interface must not turn into "this
// port is free" or "this subnet is free".
func TestBrokenListIsNotAnAnswer(t *testing.T) {
	broken := errors.New("connection reset")
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").WillReturnRows(
		sqlmock.NewRows([]string{"address"}).AddRow("10.1.0.1/24").AddRow("10.0.0.1/24").RowError(1, broken))
	err := gw.checkSubnetAgainstWireguard(t.Context(), "agent-1", "openvpn", 0, "10.0.0.0/24")
	if !errors.Is(err, broken) {
		t.Fatalf("want the read error, got %v", err)
	}
}
