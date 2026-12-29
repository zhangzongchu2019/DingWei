// 夹具：一个**非 main 包**的 cmd 目录。
//
// 为什么需要它：build-hub.sh 的 rc=3 有两条分支——「目录不存在」与「不是一个可执行的
// main 包」。后者的条件是 `Name != main || GoFiles == 0`，两个子条件要分开覆盖：
//   · 本夹具命中的是 Name != main 那一半（GoFiles=1、Name=dw05hub）；
//   · 同级的 hub-pkg-no-go-files/ 命中的是 GoFiles == 0 那一半。
// 拆掉 build-hub.sh 里那道 main 包判定之后，只有本夹具那一条会转红——
// 这正是「这条判据判的到底是不是 main 包判定」的鉴别刀。
//
// 🔴 放在 testdata/ 下是刻意的：Go 工具链对 ./... 一类通配**跳过 testdata**，
//    所以它不进 go build 与 go vet，而 `go list -e` 按显式路径仍读得到。
//    真·入口落地之后（./cmd/dw05hub 变成 package main），判据不能再拿它当夹具，
//    否则又会把「一时状态」钉成期望状态——那正是这次要改掉的毛病。
package dw05hub
