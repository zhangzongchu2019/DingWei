# S-FEISHU-ADDR-A 交件（待独立复核）

授权：组长2026-11-24T23:33Z S-FEISHU-ADDR-A，方案稿fd6a09c83；仅A与窄AMR，B仍不写码。基线 `434e151837100ff262ccfa994677940f6bafb2da`，分支 `coder56solzzc/feishu-addr-a-20261124`。r64b冻结分支不动，无部署/真实飞书发送/升级/main推送。

提交分离：规格5645585e5；产品948a7d50c；测试819c902d4。首轮产品/测试源锚819c902d4；追加R10预期修正16622d1cf，最终门源锚为16622d1cf，后续仅本报告/证据/规格进度追加；完整坐标在evidence/COMMITS.json与SOURCE-AUDIT.json。版本仍0.2.3.45，helper、VERSION、internal/version与基线零差异；无迁移与新回执协议。

## 最终行为

可信原生私聊在已有选择符/身份及路由检查后、进入信封的持久化/准入前，由Hub生成固定说明＋闭合text fence＋完整三段回发地址＋原业务正文。选择符已剥离，不把选择符拼回正文。相同规范头不再次添加，不删除用户原文本；如果用户正文自己引用其他地址/头，仍如实保留，不据正文生成身份。

地址取实际SenderOpenID、路由确定的key/owner域与已使用的bot映射；校验信封From/To域、sender、bot一致与严格三段ASCII语法。只对可信原生入口、personal且chat entity与sender精确一致、规范text JSON生效；群聊、FCS转发、非文本/合并转发形状、伪造来源、缺失/错误域、系统路由均不加私聊头。转发正文里提到的原作者不是身份依据；本单没有把群聊/中继伪装成私聊。

普通selector、默认、prefix/member等原生入站调用共用包装函数；sticky在重新核对当前身份/选席之后调用；FR1在HMAC前调用同一正文渲染函数。Header进入持久信封和真正WS Body，旧helper无需理解新meta或升级，原指南/附件装饰仍保留业务文本。完整地址只可用作已支持版本的send目标；.41本地外发拒绝与.44/.45外发unknown仍保持原行为，不能因本件上线就宣称B已解决。

FR1新operation的HMAC覆盖完整规范正文，SQLite落同一正文，重放/补账/物理准入仍比较落盘信封和签名。稳定operation ID计算抽为共享函数（与原PG算法逐字等价），读取已冻结operation；只有旧HMAC精确匹配原正文才保留升级前旧正文，不把旧记录临时加头。读取结果不明失败关闭，继续由Decide的域/正文冲突保护裁决，不另建投递或改目标。增加一次按稳定operation ID的PG读取，无迁移。

AMR只将严格完整三段 `ou_/oc_` 外部地址的内部井号遮罩为**扫描输入**，业务正文与IPC meta不改。地址本身不生成候选/失败通知，不挡原路回程；后续和紧邻的@真实提及、正常#选择符仍进入原解析器与权限门。不增加fanout，不关闭正文AMR，保持02293aa9/c6c263bc3301裁定。

边界：前面必须是空白/明确标点边界；后面不得再有#第四段或连入名称。缺段、四段、名字内嵌、邮箱内嵌、全角井号、非ASCII/控制字符等不被宽泛吞作外部地址。正确闭合fence原规则不变。**不修邮箱的既有AMR词法**：例如旧解析器可能把user@example.com中的@example.com当候选；本件对该输入扫描串逐字不变，正式用例钉原结果，不能把“未吞邮箱”表述成“现有邮箱不会触发提及”。范围内地址语法限512字节，超界不当作完整literal。

## FR 对照与撤修

|判据|正式用例|对应撤修刀|
|---|---|---|
|FRA-001 可见头/保留正文/一次生成|TestFeishuReturnAddressTrustedBody、DispatchPaths|K01、K11|
|FRA-002 可信私聊/转发/域/严格语法|TrustedBody各负格、LiteralSyntax|K02～K10|
|FRA-003 新旧FR1 HMAC/落盘/回放/补账/读取未知|FR1CanonicalAndLegacy、FR1ReadFailure、原FR1套件|K16～K20|
|FRA-004 地址回显/后续真实提及/正文不变|AMRLiterals|K12、K13|
|FRA-005 邮箱/Markdown/选择符/畸形边界|AMRAmbiguityUnchanged、AMRLiterals|K14、K15|

20刀使用现有文件的Go overlay隔离，不改实际工作树；每刀要求替换次数恰好1、非零退出并出现对应业务红句，编译红不算。MUTATIONS.py可在独立检出重跑。无目标串的自检确在执行go test前抛错，记录为rejected_before_execution；恢复命令不用overlay，全套新增用例回绿。逐刀rc/红句、修改后sha在evidence/knives/MATRIX.json，各原始run.log随件。

