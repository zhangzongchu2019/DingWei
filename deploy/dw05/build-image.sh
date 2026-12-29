#!/bin/sh
# 用法：
#   SOURCE_COMMIT=<40位> deploy/dw05/build-image.sh --release
#   deploy/dw05/build-image.sh --probe-bases     # 只解析基础镜像 digest 并打印可粘贴的两行
#   DW05_SKIP_GATE=1 ...                         # 仅限已在同一 commit 上跑过闸并留了读数时
set -eu
# 🔴 DW05_ROOT 是**只给判据用的测试缝**：校验脚本要跑「本脚本的变异副本」，
#    而副本放在 /tmp 里，按 $0 定位会把 ROOT 算到 /tmp 上、找不到仓也读不到 git 状态。
#    有了它，判据就不必**就地改仓内这份脚本再还原**——那条还原路径只要被中断
#    （CI 超时、Ctrl-C、OOM）就会把受跟踪文件永久留在变异版上。
#    **测试缝不得改变发版路径的判定**，所以设了它就不许 --release／--probe-bases。
if [ -n "${DW05_ROOT:-}" ]; then
  ROOT="$DW05_ROOT"
else
  ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
fi
cd "$ROOT"

MODE=""
VERIFY_TARGET=""
for arg in "$@"; do
  case "$arg" in
    --release) MODE=release ;;
    --probe-bases) MODE=probe ;;
    --check-source-only) MODE=checksrc ;;
    --check-bases-only) MODE=checkbases ;;
    --verify-image-only) MODE=verifyimg ;;
    sha256:*|dingwei-dw05-hub:*) VERIFY_TARGET="$arg" ;;
    *) echo "未知参数：$arg（只认 --release / --probe-bases / --check-source-only / --check-bases-only / --verify-image-only）" >&2; exit 2 ;;
  esac
done
[ -n "$MODE" ] || { echo "必须显式给 --release 或 --probe-bases" >&2; exit 2; }

# 测试缝只许出现在窄口里。
case "$MODE" in
  release|probe)
    [ -z "${DW05_ROOT:-}" ] || { echo "构建拒绝：DW05_ROOT 是判据用的测试缝，$MODE 下不认" >&2; exit 2; }
    [ -z "${DW05_BASES_FILE:-}" ] || { echo "构建拒绝：DW05_BASES_FILE 是判据用的测试缝，$MODE 下不认（基础镜像 digest 必须来自提交进仓的 deploy/dw05/base-images.env——那两行属评审面）" >&2; exit 2; }
    ;;
esac

if [ "$MODE" = checkbases ] && [ -n "${DW05_BASES_FILE:-}" ]; then
  BASES="$DW05_BASES_FILE"
else
  BASES="$ROOT/deploy/dw05/base-images.env"
fi
[ -f "$BASES" ] || { echo "缺 $BASES" >&2; exit 2; }
# shellcheck disable=SC1090
. "$BASES"

if [ "$MODE" = probe ]; then
  # 只读解析：把标签解析成 digest，打印给运维粘回 base-images.env。不构建、不落制件。
  for ref in "$DW05_BUILDER_TAG" "$DW05_RUNTIME_TAG"; do
    docker pull "$ref" >/dev/null
    docker image inspect --format '{{.RepoDigests}}' "$ref"
  done
  echo "把上面两个 digest 填进 $BASES 的 DW05_BUILDER_DIGEST / DW05_RUNTIME_DIGEST，提交后再 --release"
  exit 0
fi

check_source() {
  : "${SOURCE_COMMIT:?构建拒绝：SOURCE_COMMIT 必填}"
  case "$SOURCE_COMMIT" in
    *[!0-9a-f]*|'') echo "构建拒绝：SOURCE_COMMIT 必须是 40 位小写十六进制" >&2; exit 2 ;;
  esac
  [ "${#SOURCE_COMMIT}" -eq 40 ] || { echo "构建拒绝：SOURCE_COMMIT 必须是 40 位小写十六进制" >&2; exit 2; }
  HEAD_COMMIT="$(git rev-parse HEAD)"
  [ "$SOURCE_COMMIT" = "$HEAD_COMMIT" ] || {
    echo "构建拒绝：SOURCE_COMMIT 与 HEAD 不一致: expected=$SOURCE_COMMIT actual=$HEAD_COMMIT" >&2; exit 2; }
  [ -z "$(git status --porcelain)" ] || { echo "构建拒绝：部署制品拒绝脏工作树" >&2; exit 2; }
  echo "SOURCE_OK commit=$SOURCE_COMMIT head=$HEAD_COMMIT dirty=no"
}

