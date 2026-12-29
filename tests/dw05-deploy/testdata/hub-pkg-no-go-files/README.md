夹具：一个**有目录、没有任何 .go 文件**的 cmd 目录（`go list -e` 读到 `Name=` 空、`GoFiles=0`）。

命中 build-hub.sh rc=3 第二条分支里 `GoFiles == 0` 那一半；
`Name != main` 那一半由同级的 `hub-pkg-not-main/` 覆盖。
本目录里**刻意**只有这一个非 `.go` 文件——git 不跟踪空目录，所以需要它占位。
