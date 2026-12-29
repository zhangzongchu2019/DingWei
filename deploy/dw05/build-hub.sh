#!/bin/sh
# 0.5 Hub 的可复现 Go 构建 —— 0.5 侧唯一允许的编译方式（DW05-CT-001-S02）。
#
# 🔴 为什么不复用仓根 build.sh：根 build.sh 一次编 workpulse/fcs/file-service/nodeagent
#    四件，把四件编进 0.5 镜像就违反「镜像里只有 0.5 Hub 自己」。本脚本只编一个 cmd。
#
# 🔴 与根 build.sh 共享的三条硬规矩（原因见根 build.sh 的长注释，此处不重复论证）：
#    · 工具链钉死 go1.22.2 —— 换版本即产物不同。
#    · -trimpath -buildvcs=false —— buildvcs 会把「你是怎么 clone 的」嵌进二进制，
#      普通 clone 带 vcs.*、git worktree 不带，同源码产物即不一致。
#    · 只注入 commit，不注入构建时间 —— 时间会让同源码每次产出不同二进制。
#
# 用法：
#   SOURCE_COMMIT=<40位小写十六进制> deploy/dw05/build-hub.sh <输出目录>
#   DW05_HUB_PKG=./cmd/xxx            覆盖被编的 cmd 包（默认 ./cmd/dw05hub）
#   DW05_SKIP_TREE_CHECK=1            只在容器构建阶段内使用：git archive 导出的上下文
#                                     不是 git 仓，HEAD/脏树这两项在那里判不了，
#                                     由宿主侧 build-image.sh 在导出之前判过。
set -eu
cd "$(dirname "$0")/../.."

OUT="${1:-./bin/dw05}"
HUB_PKG="${DW05_HUB_PKG:-./cmd/dw05hub}"

GO_VERSION="$(go version)" || { echo "构建拒绝：无法读取 go version；要求 go1.22.2" >&2; exit 2; }
if ! printf '%s\n' "$GO_VERSION" | awk '
  NR == 1 && NF == 4 && $1 == "go" && $2 == "version" && $3 == "go1.22.2" && $4 ~ /^[a-z0-9_]+\/[a-z0-9_]+$/ { valid = 1 }
  END { exit !(valid && NR == 1) }
'; then
  echo "构建拒绝：要求 go version 为 go1.22.2；实际：$GO_VERSION" >&2
  exit 2
fi

: "${SOURCE_COMMIT:?构建拒绝：SOURCE_COMMIT 必填（0.5 制件的来源锚）}"
case "$SOURCE_COMMIT" in
  *[!0-9a-f]*|'') echo "构建拒绝：SOURCE_COMMIT 必须是 40 位小写十六进制" >&2; exit 2 ;;
esac
if [ "${#SOURCE_COMMIT}" -ne 40 ]; then
  echo "构建拒绝：SOURCE_COMMIT 必须是 40 位小写十六进制" >&2
  exit 2
fi

if [ "${DW05_SKIP_TREE_CHECK:-0}" != "1" ]; then
  HEAD_COMMIT="$(git rev-parse HEAD)"
  if [ "$SOURCE_COMMIT" != "$HEAD_COMMIT" ]; then
    echo "构建拒绝：SOURCE_COMMIT 与当前源码锚不一致: expected=$SOURCE_COMMIT actual=$HEAD_COMMIT" >&2
    exit 2
  fi
  if [ -n "$(git status --porcelain)" ]; then
    echo "构建拒绝：部署制品拒绝脏工作树" >&2
    exit 2
  fi
fi

if [ ! -d "$HUB_PKG" ]; then
  echo "构建拒绝：找不到 0.5 Hub 的 cmd 包 $HUB_PKG（目录不存在）" >&2
  echo "          0.5 Hub 的入口由 ./cmd/dw05hub 承载（见该目录的 README）；" >&2
  echo "          编别的 cmd 充数会把非 0.5 组件带进镜像，故此处硬失败。" >&2
  echo "          对实现一侧的五条接口要求见 cmd/dw05hub/README.md：" >&2
  echo "            ① 入口包 ./cmd/dw05hub、产物名 dw05hub" >&2
  echo "            ② 支持 -version 且输出含注入的 40 位 commit（构建层内据此自证）" >&2
  echo "            ③ 版本常量取 internal/version.Commit" >&2
  echo "            ④ 监听取 DW05_HUB_ADDR、库取 DW05_DB_PATH、状态目录取 DW05_STATE_DIR" >&2
  echo "            ⑤ 不读任何 TLS 证书文件（TLS 在 nginx 终止）" >&2
  exit 3
