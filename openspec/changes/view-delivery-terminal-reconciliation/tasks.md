## 1. Hub 加性改动（先报方案经核准）

- [x] 1.1 store 行模型补 AckProtocol/ProcessingMode 扫描赋值（turn_outcome 既有）
- [x] 1.2 m8 item JSON 加性三字段（omitempty）＋可选 ids 限定（上限 200，授权不变）
- [x] 1.3 契约测试：三字段、ids 限定、跨席取不到、旧客户端对照（TestSessionDeliveryReconciliationNoticeToastTerminalFieldsAndIDsFilter）

## 2. View 愈合（方向甲）

- [x] 2.1 节流自动对账（60 秒、ids 上限 100 轮转、重连/replay_gap/周期三触发源）
- [x] 2.2 终态映射走既有摘除／建卡路径；字段原样透传；手动面板同愈合
- [x] 2.3 双引擎回归 notice-toast-reconcile-regression.js 7 格注册（108→110 套）
- [x] 2.4 愈合缺口探针修后转绿（notice-toast-healing-gap-probe.js）

## 3. 撤修刀与门

- [x] 3.1 四刀：撤愈合红、频率超限红、跨席限定撤掉红、ids 限定撤掉红（run-item5-knives.sh，读数入证据）
- [x] 3.2 m8 整包 PG strict（GOMAXPROCS=2、串行单链）
- [x] 3.3 全量浏览器 runner 双引擎（110 套；三轮全量，负载敏感套按 r72 先例处置，REPORT §4.1／§4.2）
- [x] 3.4 run-build-tests（隔离 venv、env -i）
- [x] 3.5 OpenSpec validate --all --strict
- [x] 3.6 REPORT＋SHA256SUMS＋推送核 ls-remote＋send.py 报组长
