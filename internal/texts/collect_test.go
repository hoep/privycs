package texts

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The texts of the source that can reach a person: messages of API answers and
// notifications, and errors that are more than "failed to ...: <cause>".

var (
	verb       = regexp.MustCompile(`%(?:%|[-+# 0]*[0-9]*(?:\.[0-9]+)?[a-zA-Z])`)
	wrapping   = regexp.MustCompile(`(?s)^[^%]*:? ?%[wv]$|^[a-z].*: ?%[wvs](\nOutput: %[vs])?$|^%w after|^(failed|could not|cannot|unable) [^%]*%w`)
	answers    = regexp.MustCompile(`(?i)(send|write|respond|json).*error|error.*response`)
	noticeCall = regexp.MustCompile(`^(recordAccountNotice|CreateSecurityEvent|Record[A-Z][A-Za-z]+|t)$`)
	textFields = regexp.MustCompile(`^(Title|Message|Subject|error|message|warning|reason|details|detail|hint|note)$`)
	textNames  = regexp.MustCompile(`^(title|message|msg|reason|warning|hint)$`)
	textLists  = regexp.MustCompile(`(?i)(err|warn|suggest|issue|reason|problem)[a-z]*$`)
	// Functions that hand a message on.
	messageCall = regexp.MustCompile(`(?i)^((send|respond|(create|write)\w*response|finish|complete|fail|handleretryfailure|markfailed|rollbackfailed|restorea$|sendposture|broadcastsuricata|crowdsecserviceaction|deleteblockedby|logdeployment|logactivity|logevent)\w*|update\w*(status|progress)|setoperationcompleted|badservice|inrange|zeroorrange|validateintrange|routinginputerrorf|queryescape)$`)
	sentence    = regexp.MustCompile(`^[^\n<{]*[A-Za-z]{2,}[^\n<{]* [^\n<{]*[A-Za-z]{2,}[^\n<{]* [^\n<{]*$`)
	technical   = regexp.MustCompile(`\$%d|\$\d|'%s'$|^ *(SELECT|UPDATE|INSERT|DELETE|ALTER|CREATE|DROP|REINDEX|WITH|WHERE|AND|OR|LEFT|INNER|JOIN|ORDER|LIMIT|OFFSET|REPLACE|COALESCE|CASE|sudo|echo|set -|ip |iptables|ip6tables|systemctl|wg|awg|host=|Post|proxy_|allow|deny|add_header|ListenPort|date_trunc|umask)\b|INTERVAL|::|LIKE|%%i|^[-/#\[@]|2006|→| FORWARD |^user:|^host=|^lower\(|^\\copy|^v%s build|^fwmark|the route assignment$|https?://|2>|%s @|^ `)
	letters     = regexp.MustCompile(`[A-Za-z]`)
	noPeople    = regexp.MustCompile(`/(test|test_helpers|testutil|texts|logger|replayguard)/|/(twin_autosync|table_selector|auto_update_worker|trigger_aggregation)\w*\.go$`)
)

// key turns a format string into the key of its translation.
func key(format string) string {
	n := -1
	return verb.ReplaceAllStringFunc(format, func(v string) string {
		if v == "%%" {
			return "%"
		}
		n++
		return "{" + strconv.Itoa(n) + "}"
	})
}

// literal returns the text of an expression; a value in it becomes %v.
func literal(e ast.Expr) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, err := strconv.Unquote(x.Value)
			return s, err == nil
		}
	case *ast.ParenExpr:
		return literal(x.X)
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			a, okA := literal(x.X)
			b, okB := literal(x.Y)
			if !okA {
				a = "%v"
			}
			if !okB {
				b = "%v"
			}
			return a + b, okA || okB
		}
	case *ast.CallExpr:
		if f, ok := x.Fun.(*ast.SelectorExpr); ok && f.Sel.Name == "Sprintf" && len(x.Args) > 0 {
			return literal(x.Args[0])
		}
	}
	return "", false
}

func calledName(call *ast.CallExpr) (pkg, name string) {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return "", f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok {
			pkg = x.Name
		}
		return pkg, f.Sel.Name
	}
	return "", ""
}

func lastName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	case *ast.BasicLit:
		s, _ := strconv.Unquote(x.Value)
		return s
	}
	return ""
}

// isSentence tells a message from a query or a command.
func isSentence(s string) bool {
	return sentence.MatchString(s) && !technical.MatchString(s)
}

// label is what an e-mail makes of the name of a detail (prettifyMetadataKey).
func label(name string) string {
	parts := strings.Split(name, "_")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// collect returns every text with the place it was found first.
func collect(t *testing.T, root string) map[string]string {
	found := map[string]string{}
	for _, w := range words {
		found[w] = "words"
	}
	for _, dir := range []string{"cmd/gateway", "internal", "pkg"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || noPeople.MatchString(filepath.ToSlash(path)) {
				return err
			}
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, path, nil, 0)
			if err != nil {
				return err
			}
			add := func(e ast.Expr) {
				s, ok := literal(e)
				var answer struct{ Error, Message string }
				if json.Unmarshal([]byte(s), &answer) == nil && answer.Error+answer.Message != "" {
					s = answer.Error
					if s == "" {
						s = answer.Message
					}
				}
				// One word is a code for programs.
				if !ok || !strings.Contains(strings.TrimSpace(s), " ") {
					return
				}
				k := key(s)
				if len(letters.FindAllString(place.ReplaceAllString(k, ""), -1)) < 4 {
					return
				}
				if _, known := found[k]; !known {
					found[k] = filepath.Base(path) + ":" + strconv.Itoa(files.Position(e.Pos()).Line)
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					pkg, name := calledName(x)
					switch {
					case pkg == "logger" || pkg == "log":
						return false
					case len(x.Args) == 0:
					case name == "Sprintf":
						if s, ok := literal(x.Args[0]); ok && isSentence(s) {
							add(x.Args[0])
						}
					case pkg == "errors" && name == "New", pkg == "fmt" && name == "Errorf":
						if s, ok := literal(x.Args[0]); ok && !wrapping.MatchString(s) {
							add(x.Args[0])
						}
					case pkg == "http" && name == "Error", answers.MatchString(name), noticeCall.MatchString(name), messageCall.MatchString(name):
						for _, arg := range x.Args {
							add(arg)
						}
					case name == "append" && textLists.MatchString(lastName(x.Args[0])):
						for _, arg := range x.Args[1:] {
							add(arg)
						}
					}
				case *ast.KeyValueExpr:
					// The names of details in an e-mail.
					if list, ok := x.Value.(*ast.CompositeLit); ok && lastName(x.Key) == "Metadata" {
						for _, entry := range list.Elts {
							if kv, ok := entry.(*ast.KeyValueExpr); ok {
								found[label(lastName(kv.Key))] = filepath.Base(path)
							}
						}
					}
					if textFields.MatchString(lastName(x.Key)) {
						add(x.Value)
					}
				case *ast.ReturnStmt:
					for _, result := range x.Results {
						if s, ok := literal(result); ok && isSentence(s) {
							add(result)
						}
					}
				case *ast.AssignStmt:
					for i, to := range x.Lhs {
						if i < len(x.Rhs) && textNames.MatchString(lastName(to)) {
							add(x.Rhs[i])
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return found
}