# 产物自证：label 的 revision 必须等于注入的 commit。单独成函数是为了能被判据直接驱动。
verify_image_revision() {
  target="$1"
  : "${SOURCE_COMMIT:?构建拒绝：SOURCE_COMMIT 必填}"
  rev="$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$target")"
  if [ "$rev" != "$SOURCE_COMMIT" ]; then
    echo "产物拒绝：镜像 label revision=$rev 与 SOURCE_COMMIT=$SOURCE_COMMIT 不一致" >&2
    return 2
  fi
  echo "IMAGE_REVISION_OK target=$target revision=$rev"
}

if [ "$MODE" = checksrc ]; then
  check_source
  exit 0
fi

if [ "$MODE" = verifyimg ]; then
  [ -n "$VERIFY_TARGET" ] || { echo "--verify-image-only 还要给一个镜像 ID 或 tag" >&2; exit 2; }
  verify_image_revision "$VERIFY_TARGET" || exit $?
  exit 0
fi

check_bases() {
  case "${DW05_BUILDER_DIGEST:-}" in
    sha256:*) : ;;
    *) echo "构建拒绝：DW05_BUILDER_DIGEST 未按 digest 钉死（标签会漂，漂了就不是同一份基础镜像）" >&2; exit 2 ;;
  esac
  case "${DW05_RUNTIME_DIGEST:-}" in
    sha256:*) : ;;
    *) echo "构建拒绝：DW05_RUNTIME_DIGEST 未按 digest 钉死" >&2; exit 2 ;;
  esac
  echo "BASES_OK builder=$DW05_BUILDER_DIGEST runtime=$DW05_RUNTIME_DIGEST"
}

if [ "$MODE" = checkbases ]; then
  check_bases
  exit 0
fi

check_bases

check_source

VERSION="$(cat "$ROOT/VERSION")"
TAG="dingwei-dw05-hub:${VERSION}-$(printf '%.12s' "$SOURCE_COMMIT")"

if [ "${DW05_SKIP_GATE:-0}" != "1" ]; then
  echo "== 构建闸 scripts/dw05/run-gate.sh =="
  "$ROOT/scripts/dw05/run-gate.sh"
fi

CTX="$(mktemp -d "${TMPDIR:-/tmp}/dw05ctx.XXXXXX")"
# 自证那一步会 docker create 一个临时容器；中途失败时它会留下来，所以一并进 trap。
trap 'rm -rf -- "$CTX"; docker rm -f "dw05-verify-$$" >/dev/null 2>&1 || true' EXIT
git archive --format=tar "$SOURCE_COMMIT" \
  go.mod go.sum third_party cmd internal deploy/dw05 | tar -x -C "$CTX"

echo "== docker build =="
docker build \
  --pull=false \
  --build-arg "DW05_BUILDER_REF=${DW05_BUILDER_TAG%%:*}@${DW05_BUILDER_DIGEST}" \
  --build-arg "DW05_RUNTIME_REF=${DW05_RUNTIME_TAG%%:*}@${DW05_RUNTIME_DIGEST}" \
  --build-arg "SOURCE_COMMIT=${SOURCE_COMMIT}" \
  --build-arg "DW05_VERSION=${VERSION}" \
  -f "$CTX/deploy/dw05/Dockerfile" \
  -t "$TAG" \
  "$CTX"

IMAGE_ID="$(docker image inspect --format '{{.Id}}' "$TAG")"
verify_image_revision "$TAG" || exit 2

echo "== 最终层内容自证（外部组件扫描）=="
ROOTFS="$(mktemp -d "${TMPDIR:-/tmp}/dw05rootfs.XXXXXX")"
docker create --name "dw05-verify-$$" "$TAG" >/dev/null
docker export "dw05-verify-$$" | tar -x -C "$ROOTFS"
docker rm "dw05-verify-$$" >/dev/null
if "$ROOT/deploy/dw05/checks/check-image-contents.sh" --rootfs "$ROOTFS"; then rc=0; else rc=$?; fi
rm -rf -- "$ROOTFS"
[ "$rc" -eq 0 ] || exit "$rc"

echo "IMAGE_TAG=$TAG"
echo "IMAGE_ID=$IMAGE_ID"
echo "SOURCE_COMMIT=$SOURCE_COMMIT"
echo "VERSION=$VERSION"
echo
echo "把下面两行写进 /etc/dingwei-dw05/image.env（镜像按 ID 钉死，本机无 registry，故不用 repo digest）："
echo "DW05_IMAGE=$IMAGE_ID"
echo "DW05_IMAGE_TAG=$TAG"
echo
echo "存档（镜像回退用，落 /data/dingwei-dw05/image，不落 /）："
echo "docker save \"$IMAGE_ID\" | gzip -1 > /data/dingwei-dw05/image/${TAG##*:}.tar.gz"
