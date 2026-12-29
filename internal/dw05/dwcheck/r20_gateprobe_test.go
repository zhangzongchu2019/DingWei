package dwcheck_test

import (
	"os"
	"path/filepath"
	"testing"
)

// 别把它当成回归失败去「修绿」。
func TestR20_GateMissesGenericAndAnonymousResultShapes(t *testing.T) {
	cases := map[string]string{
		"泛型实例化里的匿名类型实参": "package probe\n\ntype Box[T any] struct{ v T }\n\n" +
			"var Hook Box[struct{ SeedForTest func() }]\n",
		"函数声明的匿名结果接口": "package probe\n\n" +
			"func Open() interface{ SeedForTesting() error } { return nil }\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "probe.go"), []byte(src),
				0o600); err != nil {
				t.Fatal(err)
			}
			hits := exportedForTestSymbols(t, root)
			if len(hits) != 0 {
				t.Fatalf("读数与记载不符: 这道闸现在**命中**了 %s（%v）——"+
					"若确已覆盖，请把边界那一段一并改掉", name, hits)
			}
		})
	}
}
