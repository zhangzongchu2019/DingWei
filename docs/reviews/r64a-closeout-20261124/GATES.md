# 最终门读数

普通UID1001，隔离HOME、白名单环境、lock venv前置、TMPDIR=/tmp，HUB_TEST_PG_STRICT=1／HUB_TEST_PG_SKIP_OK=0。所有门实际源d362a6cc52323b27b84e51741d861e21c482bbfc；相对57c3e867产品/测试/版本零差异。

| 包 | test PASS | 具名SKIP | FAIL | 包结果 |
|---|---:|---:|---:|---|
| cmd/workpulse | 297 | 8 | 0 | pass |
| internal/changeflow | 56 | 0 | 0 | pass |
| internal/coordinatereview | 24 | 0 | 0 | pass |
| internal/specconfirm | 51 | 0 | 0 | pass |
| internal/specread | 105 | 0 | 0 | pass |
| internal/taskdispatch | 54 | 0 | 0 | pass |
| internal/store | 705 | 5 | 0 | pass |
| internal/m8 | 1684 | 45 | 0 | pass |

所有SKIP逐名与原因见evidence/GO-STATS-SKIPS.json，不把opt-in/真实客户端等缺环境格记PASS。test计数不含package pass事件。

- 八包一个完整go test命令，rc0，未选格；命令/UTC/耗时见go.json。
- 完整run-build-tests.sh rc0；claude/codex各1344/1344、inventory99，Python27/shell2及后续Go均完成，见helper.json与原始压缩stdout。
- OpenSpec1.16.0 validate --all --strict --no-interactive rc0，58/0。
- 原check_coords.py rc0，553 checked／0 missing。
- A静态对象验证PASS，与B清账VERIFY --gates共同验证；没有现网命令。
- 额外./...／internal/version整包不在本单门中，未宣称绿。
