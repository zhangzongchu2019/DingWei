//go:build unix

package dw05hub

import "syscall"

// umaskSupported 说明本平台能不能置进程 umask。
const umaskSupported = true

// setProcessUmask 置进程 umask 并返回改之前的值。
//
// 🔴 没有「只读不写」的 umask 系统调用：POSIX 的 umask(2) 永远是置新值并返回旧值。
// 所以想读一次当前值，只能置一次再置回去——本函数**不**替调用方做那件事，
// 读当前值的责任留给调用方（见 entry.go 里那段注释与 R7 的用例）。
func setProcessUmask(mask int) int { return syscall.Umask(mask) }
