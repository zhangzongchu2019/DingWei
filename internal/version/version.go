// Package version 是版本号的唯一来源；Commit 在构建时用 -ldflags 注入。
package version

// Version 是四段版本号。
const Version = "0.3.0.1"

// Commit 是构建所用的提交号，未注入时为 unknown。
var Commit = "unknown"