## 旧测试删改面

未删除旧测试函数或失败断言。6份旧测试原/新失败断言数分别57/57、2/2、35/35、61/61、5/5、5/5；数字只是机械辅助，具体逐行对照见evidence/TEST-CHANGES.diff.gz。

- feishu_reply_route_test.go：测试journal原先只按inbound ID散列，改为与真实PG一致的domain＋inbound稳定ID；所有对应GetOperation调用同步。4条裸正文读取/比较改为精确“地址头＋原正文”；原签名、权限、单投递、replay、补账断言保留。
- feishu_sticky_lane_test.go：识别plain消息的条件从裸正文改为精确规范正文，保留并发顺序/目标/代际核。
- feishu_sticky_test.go：3条裸正文比较更新为规范全文，保留状态代际、跨owner拒绝与unknown不盲重投断言。
- newplat_feishu_inbound_test.go：4条读取谓词（含泄露探针）改为完整头＋原文，原To/域/权限断言保留；群聊裸正文预期不改。
- r14_disabled_compatibility_test.go：私聊预期增加精确头，群聊仍原正文；mirror_control动作与r14 metadata禁止项保留。停用sticky不等于停用本次可见地址能力。

- r10_disabled_compatibility_test.go：与R14关闭态相同，私聊两格增加规范头，群聊、mirror_control与r10 metadata禁止项不变；此为初轮完整m8暴露的旧预期更新，单独测试提交16622d1cf。

## 门与证据边界

正式门读数、SKIP与首轮记录在下方最终门记录。所有测试UID1001；环境为白名单（不继承SH_*/DINGWEI_*）、隔离HOME、lock venv前置、短TMPDIR、PG strict=1/skip_ok=0。TEST-TOOLCHAIN.log仅为测试工具链（Ubuntu/usr/bin/go1.22.2、Python3.12.3），未做发布构建或产物。本件不抬号，不声称本地go测试就是官方发布复打。

真实飞书LIVE-A-01（来信模型看到完整地址）、LIVE-A-02（保持/去fence回显与真实提及）、LIVE-A-03（原生FR1回复与重连）具名SKIP：尚无组长真实发送/部署窗口。Go用例使用隔离本机Hub/WS、合成飞书元数据与测试PG，不访问现网。B的真实API回执不在本单。

### 首轮记录不隐藏

- focused.log：最初3条歧义用例把既有邮箱/缺段行为误写为零候选；修正用例预期，不改产品。随后用434e1518原AMR文件overlay实跑歧义探针rc0，证明保留的是原行为；正式恢复44/0。
- feishu-compat.log：原飞书测试按裸正文找帧，首次红；精确更新为头＋原文并保留原约束，feishu-compat2.log rc0。
- full-go-attempt1.log（大日志为.log.gz）：首轮完整Go仅R10两条关闭态用例仍用裸正文，故两格及父测试红；产品未改，单独追加16622d1cf修预期，r10-restored rc0。其他三包首轮均pass。
- run-build-tests-attempt1：完整脚本rc0；最终源锚另跑同一完整脚本，避免把测试追加前读数混作最终门。

## 最终门记录

源锚16622d1cf2263b7df9cab225e8f05b2224fc4cc7，UID1001/隔离HOME/白名单ENV/lock venv/短TMPDIR/PG strict。

|门|rc|读数|
|---|---|---|
|完整run-build-tests|0|claude与codex各1344/1344，inventory99；Python27/shell2与所有前后置门完成|
|cmd/workpulse整包|0|309通过／8具名SKIP|
|internal/m8整包|0|1793通过／45具名SKIP|
|internal/store整包|0|717通过／5具名SKIP|
|internal/feishureply整包|0|18通过／0 SKIP|
|上述四包同一完整命令|0|合计2837通过／58 SKIP／0失败（计入subtest）|
|OpenSpec1.16 strict all|0|66/0|
|新增用例恢复|0|7个顶层，含subtest共44/0|
|20把撤修刀|逐刀1|20/20业务红，所有替换次数=1，非编译红；恢复44/0|
|不存在目标串自检|执行前拒绝|rejected_before_execution，未跑Go，非空转刀|

Go最终整包耗时674.91s；完整helper门549.78s。具体UTC/命令/源锚/ENV在evidence/*.json，SKIP逐名见SKIPS.md与GO-SKIPS.json。最终只有上述一次干净整包读数作为门，首轮/恢复探针不混算全绿。
