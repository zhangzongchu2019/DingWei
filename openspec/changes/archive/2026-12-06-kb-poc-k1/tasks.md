## Tasks

本变更先交开工骨架fc567f50；组长随后授权续做T-06～08。K2～K4另交，r67返工优先；独立复核从原T-08单列T-09，要求保留、不能自勾。

- [x] T-01 独立读取冻结设计/预研与bce1e1ee，核KBProvider/Console/身份/审计变化 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-02 交K1～K4交付/验收/刀/人日/依赖与默认窄范围待定项 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-03 只新增路径常量/接口草案与正式负测，不改既有包或接服务 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-04 七把当前路径保护刀业务红、恢复绿 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-05 完整canonical、相关Go、OpenSpec门及证据/远端核验 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-06 完整K1：隔离本机Git reader、资源测量、固定源与文件/总量有界读取；产品1ca8794f3、资源保护bfc83e229，正式测试0e5d1bae8，证据docs/reviews/kb-poc-k1-complete-20261126 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-07 完整K1：内容安全、可信Meta/锚与分块，不绕三件证据内容门；code/artifact精确锚、external观察无抓取、deploy失败关闭。产品1ca8794f3及bfc83e229；正式负测0e5d1bae8 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-08 完整K1实现及自测：完整新代重建/原子发布/失败保留suspect、真实SIGKILL与新增故障刀；产品1ca8794f3及bfc83e229，测试a9da1f78c及0e5d1bae8。发布后fsync不明边界见设计，不冒称掉电验证 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】
- [x] T-09 独立复核：组长另派；未经别席PASS不得宣称K1核收或进入K2（独立复核（qwen38mvb4）PASS，无阻断项） 【r72结项证据：docs/reviews/kb-poc-k1-complete-20261126/REPORT.md @ 5fec7fa5335bbe4102f62d6ae7b31f7502422e29；docs/reviews/kb-k1-review-20261126/REVIEW.md @ 4b22472bab9bb08e65bf0339e8f88213992de679。】

## 交接记录

2026-11-26 coder56solzzc：基bce1e1ee2eba1dfd9a003d5886ebab37a78f1956新增纯路径及接口产品44d99cf79，测试da61ae81d；冻结设计/预研保持原件。完成T-01～04，T-05待全门证据与推送；T-06～08未实现，不能宣称完整K1完成。阻塞：无开工阻塞；D-K1-01待组长，默认拒docs/runbooks别名。下一步完成本次门/交件；r67令到立即停本单转r67，不接生产。

2026-11-26 coder56solzzc：补隐藏路径负测先红；产品 eca6bc44bb6940867181b45ca97aa258cc159c9b、测试028a45f2872c1b18530a0e849c5102ebfbca54d1分提交，最终源f0f8655d7a23fec07e2c0b3e462c9e01f2534e25。完成T-05：最终canonical rc0、helper双1368/1368/100清单、Go新包8绿及datad51绿/12具名PG SKIP、七刀和隐藏回退刀均红/恢复绿、strict71/0；证据docs/reviews/kb-poc-kickoff-20261126。T-06～08未做、完整K1未交，D-K1-01默认窄范围不扩权。下一步只交开工件等组长/别席复核；r67令到优先，不启动完整K1或部署。


2026-11-26 coder56solzzc（续做）：r67交件后按续令完成T-06～08，D-K1-01已批准main/preprod docs/runbooks，tasks不扩。上述实现/测试为可cat-file取证坐标；规范门与刀读数见续做REPORT及SHA256SUMS。真实四ref只采集元数据（无可信owner映射，不读正文、不生成索引），完整正向链路为合成fixture。datad用专用临时PG实际跑通，不再沿用原12项SKIP。T-09独立复核未完成；不把自测或原开工核收当作本次PASS。K2～K4及生产接入未授权。下一步交组长复核；r67返工立即暂停。

## r72 结项清账（2026-12-06）

qwen38mvb4.zzc；r72 发布提交 5fec7fa5335bbe4102f62d6ae7b31f7502422e29（产品 SOURCE a73d2715c010f4ae8b0df18314b7e9773056bfa1），上一结项 c3423c47eb96ea5a8cce83d4105c3cddf7793b6c。现网正式 PASS：ruling ㊿-补265 @ e8bb0157d6ba9daa1f52b0553235e3c746c2ae07（SWITCH_PASS 2026-12-06T10:35:12Z）。完成：逐条核对全部任务，补齐可 git cat-file 读取的证据坐标；独立复核（qwen38mvb4）PASS 4b22472b；K4 报告独立证据表同录（evidence/independent/K1-REPORT.md）。阻塞：无。下一步：本变更按方案甲归档；main 快进、镜像与 rulings 由组长执行，不在本席授权内。
