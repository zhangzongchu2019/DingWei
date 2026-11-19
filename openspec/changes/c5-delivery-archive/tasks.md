# 任务

- [x] T-01 短设计：proposal／design／specs（c5-delivery-archive 能力最小基线＋context）／tasks；基线 5248e813 实读状态机、消费方审计、状态栏机制、迁移号；openspec strict rc0。
- [ ] T-02 与组长对口径：裁定 PM01～PM05（载体、状态栏口径与回退显示降级、0078 对号、运维面、手工升级 cutoff 时刻来源）；冻结后定实现期限。
- [ ] T-03 0078 迁移＋账本断言＋model 字段＋store 归档工具（dry-run／apply／batches／归档集查询）（C5A-001／002／007）。
- [ ] T-04 Console platform-admin 面板＋三 API＋archive 动作门＋审计（C5A-002）。
- [ ] T-05 inbox_lag 转发扣减＋map 过滤＋deliveryStatusForSender archived phase（C5A-003）。
- [ ] T-06 回放出口改写＋渲染器 archived 标签／unknown 排除／看门狗 untrack＋新浏览器套件与 runner 登记（C5A-004／005）；md-render-core 若改照 sha 回写流程。
- [ ] T-07 格 G1～G13（含旧 SQL 兼容格、浏览器刷新重连格、升级资格门与来源复核格；PM05 若裁并入丙加 G14）。
- [ ] T-08 刀 K1～K8：编译 0／业务红／还原绿，逐把原日志（K1 删范围条件必红为派单必核；K8 删资格门必红；丙若并入加 K9）。
- [ ] T-09 门：m8 全包 -count=1 落文件、全量浏览器 runner、run-build-tests、openspec strict、focused race、迁移账本；负载限额按组长令。
- [ ] T-10 REPORT＋SHA256SUMS＋VERIFY（含披露：helper 自报事实、256 截断、回退显示降级、回放触点）；交件报分支＋tip＋门读数，组长终审。

## 交接记录

- 2026-11-19T15:01:50Z，qwen38mvb4.zzc，commit（本提交）：完成 T-01 短设计（openspec change c5-delivery-archive，strict 见 docs/reviews/c5-delivery-archive/evidence/）。阻塞：无；待组长对口径裁定 PM01～PM04 与 0078 对号、确认分支名 qwen38mvb4/c5-archive。下一步：T-02 冻结后按裁定期限实现；与 DEDUP-A（PM02 会审、R1 裁定）并行待命。
- 2026-11-19T15:22:23Z，qwen38mvb4.zzc，commit（本提交）：按组长 14:44:07Z 确认信修订 cutoff 口径——分支／基线已确认；新增 design §4.1 读法（资格门 session_endpoint.version 逐字＝0.2.3.41；源一 Hub 驱动升级审计 confirmed ts 服务端复核；源二手工升级宿主 launcher 连接日志首条 .41，Hub 不持久版本切换时刻如实披露）；proposal A1 改写＋PM05 新增；spec C5A-001／002 修订＋S011／S012；G13／K8（丙若并入加 G14／K9）；context 补读法基线。只读勘察坐标均按基线 5248e813 实读（helper 自报坐标以现网 0.2.3.39 包为锚）。阻塞：无；待组长裁 PM01～PM05。下一步：T-02 冻结后实现。
