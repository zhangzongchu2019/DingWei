// Package dwcheck 是把几条「反面判据」做成可执行核验的小工具。
//
// 反面判据指的是「某处 MUST NOT 出现某东西」这一类。它们写在文档里没有约束力，
// 所以本包提供三种机器可查的形态：
//
//	ScanWords   词面扫描：某些目录里不许出现某些词（带豁免 glob）
//	Imports     依赖扫描：某个包不许 import 某些包
//	Missing     清单核对：某份输入清单里不许出现某些字段
//
// 对应的判据：
package dwcheck

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Hit 是一次命中。
type Hit struct {
	File    string
	Line    int
	Word    string
	Excerpt string
}

func (h Hit) String() string {
	return fmt.Sprintf("%s:%d: 命中 %q —— %s", h.File, h.Line, h.Word, h.Excerpt)
}

// ScanWords 在 roots 下的 .go 文件里扫 words（大小写不敏感）。
//
// allowGlobs 命中的文件整份豁免（渲染／展示面用）。glob 按仓根相对路径匹配。
//
// ⚠️ 能力边界，写明不假装：这是**词面**扫描，拦得住「有人顺手在判定路径里写
// 了这个词」，拦不住「换个名字做同一件事」。结构保证（判定包不 import 那个
// 类型）与行为对照才是主证据，本扫描只是第三道。
func ScanWords(roots []string, words []string, allowGlobs []string) ([]Hit, error) {
	var hits []Hit
	lowered := make([]string, len(words))
	for i, w := range words {
		lowered[i] = strings.ToLower(w)
	}
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			for _, g := range allowGlobs {
				ok, mErr := filepath.Match(g, path)
				if mErr != nil {
					return mErr
				}
				if ok {
					return nil
				}
				// 也允许按文件名匹配，便于写 "*_render.go" 这种 glob。
				ok, mErr = filepath.Match(g, filepath.Base(path))
				if mErr != nil {
					return mErr
				}
				if ok {
					return nil
				}
			}
			data, rErr := os.ReadFile(path)
			if rErr != nil {
				return rErr
			}
			for i, line := range strings.Split(string(data), "\n") {
				low := strings.ToLower(line)
				for j, w := range lowered {
					if strings.Contains(low, w) {
						hits = append(hits, Hit{
							File: path, Line: i + 1, Word: words[j],
							Excerpt: strings.TrimSpace(line),
						})
					}
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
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

// Imports 返回 dir 下那个包 import 的全部包路径（含测试文件的，便于查夹具）。
func Imports(dir string, includeTests bool) ([]string, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		if includeTests {
			return strings.HasSuffix(fi.Name(), ".go")
		}
		return strings.HasSuffix(fi.Name(), ".go") &&
			!strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, imp := range f.Imports {
				p, uErr := strconv.Unquote(imp.Path.Value)
				if uErr != nil {
					return nil, uErr
				}
				seen[p] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

// ForbiddenImports 报 dir 下那个包有没有 import forbidden 里的任何一个。
func ForbiddenImports(dir string, forbidden []string, includeTests bool) ([]string, error) {
	imports, err := Imports(dir, includeTests)
	if err != nil {
		return nil, err
	}
	index := make(map[string]struct{}, len(imports))
	for _, p := range imports {
		index[p] = struct{}{}
	}
	var found []string
	for _, f := range forbidden {
		if _, ok := index[f]; ok {
			found = append(found, f)
		}
	}
	sort.Strings(found)
	return found, nil
}

// TransitiveImports 从 dir 出发，**传递地**收集它能走到的本仓包。
//
// 只跟着 modulePrefix 开头的包走（标准库与外部依赖不展开）；dirOf 负责把包路径
// 换算成可扫描的目录，返回空串表示跟不下去。
func TransitiveImports(dir, modulePrefix string, dirOf func(pkg string) string, includeTests bool) ([]string, error) {
	seen := map[string]bool{}
	var walk func(d string) error
	walk = func(d string) error {
		imports, err := Imports(d, includeTests)
		if err != nil {
			return err
		}
		for _, p := range imports {
			if seen[p] {
				continue
			}
			seen[p] = true
			if !strings.HasPrefix(p, modulePrefix) {
				continue
			}
			next := dirOf(p)
			if next == "" {
				continue
			}
			if err := walk(next); err != nil {
				// 跟不下去就停在这一层，不把扫描本身搞崩。
				continue
			}
		}
		return nil
	}
	if err := walk(dir); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

// Missing 报 forbidden 里有哪些字段出现在了 list 里。
//
// 用于「某份判定输入清单里不许出现某些字段」这类核对。
//
// 🔴 按**子串**匹配而不是整项相等：清单里写的是 `declared.intent` 这类带前缀
// 的形状，要求整项等于 `declared` 就等于什么都没查。
func Missing(list []string, forbidden []string) []string {
	lowered := make([]string, len(list))
	for i, s := range list {
		lowered[i] = strings.ToLower(s)
	}
	var found []string
	for _, f := range forbidden {
		needle := strings.ToLower(f)
		for _, s := range lowered {
			if strings.Contains(s, needle) {
				found = append(found, f)
				break
			}
		}
	}
	sort.Strings(found)
	return found
}

// SelfStatedFieldTokens 是「自述字段」在输入清单里可能出现的词形。
//
// 自动检查比对的是这一组：五处判定的输入清单里出现其中任何一个即红。
func SelfStatedFieldTokens() []string {
	return []string{
		"declared", "declared_block",
		"intent", "peer_project", "reply_deadline", "thread_ref",
		"suggested_seat",
	}
}
