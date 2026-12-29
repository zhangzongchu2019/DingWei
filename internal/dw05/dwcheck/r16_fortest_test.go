package dwcheck_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// **它是什么**：对**非测试源码里导出符号的名字**做的一道命名与形状约定检查。
// 形状上覆盖函数、方法、类型、变量、常量、结构体字段、接口方法，并**递归进嵌套的
// 匿名结构体／接口与括号类型**。
//
// **它不是什么**：它**不是**「普通构建的导出能力隔离」——别这么写、也别这么引用。

// forTestName 判一个名字是不是读数专用的那种命名。
func forTestName(sym string) bool {
	if !ast.IsExported(sym) {
		return false
	}
	return strings.Contains(sym, "ForTest") || strings.Contains(sym, "ForTesting")
}

// exportedForTestSymbols 扫一棵树下**非测试**源码里的导出符号，挑出名字里带
// ForTest／ForTesting 的那些。覆盖：函数、方法、类型、变量、常量、**结构体字段**、
// **接口方法**。
func exportedForTestSymbols(t *testing.T, root string) []string {
	t.Helper()
	var hits []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil // _test.go 只进测试构建，不在此列
		}
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return perr
		}
		rel, _ := filepath.Rel(root, path)
		record := func(kind, sym string) {
			if forTestName(sym) {
				hits = append(hits, rel+":"+kind+" "+sym)
			}
		}
		for _, decl := range f.Decls {
			switch dd := decl.(type) {
			case *ast.FuncDecl:
				record("func", dd.Name.Name)
			case *ast.GenDecl:
				for _, spec := range dd.Specs {
					switch sp := spec.(type) {
					case *ast.TypeSpec:
						record("type", sp.Name.Name)
						recordNestedNames(sp.Type, record)
					case *ast.ValueSpec:
						for _, id := range sp.Names {
							record("value", id.Name)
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
	return hits
}

// recordNestedNames 递归遍历一个类型表达式，把其中**所有**结构体字段名与接口方法名
// 都交给 record——包括嵌套的匿名结构体／接口、括号类型、指针、数组、切片、map、
// 通道与函数签名里的那些。
func recordNestedNames(expr ast.Expr, record func(kind, sym string)) {
	switch t := expr.(type) {
	case *ast.ParenExpr:
		recordNestedNames(t.X, record)
	case *ast.StarExpr:
		recordNestedNames(t.X, record)
	case *ast.ArrayType:
		recordNestedNames(t.Elt, record)
	case *ast.MapType:
		recordNestedNames(t.Key, record)
		recordNestedNames(t.Value, record)
	case *ast.ChanType:
		recordNestedNames(t.Value, record)
	case *ast.FuncType:
		for _, fl := range []*ast.FieldList{t.Params, t.Results} {
			if fl == nil {
				continue
			}
			for _, fld := range fl.List {
				recordNestedNames(fld.Type, record)
			}
		}
	case *ast.StructType:
		if t.Fields == nil {
			return
		}
		for _, fld := range t.Fields.List {
			for _, id := range fld.Names {
				record("field", id.Name)
			}
			recordNestedNames(fld.Type, record)
		}
	case *ast.InterfaceType:
		if t.Methods == nil {
			return
		}
		for _, m := range t.Methods.List {
			for _, id := range m.Names {
				record("iface-method", id.Name)
			}
			recordNestedNames(m.Type, record)
		}
	}
}

// dw05Root 是被扫的那棵树。
const dw05Root = ".."

// TestR16_NoForTestSymbolsInNormalBuild 核要害：
// 读数专用的口子必须只在**测试构建**里存在（`export_test.go`），
// 普通包里不许有这样的导出符号。
func TestR16_NoForTestSymbolsInNormalBuild(t *testing.T) {
	if hits := exportedForTestSymbols(t, dw05Root); len(hits) > 0 {
		t.Fatalf("[DW05-MUT-T-R16X] 目标断言失败: **普通构建**里有读数专用的导出符号"+
			" %v——这类口子要放进 export_test.go，否则谁都调得到", hits)
	}
}

// 🔴 「有目录压根没被扫到」是**真 bug**，不是约定问题：原先扫的是手写目录清单。
func TestR18_ForTestGateWalksEveryDirectoryAndShape(t *testing.T) {
	missedBefore := []string{"dwtest", "selfstated/display", "dwtime", "derived", "wire"}
	for _, sub := range missedBefore {
		t.Run("漏扫目录/"+sub, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, sub)
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			pkg := filepath.Base(sub)
			if err := os.WriteFile(filepath.Join(dir, "leak.go"), []byte(
				"package "+pkg+"\n\nfunc SeedForTest() {}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if hits := exportedForTestSymbols(t, root); len(hits) == 0 {
				t.Fatalf("[DW05-MUT-T-R18D] 目标断言失败: %s 这个目录没有被扫到——"+
					"手写目录清单漏掉的正是这一类", sub)
			}
		})
	}

	// 二、形状：结构体字段与接口方法。
	shapes := map[string]string{
		"结构体字段": "package shape\n\ntype Node struct {\n\tRegisterForTest func()\n}\n",
		"接口方法":  "package shape\n\ntype Writer interface {\n\tSeedForTesting() error\n}\n",
		"导出变量":  "package shape\n\nvar HookForTest func()\n",
		"导出类型":  "package shape\n\ntype SeederForTest struct{}\n",
		"嵌套匿名结构体": "package shape\n\ntype Node struct {\n" +
			"\tInner struct {\n\t\tSeedForTest func()\n\t}\n}\n",
		"括号类型里的字段": "package shape\n\ntype Node (struct {\n" +
			"\tRegisterForTesting func()\n})\n",
	}
	for name, src := range shapes {
		t.Run("形状/"+name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "shape.go"), []byte(src),
				0o600); err != nil {
				t.Fatal(err)
			}
			hits := exportedForTestSymbols(t, root)
			if len(hits) == 0 {
				t.Fatalf("[DW05-MUT-T-R18S2] 目标断言失败: %s 这种形状没被扫到——"+
					"只扫函数与方法时，换个形状就绕过去了", name)
			}
		})
	}

	// 三、`_test.go` 里的同名符号**不该**命中（那只进测试构建）。
	t.Run("测试文件里的不算违例", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "ok_test.go"), []byte(
			"package ok\n\nfunc SeedForTest() {}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if hits := exportedForTestSymbols(t, root); len(hits) != 0 {
			t.Fatalf("目标断言失败: _test.go 里的符号不该算违例: %v", hits)
		}
	})

	// 四、照实记下这道闸**挡不住**的那一类：改个普通名字就绕过去。
	// 这不是 bug，是这道闸的形状——写成读数，免得把它当成能力保证。
	t.Run("改名即绕过（已知边界、不是缺陷）", func(t *testing.T) {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "renamed.go"), []byte(
			"package renamed\n\n// 同一个能力，换个普通名字。\n"+
				"func SeedLocalDevice() {}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if hits := exportedForTestSymbols(t, root); len(hits) != 0 {
			t.Fatalf("前提不成立: 这道闸按名字判，改名之后本就不该命中: %v", hits)
		}
		// 结论照实写：要挡这一类，得核**已审导出 API 的差异**，不能指望名字。
	})
}
