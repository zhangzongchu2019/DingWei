#!/bin/sh
# 判据：构建定义本身（DW05-CT-001-S01 的定义侧、S02 来源绑定、S03 上下文与多阶段、S04 镜像层落点）。
#
# 本脚本判的是 Dockerfile 与两个构建脚本的**文字**；
# check-image-contents.sh 判的是构建**产物**。两者不互相顶替：
#   定义里没写 apt-get，不等于基础镜像没带（那要判产物）；
#   产物这一次干净，不等于下一次构建仍然干净（那要判定义）。
#
# 用法：
#   deploy/dw05/checks/check-build-definition.sh [--dir DIR]
#   deploy/dw05/checks/check-build-definition.sh --self-test
set -eu
cd "$(dirname "$0")/../../.."
ROOT="$(pwd)"
DIR="$ROOT/deploy/dw05"
DOCS="${DW05_RUNBOOK_DIR:-$ROOT/docs/runbooks}"

# 手册在不在由 skips.py 自己去核；核不出来就按「在」算，照跑。
SKIPS="$ROOT/tests/dw05-acceptance/skips.py"
NO_RB=0; if python3 "$SKIPS" probe SK-05; then NO_RB=1; fi
skip_rb() { python3 "$SKIPS" allow SK-05 "$1" || { RC=1; fail_st=1; }; }
SELFTEST=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --dir) DIR="$2"; shift 2 ;;
    --docs) DOCS="$2"; shift 2 ;;
    --self-test) SELFTEST=1; shift ;;
    *) echo "未知参数：$1" >&2; exit 2 ;;
  esac
done

RC=0
ok() { printf 'OK %s %s\n' "$1" "$2"; }
bad() { printf 'FAIL %s %s\n' "$1" "$2" >&2; RC=1; }

