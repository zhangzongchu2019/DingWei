package ledger_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
)

// parsePackage 读本包的非测试源文件，并**做一次真正的类型检查**。
func parsePackage(t *testing.T) (*token.FileSet, []*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, n, nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("解析 %s: %v", n, err)
		}
		files = append(files, f)
	}
	if len(files) < 3 {
		t.Fatalf("前提不成立: 只解析到 %d 个源文件，扫描范围不对", len(files))
	}
	info := &types.Info{
		Uses:       map[*ast.Ident]types.Object{},
		Defs:       map[*ast.Ident]types.Object{},
		Types:      map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{
		Importer: importer.ForCompiler(fset, "source", nil),
		Error:    func(error) {},
	}
	if _, err := conf.Check("ledger", fset, files, info); err != nil {
		t.Fatalf("类型检查失败: %v", err)
	}
	if len(info.Uses) == 0 {
		t.Fatal("前提不成立: 类型检查没有解出任何引用，判定不可用")
	}
	return fset, files, info
}

// callKind 按**类型对象**判一次调用是哪一种。
type callKind int

const (
	callBuiltin    callKind = iota // 真正的内建（len、append……）
	callConversion                 // 类型转换（含用户自定义类型）
	callFunc                       // 具名函数或方法
	callValue                      // 函数值、别名、形参
	callUnknown                    // 解不出来
)

func classifyCall(info *types.Info, id *ast.Ident) callKind {
	obj := info.Uses[id]
	switch obj.(type) {
	case nil:
		return callUnknown
	case *types.Builtin:
		return callBuiltin
	case *types.TypeName:
		return callConversion
	case *types.Func:
		return callFunc
	case *types.Var:
		return callValue
	}
	return callUnknown
}

// takesQueryer 报这个函数是不是「只接查询面」的那一族。
func takesQueryer(fn *ast.FuncDecl) bool {
	if fn.Type.Params == nil {
		return false
	}
	for _, p := range fn.Type.Params.List {
		sel, ok := p.Type.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		pkg, ok := sel.X.(*ast.Ident)
		if ok && pkg.Name == "store" && sel.Sel.Name == "Queryer" {
			return true
		}
	}
	return false
}

// receiverName 取方法的接收者名（没有就返回空串）。
func receiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return ""
	}
	return fn.Recv.List[0].Names[0].Name
}

// ledgerCalls 列出 body 里所有「在账本接收者身上取的字段或方法名」。
func ledgerCalls(body ast.Node, recvs map[string]bool) []string {
	var out []string
	ast.Inspect(body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || !recvs[id.Name] {
			return true
		}
		out = append(out, sel.Sel.Name)
		return true
	})
	return out
}

// ledgerParamNames 列出一个函数签名里**类型是 *Ledger** 的那些形参名。
func ledgerParamNames(fn *ast.FuncDecl) map[string]bool {
	out := map[string]bool{}
	add := func(fl *ast.FieldList) {
		if fl == nil {
			return
		}
		for _, f := range fl.List {
			star, ok := f.Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			id, ok := star.X.(*ast.Ident)
			if !ok || id.Name != "Ledger" {
				continue
			}
			for _, n := range f.Names {
				out[n.Name] = true
			}
		}
	}
	add(fn.Recv)
	add(fn.Type.Params)
	return out
}

// funcValueAliases 列出 body 里「把一个包级函数赋给局部变量」的那些别名。
func funcValueAliases(body ast.Node, decls map[string]*ast.FuncDecl) map[string]string {
	out := map[string]string{}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return true
		}
		for i := range assign.Lhs {
			lhs, ok := assign.Lhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			rhs, ok := assign.Rhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			if _, known := decls[rhs.Name]; known {
				out[lhs.Name] = rhs.Name
			}
		}
		return true
	})
	return out
}

// localFuncLits 列出 body 里赋给局部变量的那些函数字面量。
func localFuncLits(body ast.Node) []*ast.FuncLit {
	var out []*ast.FuncLit
	ast.Inspect(body, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.AssignStmt:
			for _, rhs := range v.Rhs {
				if lit, ok := rhs.(*ast.FuncLit); ok {
					out = append(out, lit)
				}
			}
		case *ast.ValueSpec:
			for _, val := range v.Values {
				if lit, ok := val.(*ast.FuncLit); ok {
					out = append(out, lit)
				}
			}
		}
		return true
	})
	return out
}

