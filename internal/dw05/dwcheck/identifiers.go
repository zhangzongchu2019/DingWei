package dwcheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
)

// ScanIdentifiers 扫一个包里**代码**里出现的标识符与字符串字面量，
// 命中 forbidden（大小写不敏感的子串匹配）即返回。
//
// 🔴 与 ScanWords 的区别，也是它存在的理由：本函数**不看注释**。
// 「投递路径里不存在读取 answered 的分支」这条判据（DW05-DL-001-S04）要查的是
// 代码，而写明「本包 MUST NOT 读 answered」的那句注释本身必然含这个词——
// 用词面扫描会把判据自己的说明判成违例，于是只能靠放宽豁免，判据就空了。
func ScanIdentifiers(dir string, forbidden []string, includeTests bool) ([]Hit, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		if !strings.HasSuffix(fi.Name(), ".go") {
			return false
		}
		if includeTests {
			return true
		}
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0) // 不带 ParseComments：注释压根不进 AST
	if err != nil {
		return nil, err
	}
	lowered := make([]string, len(forbidden))
	for i, w := range forbidden {
		lowered[i] = strings.ToLower(w)
	}
	var hits []Hit
	record := func(pos token.Pos, text string) {
		low := strings.ToLower(text)
		for i, w := range lowered {
			if strings.Contains(low, w) {
				p := fset.Position(pos)
				hits = append(hits, Hit{
					File: p.Filename, Line: p.Line,
					Word: forbidden[i], Excerpt: text,
				})
			}
		}
	}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.Ident:
					record(node.Pos(), node.Name)
				case *ast.BasicLit:
					if node.Kind == token.STRING {
						record(node.Pos(), node.Value)
					}
				case *ast.SelectorExpr:
					record(node.Sel.Pos(), node.Sel.Name)
				}
				return true
			})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].File != hits[j].File {
			return hits[i].File < hits[j].File
		}
		return hits[i].Line < hits[j].Line
	})
	return hits, nil
}