run_checks() {
  d="$1"; docs="$2"
  df="$d/Dockerfile"; bh="$d/build-hub.sh"; bi="$d/build-image.sh"
  for f in "$df" "$bh" "$bi" "$d/base-images.env"; do
    [ -f "$f" ] || { bad DW05-CT-001-S02 "构建件缺失：$f"; return; }
  done

  # 最终阶段 = 最后一条 FROM 到文件末尾。
  last_from="$(grep -n '^FROM ' "$df" | tail -1 | cut -d: -f1)"
  n_from="$(grep -c '^FROM ' "$df" || true)"
  final="$(sed -n "${last_from},\$p" "$df" | sed 's/^[[:space:]]*#.*$//')"

  # ---- S01（定义侧）最终阶段必须是空净的
  if [ "$n_from" -ge 2 ]; then
    ok DW05-CT-001-S01 "多阶段构建（FROM 共 $n_from 条），编译期的工具链不进最终层"
  else
    bad DW05-CT-001-S01 "只有 $n_from 条 FROM：单阶段构建会把整条工具链留在镜像里"
  fi
  if printf '%s\n' "$final" | grep -qE '^RUN '; then
    bad DW05-CT-001-S01 "最终阶段里有 RUN：distroless 里没有 shell，RUN 要么跑不起来、要么说明换了带 shell 的基础镜像"
  else
    ok DW05-CT-001-S01 "最终阶段没有任何 RUN"
  fi
  if printf '%s\n' "$final" | grep -qE '(apt-get|apk |yum |dnf |pip install|npm install)'; then
    bad DW05-CT-001-S01 "最终阶段里出现包安装命令"
  else
    ok DW05-CT-001-S01 "最终阶段没有包安装命令"
  fi
  # 最终阶段的基础镜像经 ARG 注入（为了按 digest 钉死），所以这条分三处一起判：
  # 最后一条 FROM 必须引用那个 ARG；ARG 的默认值与 base-images.env 的标签都必须是
  # distroless/static。只判其中一处就会被「改 ARG 默认值、FROM 不动」绕过。
  final_from="$(sed -n "${last_from}p" "$df")"
  runtime_arg_default="$(grep -E '^ARG DW05_RUNTIME_REF=' "$df" | head -1)"
  runtime_tag="$(grep -E '^DW05_RUNTIME_TAG=' "$d/base-images.env" | head -1)"
  if printf '%s' "$final_from" | grep -q '\${DW05_RUNTIME_REF}' \
     && printf '%s' "$runtime_arg_default" | grep -q 'distroless/static' \
     && printf '%s' "$runtime_tag" | grep -q 'distroless/static'; then
    ok DW05-CT-001-S01 "最终阶段基于 distroless/static（无 shell、无包管理器）：FROM 引用 ARG，ARG 默认值与 base-images.env 的标签都是 distroless/static"
  else
    bad DW05-CT-001-S01 "最终阶段不是 distroless/static：基础镜像自带 shell 时「镜像里只有 Hub」判不住（FROM=$final_from ARG=$runtime_arg_default TAG=$runtime_tag）"
  fi
  n_copy="$(printf '%s\n' "$final" | grep -c '^COPY --from=' || true)"
  if [ "$n_copy" -eq 2 ] && printf '%s\n' "$final" | grep -q 'COPY --from=build /out/dw05hub /app/dw05hub'; then
    ok DW05-CT-001-S01 "最终阶段只从构建阶段取两样：Hub 二进制与挂载点目录"
  else
    bad DW05-CT-001-S01 "最终阶段的 COPY --from 有 $n_copy 条：只允许「Hub 二进制」与「/data 挂载点」两条"
  fi
  if printf '%s\n' "$final" | grep -qE '^USER 2005:2005'; then
    ok DW05-CT-001-S01 "最终阶段 USER 2005:2005（与宿主属主同号，不依赖 /etc/passwd 解析）"
  else
    bad DW05-CT-001-S01 "最终阶段没有 USER 2005:2005"
  fi

  # ---- S02 产物版本绑 git 坐标
  for pat in 'SOURCE_COMMIT' '40 位小写十六进制' 'go1.22.2' '\-trimpath' '\-buildvcs=false' 'internal/version.Commit='; do
    if grep -qE "$pat" "$bh"; then
      ok DW05-CT-001-S02 "build-hub.sh 含 $pat"
    else
      bad DW05-CT-001-S02 "build-hub.sh 缺 $pat"
    fi
  done
  if grep -qE '\-X .*(BuildTime|BuildDate|buildStamp)' "$bh"; then
    bad DW05-CT-001-S02 "build-hub.sh 注入了构建时间：同源码每次产出不同二进制，可复现当场失效"
  else
    ok DW05-CT-001-S02 "build-hub.sh 不注入构建时间"
  fi
  if grep -q 'ARG SOURCE_COMMIT' "$df" && grep -q 'image.revision=' "$df"; then
    ok DW05-CT-001-S02 "Dockerfile 把 SOURCE_COMMIT 写进 image.revision label"
  else
    bad DW05-CT-001-S02 "Dockerfile 没有把 SOURCE_COMMIT 写进 image.revision label"
  fi
  if grep -qE 'dw05hub -version' "$df"; then
    ok DW05-CT-001-S02 "Dockerfile 在层内自证：二进制自报的 commit 必须等于注入值（接口要求：Hub MUST 支持 -version）"
  else
    bad DW05-CT-001-S02 "Dockerfile 缺「二进制自报 commit 与注入值比对」这一步"
  fi
  behave() {   # $1=判据编号 $2=用例名 $3=期望(reject|accept) 其余=命令
    aid="$1"; label="$2"; want="$3"; shift 3
    if bout="$("$@" 2>&1)"; then brc=0; else brc=$?; fi
    case "$want" in
      reject)
        if [ "$brc" -ne 0 ]; then
          ok "$aid" "行为判据 $label：被拒 rc=$brc（$(printf '%s' "$bout" | tail -1)）"
        else
          bad "$aid" "行为判据 $label：**竟然放行了**（rc=0）——提示文字在不在不算数，这道闸实际没拦住"
        fi
        ;;
      accept)
        if [ "$brc" -eq 0 ]; then
          ok "$aid" "行为判据 $label：放行 rc=0（$(printf '%s' "$bout" | tail -1)）"
        else
          bad "$aid" "行为判据 $label：正例被拒 rc=$brc（$(printf '%s' "$bout" | tail -1)）"
        fi
        ;;
    esac
  }
  head_commit="$(git -C "$ROOT" rev-parse HEAD)"
  # 🔴🔴 行为判据**不再就地改仓内这份脚本**。
  #    判据要跑的是「被变异过的 build-image.sh」，而变异副本放在临时目录里；
  #    副本按 $0 定位会把 ROOT 算到 /tmp 上、读不到仓与 git 状态，所以旧版的做法是
  #    「把仓内那份换成变异版、跑完 cp 回去」——那条还原路径只要被中断（CI 超时、
  #    Ctrl-C、OOM）就会把**受跟踪文件**永久留在变异版上。
  #    现在改用 build-image.sh 的 DW05_ROOT 测试缝：副本照样能找到仓，工作树一个字不动。
  #    （那个缝本身也封住了：设了它就不许 --release／--probe-bases。）
  behave DW05-CT-001-S02 "SOURCE_COMMIT 缺失" reject \
    env -u SOURCE_COMMIT DW05_ROOT="$ROOT" sh "$bi" --check-source-only
  behave DW05-CT-001-S02 "SOURCE_COMMIT=NOTAHEX" reject \
    env DW05_ROOT="$ROOT" SOURCE_COMMIT=NOTAHEX sh "$bi" --check-source-only
  behave DW05-CT-001-S02 "SOURCE_COMMIT 与 HEAD 不一致" reject \
    env DW05_ROOT="$ROOT" SOURCE_COMMIT=0000000000000000000000000000000000000000 sh "$bi" --check-source-only
  # 🔴 脏工作树这一条也不再拿仓当靶子（旧版往仓根放一个未进 .gitignore 的探针文件）。
  #    改成在 /tmp 里现造一个**只有一个提交**的小仓，让它脏，再用 DW05_ROOT 指过去。
  #    这样「脏树必拒」与「干净树必过」两条读数都取得到，而且与本仓的状态完全无关
  #    ——本仓此刻是脏是干净都不影响这两条。
  tgit="$(mktemp -d "${TMPDIR:-/tmp}/dw05tgit.XXXXXX")"
  (
    cd "$tgit"
    git init -q .
    git -c user.email=t@t -c user.name=t commit -q --allow-empty -m probe
    mkdir -p deploy/dw05
    cp "$ROOT/deploy/dw05/base-images.env" deploy/dw05/base-images.env
    git add -A >/dev/null 2>&1
    git -c user.email=t@t -c user.name=t commit -q -m bases
  )
  tgit_head="$(git -C "$tgit" rev-parse HEAD)"
  behave DW05-CT-001-S02 "干净树 ＋ 正确 commit" accept \
    env DW05_ROOT="$tgit" SOURCE_COMMIT="$tgit_head" sh "$bi" --check-source-only
  : > "$tgit/dirty-probe"
  behave DW05-CT-001-S02 "脏工作树（在 /tmp 的小仓里放探针，仓内一个字不动）" reject \
    env DW05_ROOT="$tgit" SOURCE_COMMIT="$tgit_head" sh "$bi" --check-source-only
  rm -rf -- "$tgit"
  # label revision 这一道：用一个假的 docker 驱动它，不需要守护进程也不需要真镜像。
  fake="$(mktemp -d "${TMPDIR:-/tmp}/dw05fakedocker.XXXXXX")"
  printf '#!/bin/sh\necho 1111111111111111111111111111111111111111\n' > "$fake/docker"
  chmod 0755 "$fake/docker"
  behave DW05-CT-001-S02 "label revision 与注入值不一致" reject \
    env DW05_ROOT="$ROOT" PATH="$fake:$PATH" SOURCE_COMMIT="$head_commit" sh "$bi" --verify-image-only sha256:probe
  printf '#!/bin/sh\necho %s\n' "$head_commit" > "$fake/docker"
  chmod 0755 "$fake/docker"
  behave DW05-CT-001-S02 "label revision 与注入值一致" accept \
    env DW05_ROOT="$ROOT" PATH="$fake:$PATH" SOURCE_COMMIT="$head_commit" sh "$bi" --verify-image-only sha256:probe
  rm -rf -- "$fake"
  empty="$(mktemp "${TMPDIR:-/tmp}/dw05bases.XXXXXX")"
  {
    echo "DW05_BUILDER_TAG=golang:1.22.2"
    echo "DW05_RUNTIME_TAG=gcr.io/distroless/static-debian12:nonroot"
    echo "DW05_BUILDER_DIGEST="
    echo "DW05_RUNTIME_DIGEST="
  } > "$empty"
  behave DW05-CT-001-S02 "基础镜像 digest 未填时" reject \
    env DW05_ROOT="$ROOT" DW05_BASES_FILE="$empty" sh "$bi" --check-bases-only
  rm -f "$empty"
  filled="$(mktemp "${TMPDIR:-/tmp}/dw05bases.XXXXXX")"
  {
    echo "DW05_BUILDER_TAG=golang:1.22.2"
    echo "DW05_RUNTIME_TAG=gcr.io/distroless/static-debian12:nonroot"
    printf 'DW05_BUILDER_DIGEST=sha256:%064d\n' 1
    printf 'DW05_RUNTIME_DIGEST=sha256:%064d\n' 2
  } > "$filled"
  behave DW05-CT-001-S02 "基础镜像 digest 已填时" accept \
    env DW05_ROOT="$ROOT" DW05_BASES_FILE="$filled" sh "$bi" --check-bases-only
  rm -f "$filled"
  # 🔴 R3 那条测试缝本身也要被判：--release 下 MUST NOT 认 DW05_BASES_FILE／DW05_ROOT。
  behave DW05-CT-001-S02 "测试缝不得改变发版路径（--release 吃 DW05_BASES_FILE）" reject \
    env DW05_BASES_FILE="$ROOT/deploy/dw05/base-images.env" SOURCE_COMMIT="$head_commit" sh "$bi" --release
  behave DW05-CT-001-S02 "测试缝不得改变发版路径（--release 吃 DW05_ROOT）" reject \
    env DW05_ROOT="$ROOT" SOURCE_COMMIT="$head_commit" sh "$bi" --release

  # ---- S03 构建上下文与闸的位置
  if grep -q 'git archive' "$bi"; then
    ok DW05-CT-001-S03 "构建上下文由 git archive 按 commit 导出（未跟踪的 .env/凭据进不了上下文）"
  else
    bad DW05-CT-001-S03 "构建上下文不是 git archive 导出的：活工作树里的未跟踪文件会被送进构建上下文"
  fi
  if grep -qE 'docker build' "$bi" && ! grep -qE 'docker build[^|]*\s(\.|"\$ROOT")\s*$' "$bi"; then
    ok DW05-CT-001-S03 "docker build 的上下文不是当前工作树"
  else
    bad DW05-CT-001-S03 "docker build 把当前工作树当上下文了"
  fi
  # third_party 是 go.mod 的 replace 目标（modernc.org/sqlite）。两处都要有它：
  # 上下文里没有它 ⇒ go mod download 报错；Dockerfile 在 download 之后才拷 ⇒ 同样报错。
  # git archive 的路径清单写在续行上，所以要把整条命令（含续行）折成一行再判。
  # 锚在行首的那条真命令上：注释里也提到过 `git archive HEAD`，锚不准会抓到注释行。
  archive_cmd="$(awk '/^[[:space:]]*git archive/{f=1} f{printf "%s ", $0} f&&!/\\$/{exit}' "$bi")"
  if printf '%s\n' "$archive_cmd" | grep -q 'third_party'; then
    ok DW05-CT-001-S03 "导出的上下文含 third_party（go.mod 的 replace 目标，缺它 go mod download 直接报错）"
  else
    bad DW05-CT-001-S03 "导出的上下文不含 third_party：go.mod 第 50 行把 modernc.org/sqlite 替换成 ./third_party/modernc-sqlite，缺它构建必败"
  fi
  if awk '/^COPY third_party/{c=NR} /^RUN go mod download/{d=NR} END{exit !(c && d && c < d)}' "$df"; then
    ok DW05-CT-001-S03 "Dockerfile 在 go mod download 之前拷入 third_party"
  else
    bad DW05-CT-001-S03 "Dockerfile 没有在 go mod download 之前拷入 third_party（替换目录不存在时 download 报错；不得用 || true 吞掉）"
  fi
  # 注释里引用过「go mod download || true」这个反面写法，判之前先去注释，
  # 否则会把说明文字本身判成违规。
  df_body="$(sed 's/^[[:space:]]*#.*$//' "$df")"
  if printf '%s\n' "$df_body" | grep -qE 'go mod download[[:space:]]*\|\|[[:space:]]*true'; then
    bad DW05-CT-001-S03 "go mod download 后面跟了 || true：依赖层解析失败会被吞掉"
  else
    ok DW05-CT-001-S03 "go mod download 不吞错误"
  fi
  if grep -q 'scripts/dw05/run-gate.sh' "$bi"; then
    ok DW05-CT-001-S03 "构建闸在宿主上跑（因此构建层不需要 python3，最终层也就没有解释器可泄）"
  else
    bad DW05-CT-001-S03 "build-image.sh 没有跑 scripts/dw05/run-gate.sh"
  fi
  if grep -qE '^RUN apt-get' "$df"; then
    bad DW05-CT-001-S03 "构建阶段装了系统包：0.5 的构建阶段只需要 Go 工具链"
  else
    ok DW05-CT-001-S03 "构建阶段没有 apt-get（与 main 那份 Dockerfile 的差异点，理由见文件头）"
  fi

  if [ "$NO_RB" = 1 ]; then skip_rb DW05-CT-001-S04; return; fi
  # ---- S04 镜像层落 /srv/docker-data
  if grep -rqF "${DW05_DOCKER_DATA_ROOT:-/srv/docker-data}" "$docs" 2>/dev/null; then
    ok DW05-CT-001-S04 "runbook 写明镜像层落 ${DW05_DOCKER_DATA_ROOT:-/srv/docker-data}"
  else
    bad DW05-CT-001-S04 "runbook 没写镜像层落在哪块盘，这件事必须写明"
  fi
  if grep -rqE 'docker info' "$docs" 2>/dev/null; then
    ok DW05-CT-001-S04 "核查单用 docker info 读 Docker Root Dir（不靠记忆）"
  else
    bad DW05-CT-001-S04 "核查单里没有读 Docker Root Dir 的只读命令"
  fi
}

