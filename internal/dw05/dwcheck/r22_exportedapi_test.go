package dwcheck_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// —— 导出面有没有悄悄长出东西：按**已审导出 API 的差异**核 ——
//
// 它与那道命名闸是两件事，别混：命名闸管「名字里写着 ForTest 的口子」，
// 这一道管「导出面整体有没有变」。新增导出符号**不是错**——但必须是**有意**的：
// 要么改实现、要么更新清单，不许悄悄长出来。
//
// 清单更新方式：把 updateEnv 那个变量置成 1 跑一次 `go test ./internal/dw05/dwcheck/
// -run TestR22`（变量名见下面 updateEnv 那一行常量；这份文件里**只有那一行**允许
// 出现它的字面名字，别处写出来都会被 TestR22_UpdateHatchIsNotWiredAnywhere 判红）。

// exportedAPI 列出一棵树下**非测试源码**里的导出符号，按「包目录: 种类 名字」排好。
func exportedAPI(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") ||
			strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		pkgDir := filepath.ToSlash(filepath.Dir(path))
		add := func(kind, name string) {
			if ast.IsExported(name) {
				out = append(out, pkgDir+": "+kind+" "+name)
			}
		}
		for _, decl := range f.Decls {
			switch dd := decl.(type) {
			case *ast.FuncDecl:
				if dd.Recv == nil || len(dd.Recv.List) == 0 {
					add("func", dd.Name.Name)
					continue
				}
				recv := ""
				switch rt := dd.Recv.List[0].Type.(type) {
				case *ast.StarExpr:
					if id, ok := rt.X.(*ast.Ident); ok {
						recv = "*" + id.Name
					}
				case *ast.Ident:
					recv = rt.Name
				case *ast.IndexExpr: // 泛型接收者
					if id, ok := rt.X.(*ast.Ident); ok {
						recv = id.Name
					}
				}
				add("method", "("+recv+") "+dd.Name.Name)
			case *ast.GenDecl:
				kind := map[token.Token]string{
					token.TYPE: "type", token.VAR: "var", token.CONST: "const",
				}[dd.Tok]
				if kind == "" {
					continue
				}
				for _, spec := range dd.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						add(kind, sp.Name.Name)
					case *ast.ValueSpec:
						for _, id := range sp.Names {
							add(kind, id.Name)
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历 %s: %v", root, err)
	}
	sort.Strings(out)
	return out
}

const exportedAPIGolden = "testdata/exported-api.txt"

// updateEnv 是更新已审清单的那个出口。它**不许**出现在任何会被自动执行的地方
// （门禁脚本、CI 工作流、Makefile、helper profile……），见
// TestR22_UpdateHatchIsNotWiredAnywhere。
const updateEnv = "DW05_UPDATE_EXPORTED_API"

// TestR22_ExportedAPISurfaceIsReviewed 核要害：
// 普通构建的导出面必须与**已审清单**逐行一致。
//
// 🔴 这一道逮的正是那道命名闸逮不住的那类：把 `randRead` 这种包私有接缝改成导出的
// `RandRead`——名字普通、命名闸不认，但导出面变了，这里会红。
func TestR22_ExportedAPISurfaceIsReviewed(t *testing.T) {
	got := exportedAPI(t, dw05Root)
	if os.Getenv(updateEnv) == "1" {
		if err := os.MkdirAll(filepath.Dir(exportedAPIGolden), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(exportedAPIGolden,
			[]byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("已审清单已按当前导出面重写（%d 个导出符号）——"+
			"这一路**故意判红**：请把清单的改动与代码一起提交进差异、交复核看见，"+
			"再以**不带 %s** 的方式复跑一次；门禁语境下置上这个变量只会得到红，"+
			"不会得到假绿", len(got), updateEnv)
	}
	raw, err := os.ReadFile(exportedAPIGolden)
	if err != nil {
		t.Fatalf("读已审清单失败（首次生成：把 %s 置成 1 跑一次）: %v", updateEnv, err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")

	inWant := map[string]bool{}
	for _, w := range want {
		inWant[w] = true
	}
	inGot := map[string]bool{}
	for _, g := range got {
		inGot[g] = true
	}
	var added, removed []string
	for _, g := range got {
		if !inWant[g] {
			added = append(added, g)
		}
	}
	for _, w := range want {
		if !inGot[w] {
			removed = append(removed, w)
		}
	}
	if len(added) > 0 || len(removed) > 0 {
		t.Fatalf("[DW05-MUT-T-R22S] 目标断言失败: 普通构建的导出面与已审清单对不上——"+
			"**新增** %v、**消失** %v。新增导出符号不是错，但必须是有意的："+
			"确认之后把 "+updateEnv+" 置成 1 跑一次以更新清单，"+
			"不许让接缝这类东西悄悄长成普通包的导出面", added, removed)
	}
}

// TestR22_UpdateHatchIsNotWiredAnywhere 核那个出口本身：
// 仓里**任何会被自动执行的地方**都不许碰那个更新出口（名字见 updateEnv）。
//
// 这一道是**静态**那一半：扫全仓非文档文件，谁要是往门禁脚本、CI 工作流、Makefile
// 或任何 helper profile 里塞一行 `export <更新出口>=1`，这里就红。
// 运行期那一半在上面那条判据里：更新那一路**永远判红**，拿不到假绿。
func TestR22_UpdateHatchIsNotWiredAnywhere(t *testing.T) {
	repoRoot := filepath.Join("..", "..", "..")
	constDecl := "const updateEnv = \"" + updateEnv + "\""

	var wired []string
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // 读不了的跳过，不让遍历本身把判据弄红
		}
		if d.IsDir() {
			switch d.Name() {
			// 🔴 跳过的目录照实列在这里、也写进边界：它们不会被自动执行，
			// 但这个排除面挡不住什么，要让人一眼看见、不必读代码才知道。
			case ".git", "node_modules", ".venv", "vendor", "testdata":
				return fs.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(repoRoot, path)
		if strings.HasSuffix(d.Name(), ".md") {
			return nil // 文档里提到这个名字是正常的（说明怎么用它就得写出来）
		}
		info, serr := d.Info()
		if serr != nil || info.Size() > 2<<20 {
			return nil
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil || !strings.Contains(string(raw), updateEnv) {
			return nil
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if !strings.Contains(line, updateEnv) {
				continue
			}
			if strings.TrimSpace(line) == constDecl {
				continue // 唯一豁免：那一行常量声明本身
			}
			wired = append(wired,
				rel+":"+itoaForTestFree(i+1)+": "+strings.TrimSpace(line))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历仓库: %v", err)
	}
	if len(wired) > 0 {
		t.Fatalf("[DW05-MUT-T-R23H] 目标断言失败: 有地方碰了更新出口 %s %v——"+
			"那等于给判据留了一条「自动改绿」的路：清单必须跟着代码一起进差异、"+
			"被复核看见才算有意。只有那一行常量声明本身是豁免的",
			updateEnv, wired)
	}

	// 顺带把「这一跑里它确为未置」固定成读数。
	if v, ok := os.LookupEnv(updateEnv); ok {
		t.Fatalf("[DW05-MUT-T-R23Hv] 目标断言失败: 这一跑的环境里 %s 被置成了 %q——"+
			"门禁语境下不许置它", updateEnv, v)
	}
}

// itoaForTestFree 是个最小的整数转字符串，免得为了一行号去引 strconv。
func itoaForTestFree(v int) string {
	if v == 0 {
		return "0"
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	return string(b)
}
