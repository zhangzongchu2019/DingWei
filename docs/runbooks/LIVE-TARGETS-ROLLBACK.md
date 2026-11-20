# 实时可协作名单：回退与静态配置同步

本件是发布 GO 的输入，不授权执行。只涉及名单能力；旧 release set 的其他数据库/协议安全闸仍分别满足。禁止为回退删除 0117、回改迁移账本、还原旧 PG 备份或删除审计。

## 为何不能只换旧程序

旧代码只在启动时读取 `DW_MCP_CONSENT_TARGETS_JSON`，不查询 0117。PG-only 修改不会生效；改运行进程外的 env 也不会更新既有实例。旧件恢复后没有“当下实时名单”保证，只能在冻结批准快照下短时运行。任何仍运行旧件的窗口，须停止名单管理写入；不能让新 Hub 单独编辑 PG 后声称旧 Hub 已同步。

旧空 env/空列表还有一项差异：若旧件没有启用已批准的自动无目标流程，它会出现手工目标输入。不能把新件的 `initialized=true,targets=[]` 直接当旧件的“没有配置”。只有旧件原本已批准的 `DW_EXTSEAT_GROUPS=1` 自动流程经实测保持时，才能使用空快照且仍保留无目标接入。不得为了回退擅自打开该功能。否则阻断新的 OAuth 入口，待前滚后恢复。

## 停、导出、核对、换、起

1. 由组长批准维护窗口。所有相关 Hub 停止新的 OAuth 开始/回调/兑换和名单 PUT；已有 bearer 的通信是否保留按发布 GO 批准的 ingress 规则决定。没有可用的精细入口控制时，可使用既有 `DW_R53_EXTSEAT=0`，但它会同时关闭外部 MCP，可用性影响须在 GO 写明。此处不提供或执行 nginx/systemd 修改。
2. 等待原 OAuth/选择/授权码最长五分钟 TTL 加运维时钟余量结束；不要删除状态记录模拟过期。冻结名单编辑后，确认没有在途名单写入。管理 GET 可供授权运维只读取批准快照。
3. 使用 active platform_admin 的人类 cookie 只读取得快照；不使用 Agent bearer。cookie 只放运行主机私有文件，文件不提交、不上传、不打印。下列是占位命令，`LIVE_ORIGIN` 与 `LIVE_TENANT` 须从批准的可信配置读取，不能取客户端参数：

```sh
umask 077
LIVE_TENANT_URLENCODED="$(python3 -c 'import sys, urllib.parse; print(urllib.parse.quote(sys.argv[1], safe=""))' "$LIVE_TENANT")"
curl --fail-with-body --silent --show-error \
  --cookie /run/private/console-cookie.jar \
  --output /run/private/live-policy.json \
  "${LIVE_ORIGIN}/api/console/platform/consent-targets/${LIVE_TENANT_URLENCODED}"
jq -e --arg tenant "$LIVE_TENANT" '
  .policy.tenant_key == $tenant and
  (.policy.revision | type == "number") and
  (.policy.initialized | type == "boolean") and
  (if .policy.initialized then .policy.revision >= 1 else .policy.revision == 0 end) and
  (.policy.targets | type == "array") and
  (.policy.targets | length <= 64) and
  (.policy.targets | map(.agent_id) | length == (unique | length)) and
  (.policy.targets | map(.full_name) | length == (unique | length)) and
  all(.policy.targets[]; .available == true and (.agent_id | type == "string") and (.full_name | type == "string"))
' /run/private/live-policy.json >/dev/null
jq 'if .policy.initialized then
      {(.policy.tenant_key): [.policy.targets[].full_name]}
    else {} end' /run/private/live-policy.json \
  > /run/private/old-consent-targets.json
sha256sum /run/private/live-policy.json /run/private/old-consent-targets.json
```

4. 若 GET 失败、租户不符、目标不可用、稳定 ID/名称不唯一、超过64、revision不明，停止；不能取旧 seed 或在线清单代替。若有不可用旧 ID，须在冻结前由管理员明确更新批准名单后重做快照，不能导出时静默删掉。initialized=false 的租户保留原手工模式；initialized=true 的空列表按上一节检查自动流程，否则继续阻断新 OAuth。
5. 导出审计由发布记录承担，GET 不宣称新增 PG 审计行。通过发布记录登记执行人、UTC、可信 tenant、revision、稳定 ID 集合、两个快照 SHA 和停写状态。配置内容只交受控部署配置，不把 cookie 或任何凭据混入快照。复读 GET 的 revision 和集合必须仍一致；任何变化重新停止并导出，不能混合两份快照。
6. 由 prodops 按批准的旧 release set 停/换/起，使用同一最新 PG 与完整0117账本；把上一步 JSON 精确同步至旧件的静态配置，按原有配置加载方式设置 `DW_MCP_CONSENT_TARGETS_JSON`。不把这个 JSON 当 env shell 脚本 source。多 Hub 必须逐个使用相同快照、重启并确认，不能保留未同步旧实例。
7. 在批准的测试身份上核旧程序启动、原迁移 digest 未变、名单快照对应、旧空列表没有回到手工输入，再按 GO 恢复允许的入口。若失败，保持入口阻断，不猜配置、不恢复旧库。旧实例在运行时无法自动同步后续 PG 编辑，所以编辑冻结须保持至全部前滚或另有批准同步流程。

## 前滚

恢复本片新程序后读取现存 PG policy/revision；已有策略不会被静态兼容快照 seed 覆盖，包括明确空列表。先验证新页面、旧页修订拒绝、无目标路径、PG故障不回退，再解除名单 PUT/OAuth 停止。不得把停机前的旧页当新批准。

## 可复跑隔离夹具及覆盖边界

```sh
python3 tools/live-targets/run-old-source-rollback.py \
  --old-ref 5248e813a11443f1f0a2948508337fd1e6ee5eec \
  --evidence-dir /data/ai-dev-data/local-run-artifacts/live-targets-rollback
```

脚本只创建本地 detached 工作树，固定旧源的 Go 测试进程调用实际生产 boot migrator、wireNewPlatform/wireR53 和 HTTP handlers，使用独立真实 PG、独立测试身份；0117 SQL 与账本保留后重入旧启动路径。验证：旧实例仍读旧静态值；PG-only 修改不可见；同步配置并重建实例后生效；已有实例不因外部 env 修改而变化；空列表的自动流程与未启用自动流程的手工反例。

这是固定旧源的生产代码测试进程，不是已部署 Hub，也不声称重建正式 release exe 或真实飞书验收。正式 GO 须使用实际选定的旧 release set 再核其他回退安全闸。脚本不会执行发布、连接现网或取本机真实密钥；旧代码及测试夹具均由 Git 提供。旧工作树如出现改动会保留并失败，不强删。
