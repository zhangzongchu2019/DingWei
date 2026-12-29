// Command assertscan 用 **go/types** 核一处断言：它是不是一次真正的
// testing 失败调用，以及某个断言码是不是落在它的**消息实参**里。
//
//	· **同名局部对象**。一个恰好也叫 t 的局部变量，它的 Errorf 会被当成
//	  testing.T 的失败调用；
//	· **注释充当码**。按源码区间找字符串时，写在调用里的注释也算数。
//
// 现在按类型把接收者绑到 *testing.T／B／F 上，并且只在**消息实参**（而不是整段
// 源码区间）里找那个码；注释不在实参里，所以骗不过去。
//
// 明确不覆盖：跨包的断言助手（例如把 t 传进别的包再在那里 Fatalf）。
// 这一条是**明说的排除**，不是「说明里写一句就当查过」。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

var failCalls = map[string]bool{
	"Fatal": true, "Fatalf": true, "Error": true, "Errorf": true,
}

type hit struct {
	Line    int    `json:"line"`
	Call    string `json:"call"`
	Recv    string `json:"recv"`
	RecvTyp string `json:"recv_type"`
	HasCode bool   `json:"has_code"`
	EndLine int    `json:"end_line"`
}

type result struct {
	File     string `json:"file"`
	AtLine   []hit  `json:"at_line"`
	All      []hit  `json:"all"`
	WithCode []hit  `json:"with_code"`
	Typed    bool   `json:"typed"`
	Err      string `json:"err,omitempty"`
}

func main() {
	file := flag.String("file", "", "要核的 _test.go 文件")
	line := flag.Int("line", 0, "失败位置行")
	code := flag.String("code", "", "断言码")
	all := flag.Bool("all", false, "列出文件里**全部**失败调用（不限行号）")
	flag.Parse()

	out := result{File: *file}
	if *file == "" {
		out.Err = "没有给 -file"
		emit(out, 2)
	}
	fset := token.NewFileSet()
	dir := filepath.Dir(*file)
	entries, err := os.ReadDir(dir)
	if err != nil {
		out.Err = fmt.Sprintf("读目录失败: %v", err)
		emit(out, 2)
	}
	// 同一个测试包里的全部文件一起解析：类型要看得见同包的助手与变量。
	var files []*ast.File
	var target *ast.File
	pkgName := ""
	first, _ := parser.ParseFile(fset, *file, nil, parser.ParseComments)
	if first != nil {
		pkgName = first.Name.Name
	}
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") {
			continue
		}
		path := filepath.Join(dir, n)
		f, perr := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if perr != nil || f.Name.Name != pkgName {
			continue
		}
		files = append(files, f)
		if path == *file {
			target = f
		}
	}
	if target == nil {
		out.Err = "目标文件不在这个包里"
		emit(out, 2)
	}

	// 类型检查。依赖按源码装载；装不全时 info.Types 仍会尽力填，
	// 但我们**只在真的拿到接收者类型时**才认一次失败调用。
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Uses:       map[*ast.Ident]types.Object{},
	}
	conf := types.Config{
		Importer:                 importer.ForCompiler(fset, "source", nil),
		IgnoreFuncBodies:         false,
		DisableUnusedImportCheck: true,
		Error:                    func(error) {},
	}
	_, _ = conf.Check(pkgName, fset, files, info)

	isTestingRecv := func(sel *ast.SelectorExpr) (string, bool) {
		tv, ok := info.Types[sel.X]
		if !ok || tv.Type == nil {
			return "", false
		}
		typ := tv.Type.String()
		// 形如 *testing.T／*testing.B／*testing.F
		for _, want := range []string{"*testing.T", "*testing.B", "*testing.F"} {
			if typ == want {
				return typ, true
			}
		}
		return typ, false
	}

	// msgArgContains 只在**消息实参**里找那个码。
	msgArgContains := func(call *ast.CallExpr) bool {
		if *code == "" || len(call.Args) == 0 {
			return false
		}
		for _, arg := range call.Args {
			lit, ok := arg.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			if strings.Contains(lit.Value, *code) {
				return true
			}
		}
		// 允许「字面量 + 字面量」这种拼接。
		for _, arg := range call.Args {
			bin, ok := arg.(*ast.BinaryExpr)
			if !ok {
				continue
			}
			found := false
			ast.Inspect(bin, func(n ast.Node) bool {
				if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING &&
					strings.Contains(lit.Value, *code) {
					found = true
				}
				return true
			})
			if found {
				return true
			}
		}
		return false
	}

	typedAny := false
	ast.Inspect(target, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !failCalls[sel.Sel.Name] {
			return true
		}
		typ, isT := isTestingRecv(sel)
		if typ != "" {
			typedAny = true
		}
		if !isT {
			return true
		}
		recvName := ""
		if id, ok := sel.X.(*ast.Ident); ok {
			recvName = id.Name
		}
		// 🔴 按**调用的行区间**判，不按某一行判：Go 报的那个行号落在调用
		// 开头还是结尾与版本有关，而一次跨行的 Fatalf 两头都算它。
		lo := fset.Position(call.Pos()).Line
		hi := fset.Position(call.End()).Line
		h := hit{Line: lo, Call: sel.Sel.Name, Recv: recvName,
			RecvTyp: typ, HasCode: msgArgContains(call), EndLine: hi}
		if *line > 0 && *line >= lo && *line <= hi {
			out.AtLine = append(out.AtLine, h)
		}
		if h.HasCode {
			out.WithCode = append(out.WithCode, h)
		}
		if *all {
			out.All = append(out.All, h)
		}
		return true
	})
	out.Typed = typedAny
	if !typedAny {
		// 🔴 一个类型都没解出来：说明类型检查没起作用。宁可**明确报不可用**，
		// 也不要退回 AST 猜——那正是被骗的那条路。
		out.Err = "类型检查没有解出任何接收者类型，判定不可用"
		emit(out, 3)
	}
	emit(out, 0)
}

func emit(r result, code int) {
	b, _ := json.Marshal(r)
	fmt.Println(string(b))
	os.Exit(code)
}