// TestR8_QueryerFamilyTakesOnlyTheQueryFace 核第一条：
// 「只接查询面」的那一族**不得**碰库句柄，也不得去调会自己开事务的公开面。
//
// 🔴 这就是一致快照的结构保证：判定与展示用到的每一处读都落在调用方给的那个
// 事务快照上。将来有人在这一族里新加一处事务外的读，这条会红。
func TestR8_QueryerFamilyTakesOnlyTheQueryFace(t *testing.T) {
	_, files, _ := parsePackage(t)
	checked := 0
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !takesQueryer(fn) {
				continue
			}
			recvs := ledgerParamNames(fn)
			if len(recvs) == 0 {
				continue
			}
			checked++
			for _, name := range ledgerCalls(fn.Body, recvs) {
				if name == "db" {
					t.Fatalf("[DW05-MUT-T-95] 目标断言失败: %s 只接查询面，"+
						"却碰了库句柄——那一处读落在**另一个**快照上，"+
						"一致快照就不成立了", fn.Name.Name)
				}
				exported := name[:1] == strings.ToUpper(name[:1])
				if exported && !strings.HasSuffix(name, "With") {
					t.Fatalf("[DW05-MUT-T-96] 目标断言失败: %s 在只读事务里调了公开面 %s——"+
						"常态池上限一条连接，这一下会自己等自己、拖到超时才死",
						fn.Name.Name, name)
				}
			}
		}
	}
	if checked < 5 {
		t.Fatalf("前提不成立: 只扫到 %d 个只接查询面的函数，扫描范围不对", checked)
	}
	t.Logf("扫过 %d 个只接查询面的函数，均未碰库句柄、未调自开事务的公开面", checked)
}

// methodDecls 按名字索引本包里的**方法与包级函数**。
func methodDecls(files []*ast.File) map[string]*ast.FuncDecl {
	out := map[string]*ast.FuncDecl{}
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			out[fn.Name.Name] = fn
		}
	}
	return out
}

// declsFromSource 按**与产品扫描完全相同的办法**建声明表。
func declsFromSource(t *testing.T, src string) (map[string]*ast.FuncDecl, *ast.FuncDecl, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "probe.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	// 探针也要**同样做类型检查**：判定靠的是类型对象，探针若只有 AST，
	// 测的就不是同一套判法。
	info := &types.Info{
		Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{},
	}
	conf := types.Config{Importer: importer.Default(), Error: func(error) {}}
	_, _ = conf.Check("probe", fset, []*ast.File{f}, info)
	decls := methodDecls([]*ast.File{f})
	entry := decls["entry"]
	if entry == nil || entry.Body == nil {
		t.Fatal("探针源码里没有带函数体的 entry")
	}
	return decls, entry, info
}

// plainCall 是一处「不带接收者」的调用。
type plainCall struct {
	name string
	kind callKind
}

// plainCalls 列出 body 里那些不带接收者的调用，并按**类型对象**标出种类。
func plainCalls(body ast.Node, info *types.Info) []plainCall {
	var out []plainCall
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok {
			return true
		}
		out = append(out, plainCall{name: id.Name, kind: classifyCall(info, id)})
		return true
	})
	return out
}

// reachableViolations 从 body 出发**传递地**走本包里的助手，报出所有违规。
func reachableViolations(decls map[string]*ast.FuncDecl, info *types.Info, body ast.Node, recv, from string) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(node ast.Node, recvs map[string]bool, path string)
	walk = func(node ast.Node, recvs map[string]bool, path string) {
		for _, lit := range localFuncLits(node) {
			walk(lit.Body, recvs, path+" → 局部函数值")
		}
		for _, name := range ledgerCalls(node, recvs) {
			if name == "db" {
				out = append(out, path+" → 碰了库句柄")
				continue
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			d, ok := decls[name]
			if !ok {
				continue // 本包之外：不展开，也不冒充查过
			}
			if d.Body == nil {
				out = append(out, path+" → 跟不下去的目标 "+name)
				continue
			}
			next := ledgerParamNames(d)
			if len(next) == 0 {
				next = recvs // 它身上没有 *Ledger 形参：沿用外面那组名字
			}
			walk(d.Body, next, path+" → "+name)
		}
		aliases := funcValueAliases(node, decls)
		for _, c := range plainCalls(node, info) {
			name := c.name
			if target, ok := aliases[name]; ok {
				name = target
			} else {
				switch c.kind {
				case callBuiltin:
					continue // 真正的内建：不是调用目标
				case callConversion:
					continue // 类型转换（含用户自定义类型）：实参已被递归过
				}
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			d, ok := decls[name]
			if !ok {
				if c.kind == callValue || c.kind == callUnknown {
					out = append(out, path+" → 表外目标（未解析，可能访问库）"+name)
				}
				continue
			}
			if d.Body == nil {
				out = append(out, path+" → 跟不下去的目标 "+name)
				continue
			}
			next := ledgerParamNames(d)
			if len(next) == 0 {
				next = recvs
			}
			walk(d.Body, next, path+" → "+name)
		}
	}
	walk(body, map[string]bool{recv: true}, from)
	return out
}

// TestR9_ReadTxClosureAndItsHelpersOnlyUseTheQueryer 核**传递可达**那一层：
// 只读事务的闭包、以及它经助手能走到的每一处，都只许经传入的查询面读库。
func TestR9_ReadTxClosureAndItsHelpersOnlyUseTheQueryer(t *testing.T) {
	_, files, info := parsePackage(t)
	decls := methodDecls(files)
	closures := 0
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			recv := receiverName(fn)
			if recv == "" {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "InReadTx" {
					return true
				}
				for _, arg := range call.Args {
					lit, ok := arg.(*ast.FuncLit)
					if !ok {
						continue
					}
					closures++
					bad := reachableViolations(decls, info, lit.Body, recv,
						fn.Name.Name+" 的只读事务闭包")
					if len(bad) > 0 {
						t.Fatalf("[DW05-MUT-T-98] 目标断言失败: 只读事务闭包经助手走到了"+
							"事务外的读写面: %v", bad)
					}
				}
				return true
			})
		}
	}
	if closures < 4 {
		t.Fatalf("前提不成立: 只扫到 %d 个只读事务闭包，扫描范围不对", closures)
	}
	t.Logf("传递地扫过 %d 个只读事务闭包及其可达助手，均只经传入的查询面读库", closures)
}