if [ "$SELFTEST" -eq 0 ]; then
  run_checks "$DIR" "$DOCS"
  [ "$RC" -eq 0 ] && echo "ALL_OK check-build-definition"
  exit "$RC"
fi

# ---------------------------------------------------------------- 自测
T="$(mktemp -d "${TMPDIR:-/tmp}/dw05bd.XXXXXX")"
trap 'rm -rf -- "$T"' EXIT INT TERM
fail_st=0
expect_red() {
  name="$1"; want="$2"; dir="$3"
  if out="$("$0" --dir "$dir" --docs "$DOCS" 2>&1)"; then rc=0; else rc=$?; fi
  if printf '%s\n' "$out" | grep -q "^FAIL $want" && [ "$rc" -ne 0 ]; then
    printf '%s\n' "$out" | grep "^FAIL $want" | head -1
    echo "SELFTEST_OK mutation=$name red_on=$want effect=red rc=$rc"
  else
    echo "SELFTEST_FAIL mutation=$name 期望红在 $want 且 rc 非零（实际 rc=$rc）：$(printf '%s' "$out" | grep '^FAIL' | tr '\n' '|')" >&2
    fail_st=1
  fi
}
mkdir -p "$T/m1" "$T/m2" "$T/m3" "$T/m4" "$T/m5"
for m in m1 m2 m3 m4 m5; do cp "$ROOT"/deploy/dw05/Dockerfile "$ROOT"/deploy/dw05/build-hub.sh "$ROOT"/deploy/dw05/build-image.sh "$ROOT"/deploy/dw05/base-images.env "$T/$m/"; done

