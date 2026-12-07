## 1. 项1～3：N-6 气泡化

- [x] 1.1 N-6 段改非阻塞合并气泡（role=status、polite、不抢焦点；source_id 合并；15 秒/60 秒；并发 3 挤最旧；dismiss/已展示持久化）
- [x] 1.2 保留 appendDockCard 支（B 类看板记录）
- [x] 1.3 renderer-failure-dock-regression.js 按新形状改写（三腿保留）

## 2. 项4＋项6：未确认投递边栏

- [x] 2.1 workspace-dock 增 unconfirmed 分节＋含义/消失规则文案
- [x] 2.2 未知等待条移渲边栏（正常在途留消息流）；标记已阅复用 untrack 30 天/500
- [x] 2.3 终态摘除/愈合路径不变；24 小时过期标注不删除

## 3. 回归与刀

- [x] 3.1 notice-toast-ui-regression.js 双引擎注册（110→112 套）
- [x] 3.2 六刀：恢复模态红／不合并红／去自动消失红／去看板记录红／去边栏移渲红／例1 收尾仍转圈红（沿用项5）

## 4. 门与交件

- [x] 4.1 浏览器双引擎全量（112 套）
- [x] 4.2 run-build-tests（隔离 venv、env -i）
- [x] 4.3 OpenSpec validate --all --strict
- [x] 4.4 REPORT＋SHA256SUMS＋推送核 ls-remote＋send.py 报组长
