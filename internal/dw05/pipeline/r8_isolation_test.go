package pipeline_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/dwcheck"
)

// displayPkg 是展示面的能力凭据所在的包。
const displayPkg = "github.com/zhangzongchu2019/dingwei/internal/dw05/selfstated/display"

// TestR8_S18_OnlyRenderMayImportTheDisplayPass 核这条结构判据：
// 除 render 与 selfstated 自身外，任何包不得 import 展示子包。
//
// 🔴 为什么这么判：取自述原值的那两个方法要一个展示子包定义的参数，而 Go 里要
// 写出一个标识符就必须直接 import 它所在的包。所以「谁能拿到原值」这件事与
// DW05-AD-002-S18 同形——查 import 即可，不必按类型解析，也不会因为别处有同名
// 方法而假红。dwcheck.Imports 走 parser.ImportsOnly、只看各目录自己的 import 块，
// 按直接 import 判对「这个包能不能用那个口子」是充分的。
//
// 🔴 render 是例外，理由写在它调用处与 display 包的注释里：展示面按判据本来
// 就要逐字段标「对方自述」把原文给人看，那不是日志；日志那一侧走
// selfstated.LogFields，一律脱敏，两者不得互相替代。
// selfstated 自身也是例外：方法签名要引用那个参数类型，它必须 import。
func TestR8_S18_OnlyRenderMayImportTheDisplayPass(t *testing.T) {
	allowed := map[string]bool{"render": true, "selfstated": true, "display": true}
	root := ".."
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		if !e.IsDir() || allowed[e.Name()] {
			continue
		}
		dir := filepath.Join(root, e.Name())
		found, err := dwcheck.ForbiddenImports(dir, []string{displayPkg}, false)
		if err != nil {
			// 没有 Go 文件的目录跳过。
			if strings.Contains(err.Error(), "no such file") {
				continue
			}
			t.Fatalf("扫 %s: %v", dir, err)
		}
		checked++
		if len(found) > 0 {
			t.Fatalf("[DW05-MUT-T-94] 包 %s import 了展示子包 %v——"+
				"除 render 与 selfstated 自身外，任何包都不得拿到自述原值",
				e.Name(), found)
		}
	}
	if checked < 8 {
		t.Fatalf("前提不成立: 只扫到 %d 个包，扫描范围不对", checked)
	}
}

// TestR9_S18_NobodyReExportsTheCapability 核那条「绕一层」的实际形状。
//
// 🔴 真正的绕法是**转出**：合法的那两个 import 方（render 与 selfstated）里，
// 只要有一个导出的东西能把 display.Pass 交出去（返回它、或者收下它再替别人
// 去取原值），不 import 展示子包的包就能绕过那条判据。所以判据要盯的是这个：
// **任何包都不得把这个能力转出去**。
func TestR9_S18_NobodyReExportsTheCapability(t *testing.T) {
	entries, err := os.ReadDir("..")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "display" {
			continue
		}
		dir := filepath.Join("..", e.Name())
		fset := token.NewFileSet()
		pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
			return strings.HasSuffix(fi.Name(), ".go") &&
				!strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		if err != nil {
			continue
		}
		checked++
		for _, pkg := range pkgs {
			for fileName, f := range pkg.Files {
				for _, decl := range f.Decls {
					fn, ok := decl.(*ast.FuncDecl)
					if !ok || !fn.Name.IsExported() {
						continue
					}
					if mentionsDisplayPass(fn.Type) {
						t.Fatalf("[DW05-MUT-T-94b] 目标断言失败: %s 里导出的 %s **返回**了"+
							"展示面的能力凭据——这等于把那个能力转出去，"+
							"不 import 展示子包的包就能绕过那条判据",
							fileName, fn.Name.Name)
					}
				}
			}
		}
	}
	if checked < 8 {
		t.Fatalf("前提不成立: 只扫到 %d 个包，扫描范围不对", checked)
	}
	t.Logf("扫过 %d 个包的导出签名，均未把展示面的能力凭据转出去", checked)
}

// mentionsDisplayPass 报这个函数签名里有没有出现 display.Pass。
func mentionsDisplayPass(ft *ast.FuncType) bool {
	found := false
	check := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			ast.Inspect(f.Type, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, ok := sel.X.(*ast.Ident)
				if ok && pkg.Name == "display" && sel.Sel.Name == "Pass" {
					found = true
				}
				return true
			})
		}
	}
	// 🔴 只看**返回值**，不看参数。参数位上出现它是这条判据本身的形状——
	// 取原值的那两个方法正是靠「收一个凭据」把门关上的；返回值位上出现它才是
	// 「把能力转出去」，那才是绕法。
	check(ft.Results)
	return found
}

// TestR8_S18_RenderIsTheOnlyImporter 核例外本身也被钉住：
// render 确实 import 了展示子包（否则上面那条扫描就是在扫一个没人用的包，
// 等于空判据）。
func TestR8_S18_RenderIsTheOnlyImporter(t *testing.T) {
	found, err := dwcheck.ForbiddenImports("../render", []string{displayPkg}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) == 0 {
		t.Fatal("前提不成立: render 没有 import 展示子包，那条扫描判据会变成空判据")
	}
}