# 变异一：往最终阶段塞一个外部组件的安装
printf 'RUN apt-get update && apt-get install -y postgresql\n' >> "$T/m1/Dockerfile"
expect_red inject-component-into-final-stage DW05-CT-001-S01 "$T/m1"

# 变异二：拿掉 SOURCE_COMMIT 这道闸
sed 's|: "${SOURCE_COMMIT:?.*}"|SOURCE_COMMIT="${SOURCE_COMMIT:-deadbeef}"|' "$ROOT/deploy/dw05/build-hub.sh" \
  | sed 's|40 位小写十六进制|任意值|g' > "$T/m2/build-hub.sh"
expect_red drop-source-commit-gate DW05-CT-001-S02 "$T/m2"

# 变异三：把构建上下文换回当前工作树
sed 's|git archive --format=tar "\$SOURCE_COMMIT" . tar -x -C "\$CTX"|true|' "$ROOT/deploy/dw05/build-image.sh" \
  | sed 's|git archive|# removed|' > "$T/m3/build-image.sh"
expect_red context-is-live-worktree DW05-CT-001-S03 "$T/m3"

# 变异四：把基础镜像 digest 那道闸短路掉（**副本**，不动工作树）
mkdir -p "$T/m4"
cp "$ROOT"/deploy/dw05/Dockerfile "$ROOT"/deploy/dw05/build-hub.sh "$ROOT"/deploy/dw05/base-images.env "$T/m4/"
python3 - "$ROOT/deploy/dw05/build-image.sh" "$T/m4/build-image.sh" <<'PYEOF'
import re, sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
t2 = re.sub(r'check_bases\(\) \{.*?\n\}\n',
            'check_bases() {\n  echo "BASES_OK builder=${DW05_BUILDER_DIGEST:-} runtime=${DW05_RUNTIME_DIGEST:-}"\n}\n',
            t, count=1, flags=re.S)
