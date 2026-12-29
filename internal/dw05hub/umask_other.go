//go:build !unix

package dw05hub

// 非 unix（windows／plan9／js 等）没有 umask 这个概念，`syscall.Umask` 也不存在。
//
// 🔴 这里**不是**把 R7 悄悄关掉：产物只在 linux 容器里跑
// （`deploy/dw05/build-hub.sh` 写死 `GOOS=linux GOARCH=amd64`），
// 本文件存在的唯一理由是让 `GOOS=windows go build ./...` 这类交叉编译不断掉。
// 入口在这些平台上会照实打印一行「本平台置不了 umask」，而不是假装置过了。
const umaskSupported = false

// setProcessUmask 在本平台上什么也不做，返回 -1 表示「读不到旧值」。
func setProcessUmask(int) int { return -1 }