fi

# go list -e：包不存在／不可解析时不报错退出，而是把问题放进字段里，便于这里统一给话。
PKG_NAME="$(go list -e -f '{{.Name}}' "$HUB_PKG" 2>/dev/null || true)"
PKG_GOFILES="$(go list -e -f '{{len .GoFiles}}' "$HUB_PKG" 2>/dev/null || echo 0)"
if [ "$PKG_NAME" != main ] || [ "${PKG_GOFILES:-0}" = 0 ]; then
  echo "构建拒绝：$HUB_PKG 不是一个可执行的 main 包（go list 读到 Name=${PKG_NAME:-空} 非测试 GoFiles=${PKG_GOFILES:-0}）" >&2
  echo "          0.5 Hub 的入口由 ./cmd/dw05hub 承载（见该目录的 README）；" >&2
  echo "          编别的 cmd 充数会把非 0.5 组件带进镜像，故此处硬失败。" >&2
  echo "          只有 main_test.go 或只有一个 package dw05hub 的 doc.go 都算**没有入口**：" >&2
  echo "          前者 go build 抛 no non-test Go files，后者 go build rc=0 但产物是库不是可执行件。" >&2
  echo "          对实现一侧的七条接口要求见 cmd/dw05hub/README.md：" >&2
  echo "            ① 入口包 ./cmd/dw05hub、产物名 dw05hub、package main" >&2
  echo "            ② 支持 -version 且输出含注入的 40 位 commit（构建层内据此自证）" >&2
  echo "            ③ 版本常量取 internal/version.Commit" >&2
  echo "            ④ 监听取 DW05_HUB_ADDR、库取 DW05_DB_PATH、状态目录取 DW05_STATE_DIR" >&2
  echo "            ⑤ 不读任何 TLS 证书文件（TLS 在 nginx 终止）" >&2
  echo "            ⑥ 上游看到的是**完整的 /dw05/ 前缀**（proxy_pass 不带 URI），路由要按 /dw05/... 注册" >&2
  echo "            ⑦ 首次建库时 hub.db 及其 -wal/-shm 必须是 0600（按绝对值判、不依赖 umask；容器 umask 0022 会造成 0644）" >&2
  exit 3
fi

mkdir -p "$OUT"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOFLAGS=-mod=readonly \
go build -trimpath -buildvcs=false \
  -ldflags "-s -w -X github.com/zhangzongchu2019/dingwei/internal/version.Commit=${SOURCE_COMMIT}" \
  -o "$OUT/dw05hub" "$HUB_PKG"

# 🔴 产物自证：必须是 ELF **可执行**件。
#    `package dw05hub` 的库包会让 go build 返回 0 并产出一个 ar archive（魔数 "!<arch>"），
#    那东西进了镜像要等容器里跑 -version 才爆。这里当场拦掉。
magic="$(head -c 4 "$OUT/dw05hub" | od -An -tx1 | tr -d ' \n')"
if [ "$magic" != "7f454c46" ]; then
  echo "构建拒绝：产物 $OUT/dw05hub 不是 ELF（魔数 0x$magic；ar archive 是 213c6172）" >&2
  echo "          多半是 $HUB_PKG 不是 main 包，go build 产出了一个库而不是可执行件。" >&2
  exit 4
fi
if [ ! -x "$OUT/dw05hub" ]; then
  echo "构建拒绝：产物 $OUT/dw05hub 没有可执行位" >&2
  exit 4
fi

echo "dw05hub_commit=${SOURCE_COMMIT}"
echo "dw05hub_pkg=${HUB_PKG}"
echo "dw05hub_pkg_name=${PKG_NAME}"
echo "dw05hub_artifact_elf_magic=0x${magic}"
go version
sha256sum "$OUT/dw05hub"