assert t2 != t, "digest 闸短路替换没生效"
open(dst, 'w', encoding='utf-8').write(t2)
PYEOF
expect_red drop-base-digest-pin DW05-CT-001-S02 "$T/m4"

# 变异六：把 third_party 从导出清单里拿掉（go.mod 的 replace 目标）
mkdir -p "$T/m6"
cp "$ROOT"/deploy/dw05/Dockerfile "$ROOT"/deploy/dw05/build-hub.sh "$ROOT"/deploy/dw05/base-images.env "$T/m6/"
sed 's|  go.mod go.sum third_party cmd internal deploy/dw05|  go.mod go.sum cmd internal deploy/dw05|' \
  "$ROOT/deploy/dw05/build-image.sh" > "$T/m6/build-image.sh"
expect_red drop-third-party-from-context DW05-CT-001-S03 "$T/m6"

# 变异七：把 third_party 的 COPY 挪到 go mod download 之后
mkdir -p "$T/m7"
cp "$ROOT"/deploy/dw05/build-hub.sh "$ROOT"/deploy/dw05/build-image.sh "$ROOT"/deploy/dw05/base-images.env "$T/m7/"
sed 's|^COPY third_party \./third_party||' "$ROOT/deploy/dw05/Dockerfile" > "$T/m7/Dockerfile"
expect_red third-party-copied-too-late DW05-CT-001-S03 "$T/m7"