// TestR9_WriteTxClosureAndItsHelpersDoNotNestPublicFaces 把同一条覆盖到**写事务**。
func TestR9_WriteTxClosureAndItsHelpersDoNotNestPublicFaces(t *testing.T) {
	_, files, info := parsePackage(t)
	decls := methodDecls(files)
	closures := 0
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			recv := receiverName(fn)
			if recv == "" {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "InTx" {
					return true
				}
				for _, arg := range call.Args {
					lit, ok := arg.(*ast.FuncLit)
					if !ok {
						continue
					}
					closures++
					bad := reachableViolations(decls, info, lit.Body, recv,
						fn.Name.Name+" 的写事务闭包")
					if len(bad) > 0 {
						t.Fatalf("目标断言失败: 写事务闭包经助手走到了"+
							"会自己开事务的读写面: %v", bad)
					}
				}
				return true
			})
		}
	}
	if closures < 5 {
		t.Fatalf("前提不成立: 只扫到 %d 个写事务闭包，扫描范围不对", closures)
	}
	t.Logf("传递地扫过 %d 个写事务闭包及其可达助手，均未嵌套会自己开事务的面", closures)
}

// TestR8_ReadTxCallbacksOnlyDelegateToTheQueryerFamily 核第二条的另一半：
// 只读事务的回调里**只许**往「只接查询面」那一族委托。
//
// 🔴 回调里哪怕只调一个公开读面，也会在同一条常态连接上自己等自己。
func TestR8_ReadTxCallbacksOnlyDelegateToTheQueryerFamily(t *testing.T) {
	_, files, _ := parsePackage(t)
	callbacks := 0
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			recv := receiverName(fn)
			if recv == "" {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "InReadTx" {
					return true
				}
				for _, arg := range call.Args {
					lit, ok := arg.(*ast.FuncLit)
					if !ok {
						continue
					}
					callbacks++
					for _, name := range ledgerCalls(lit.Body, map[string]bool{recv: true}) {
						if name == "db" {
							t.Fatalf("[DW05-MUT-T-96b] 目标断言失败: %s 的只读事务回调里碰了库句柄",
								fn.Name.Name)
						}
						exported := name[:1] == strings.ToUpper(name[:1])
						if exported && !strings.HasSuffix(name, "With") {
							t.Fatalf("[DW05-MUT-T-96c] 目标断言失败: %s 的只读事务回调里调了公开面 %s——"+
								"常态池上限一条连接，这一下会自己等自己、拖到超时才死",
								fn.Name.Name, name)
						}
					}
				}
				return true
			})
		}
	}
	if callbacks < 4 {
		t.Fatalf("前提不成立: 只扫到 %d 个只读事务回调，扫描范围不对", callbacks)
	}
	t.Logf("扫过 %d 个只读事务回调，均只往只接查询面那一族委托", callbacks)
}

// TestR8_SnapshotEntriesOpenTheReadTransaction 核配套的那一半：
// 公开入口必须**开一个只读事务**再委托，否则「只接查询面」那一族就没人给它事务。
func TestR8_SnapshotEntriesOpenTheReadTransaction(t *testing.T) {
	_, files, _ := parsePackage(t)
	want := map[string]bool{
		"SnapshotOf": false, "Segment": false, "StateVersion": false,
		"Get": false, "HandoffReceiptOf": false, "EnqueueReceipts": false,
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if _, ok := want[fn.Name.Name]; !ok {
				continue
			}
			// 入口碰库句柄是对的——它要靠库句柄开那个只读事务。
			found := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "InReadTx" {
					found = true
				}
				return true
			})
			want[fn.Name.Name] = found
		}
	}
	for name, ok := range want {
		if !ok {
			t.Fatalf("[DW05-MUT-T-95b] 目标断言失败: 公开入口 %s 没有开只读事务——"+
				"它底下那几处读会各自落在不同的快照上", name)
		}
	}
}
