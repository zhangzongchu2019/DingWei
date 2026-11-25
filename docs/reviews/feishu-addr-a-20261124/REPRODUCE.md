# 复核入口

先独立fetch本分支并核交件tip/tree。`python3 docs/reviews/feishu-addr-a-20261124/VERIFY.py`只核本地源码边界与已落盘证据，不伪称重跑门。

门环境字段与实际路径见evidence/ENV.json；使用普通UID1001，PATH前置按仓库requirements.lock验证的venv，清除继承SH_*/DINGWEI_*；隔离HOME与短TMPDIR，PG strict开启。换主机须按仓库现有测试环境说明准备PG/venv/Go工具，不能把缺环境写成业务失败或静默SKIP。原始日志保留本机测试路径便于定位，不要求复核机复用本席私有目录。

```sh
# 在独立检出根，以各自可用的lock venv与隔离测试HOME替换占位符。
env -i PATH="$LOCK_VENV/bin:/usr/local/bin:/usr/bin:/bin" HOME="$TEST_HOME" \
  TMPDIR=/tmp LANG=C.UTF-8 GOCACHE="$TEST_GOCACHE" GOPATH="$TEST_GOPATH" \
  GOMODCACHE="$TEST_GOMODCACHE" GOTOOLCHAIN=local GOMAXPROCS=2 \
  HUB_TEST_PG_STRICT=1 HUB_TEST_PG_SKIP_OK=0 \
  sh scripts/run-build-tests.sh
# 使用同一白名单环境：
go test -json ./cmd/workpulse ./internal/m8 ./internal/store ./internal/feishureply -count=1 -p 1 -timeout=90m
OPENSPEC_TELEMETRY=0 openspec validate --all --strict --no-interactive
```

上面的Go/strict亦须用同一白名单启动；不要仅在第一个命令清环境后，误用第二个命令的在线SH_*变量。OpenSpec为1.16.0，Node>=22.12。源码零改动条件下，本机测试工具链记录为go1.22.2，仅作测试，无发布制品。

撤修：把白名单环境对象写入私有`ENV.json`（不得带凭据），执行：

```sh
python3 docs/reviews/feishu-addr-a-20261124/MUTATIONS.py /tmp/fra-knives /tmp/ENV.json
python3 docs/reviews/feishu-addr-a-20261124/MUTATIONS.py /tmp/fra-noop /tmp/ENV.json --noop-only
go test ./internal/m8 -run TestFeishuReturn -count=1 -timeout=180s -v
```

每刀对现有文件做overlay，替换次数必须1，必须业务红；不要求把mutated.go入审查分支。MATRIX记录sha与红句。无目标串自检只有在替换守卫实际抛错后才写rejected_before_execution，未执行go test。

基线歧义复核：取434e1518的internal/m8/amr.go做overlay替换当前同一路径，仅运行TestFeishuReturnAMRAmbiguityUnchanged；保留其余新增测试/字面量检测函数，以直接证明邮箱/畸形片段扫描不被扩大。实际blob、sha与命令见evidence/BASELINE-AMR.json、baseline-amr-ambiguity.json。该探针不等于全基线整包门。

`.log.gz`是原始日志gzip，不截正文；用gzip -dc读取，SHA256SUMS登记压缩文件sha。初轮失败与恢复日志均保留；不把首轮误写用例预期或旧比较失败算作产品修正。