# 变异八：给 go mod download 加上 || true（把依赖层解析失败吞掉）
mkdir -p "$T/m8"
cp "$ROOT"/deploy/dw05/build-hub.sh "$ROOT"/deploy/dw05/build-image.sh "$ROOT"/deploy/dw05/base-images.env "$T/m8/"
sed 's|^RUN go mod download$|RUN go mod download \|\| true|' "$ROOT/deploy/dw05/Dockerfile" > "$T/m8/Dockerfile"
expect_red swallow-go-mod-download-error DW05-CT-001-S03 "$T/m8"

# 变异五：把最终层的基础镜像换成一个自带 shell 的发行版镜像
sed -i 's|gcr.io/distroless/static-debian12:nonroot|debian:12|g' "$T/m5/Dockerfile" "$T/m5/base-images.env"
expect_red swap-runtime-base-to-debian DW05-CT-001-S01 "$T/m5"

mkdir -p "$T/m9"
cp "$ROOT"/deploy/dw05/Dockerfile "$ROOT"/deploy/dw05/build-hub.sh "$ROOT"/deploy/dw05/base-images.env "$T/m9/"
python3 - "$ROOT/deploy/dw05/build-image.sh" "$T/m9/build-image.sh" <<'PYEOF'
import re, sys
src, dst = sys.argv[1], sys.argv[2]
t = open(src, encoding='utf-8').read()
# 把 check_source 的函数体换成「什么都不判」，注释与提示文字全部保留。
t2 = re.sub(r'check_source\(\) \{.*?\n\}\n',
            'check_source() {\n  echo "SOURCE_OK commit=${SOURCE_COMMIT:-} head=whatever dirty=no"\n}\n',
            t, count=1, flags=re.S)
assert t2 != t, "短路替换没生效"
open(dst, 'w', encoding='utf-8').write(t2)
PYEOF
echo "（短路版里「脏工作树」这句提示仍在：$(grep -c '脏工作树' "$T/m9/build-image.sh") 处）"
echo "（短路版确实会放行 NOTAHEX：$(env DW05_ROOT="$ROOT" SOURCE_COMMIT=NOTAHEX sh "$T/m9/build-image.sh" --check-source-only >/dev/null 2>&1 && echo 是 || echo 否)）"
expect_red short-circuit-source-gates DW05-CT-001-S02 "$T/m9"

echo "== 正例 =="
"$0"
exit "$fail_st"
