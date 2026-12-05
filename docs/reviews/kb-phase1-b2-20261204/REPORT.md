# KB 一期 B2 交件报告（镜像与采集器机制；真实语料准入待 B5／组长裁定）

承办：qwen38mvb4.zzc。分支 qwen38mvb4/kb-phase1-20261203。基 main 1d5941bc（B1 冻结 bb0c3677 之后）。只读现网、不部署、不开凭据；开发机实现。组长批准信 delivery dw-dlv_06ce7addd99e6f368db3cd27573ecf47（D-2 四钉值＋D-3 甲）。

## 1. 已交机制（合成语料全绿）

| 切片 | 提交 | 内容 |
|---|---|---|
| 钉值＋体量 | 172fe2362 | B2-PIN-LIST.md 批准登记＋四 ref bare 镜像体量实测（配额依据） |
| 切片1 D-3 | 1c4603ea5 | rulings docs/runbooks 白名单扩展（policy kb-poc-path-v3）＋D3 测试＋撤修刀 |
| 切片2 镜像采集 | fd93c4520 | mirror.go（可信制备／受信源刷新／D-6 只读探测）＋collector.go（整代 Sync、有界重试、失败/缺 ref 保旧代 suspect）＋Builder.MarkSuspect＋6 测试＋3 刀 |

- 镜像制备：fresh 私有 0700 sandbox（/tmp 下，沿用 PoC guard 模型）、bare init、config 规范成 guard 白名单形状、按钉值 OID fetch（--no-tags）、逐 ref rev-parse 核钉、删 FETCH_HEAD、 prune tags、gc、NewGitReader guard 终核。
- 运行中不凭服务账户偷 fetch：Source 在制备时由可信操作者固定；Refresh/ProbeTips 只用该预批准源，不发现/提升凭据；GIT_TERMINAL_PROMPT=0。ProbeTips 是只读 ls-remote，不 fetch。
- 整代语义：tip 变化才重建该 ref；失败/缺 ref 不覆盖旧代，Builder 标 suspect；不混 commit（每 ref 独立钉值 reader）。
- 门：internal/kbpoc 整包 PG strict rc0（25.648s）；go build/vet rc0。
- 刀（红在业务断言，还原绿，证据 evidence/knife-*.log）：D-3 扩展撤除→rulings docs/runbooks 拒；缺 ref MarkSuspect 撤除→旧代变 active；失败分支 MarkSuspect 撤除→旧代变 active；MarkSuspect 本体置 active→两测红。

## 2. 体量实测（配额依据，详见 B2-PIN-LIST.md §6 与 evidence/b2-mirror-sizing）

四 ref bare 镜像 98523 对象／237.24 MiB／du 239M；候选合计 2409、跨 ref 去重 2150 blob／20678527 字节（≈19.72 MiB）；ls-tree＋过滤 309 ms。建议 datad 宿主初始配额 2 GiB（供 prodops 核定）。

## 3. 🔴 真实规模重建发现（B2→B5 边界，待组长裁定）

用真实四 ref 语料＋开发期 curator Meta（D1/restricted/doc，内锚＝ref/commit/path/blob）跑 RebuildRef：**四 ref 全部 KBK_ADMISSION 整代失败**（evidence/realscale-readings.txt）。制备 25.1s、峰值 RSS ~78 MB。

闭标签诊断（evidence/realscale-diagnose.txt，逐候选过既有 AdmissionGate.Check＋MANIFEST schema，不回显命中值/路径）：

| Ref | 候选 | 通过 | KBK_CONTENT | manifest_parse | manifest_schema |
|---|---|---|---|---|---|
| main | 1039 | 399 | 625 | 2 | 13 |
| preprod | 53 | 15 | 38 | 0 | 0 |
| rulings | 117 | 31 | 79 | 0 | 7 |
| tasks | 1200 | 329 | 871 | 0 | 0 |

合计 2409 候选中 1613（67%）触 KBK_CONTENT，22 件 MANIFEST parse/schema 不符。

成因（两层，均属 B5 范围）：
1. **内容 gate 用的是 PoC 通用启发式**（contentSafe：控制符/PEM/赋值-bearer-URI 凭据形状/高熵 opaque 词），未接真实批准词表。真实 runbooks/design 含大量示例令牌/ID/混合大小写串，通用启发式大面积命中。冻结设计 §10/§22.5 与 ctx 明写「B5 内容 gate 接真实词表」「机器判形状、人判实质」，B5 风险项即「内容 gate 误拒（fail-closed 方向）」。
2. **RebuildLocal 全有或全无**：任一候选文档准入失败即整代 ErrAdmission（PoC 小合成语料皆 curated 通过，故未暴露）。真实异质语料下，67% 拒收⇒任何 ref 都无法成代。

## 4. 待组长裁定项（不擅自改冻结缝语义）

ctx（openspec/changes/kb-phase1-impl/design.md 第 52 行）：「本件不引入新错误码、新状态或新接口；如有新增须先补 Requirement」。冻结 §22.5 的拒收反馈模型（逐文档 rule_id/category/policy_version）语义上指向**逐文档拒收并排除**，而非整代中止；但 PoC RebuildLocal 实现为整代中止。两者张力需裁定：

- 问1：真实语料内容准入（接真实词表＋人判＋MANIFEST schema 适配）确认归 B5，B2 只交镜像/采集机制？（承办建议：是）
- 问2：RebuildLocal 对**准入拒收文档**改为「跳过＋闭标签计数入 Stats/审计」，保留整代原子发布与**系统/完整性失败仍整代中止**——是否批准此最小忠实适配（需先补 Requirement）？还是维持整代中止、由 B5 curator 预先剔除拒收文档后再建代？
- 问3：若批准问2 的跳过语义，Stats 增「拒收计数（闭标签）」是否需补 Requirement/新字段评审？

裁定前 B2 机制件冻结于 fd93c4520，不改 RebuildLocal/contentSafe 语义。真实规模「成功成代」读数待 B5 内容 gate 落地后补。

## 5. 围栏

未碰现网、未部署、未开凭据；C1/C2/C5 候 prodops（12-05T12:00Z）；现网相关部分未动。产品改动仅 internal/kbpoc（policy/mirror/collector/generation MarkSuspect）＋测试；datad/kb.go 未改（query provider 接线归 B3）。
