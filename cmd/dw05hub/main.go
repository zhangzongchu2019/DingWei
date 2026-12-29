// Command dw05hub 是 DingWei 0.5 Hub 的入口（判据 DW05-CT-001）。
//
// 🔴 本文件只做一件事：把参数交给装配层。入口只做入口——装配、读配置、起服务、
// 优雅退出都在 internal/dw05hub，业务一律在 internal/dw05，
// 这里 MUST NOT 长出第二套实现。
package main

import (
	"os"

	"github.com/zhangzongchu2019/dingwei/internal/dw05hub"
)

func main() {
	os.Exit(dw05hub.Run(os.Args[1:]))
}
