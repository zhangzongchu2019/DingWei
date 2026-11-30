# Design

## EAF-001/002 范围和匹配
external_target_fast.resolve_external_target仅接收本helper recovery capability中的targets。外部条目按既有公开两段名字语法识别：短名_AGnn或短名_EX32hex，加ex14hex属主。按full、点前short、AG后缀、已有可信display_name精确匹配；ASCII忽略大小写，显示名NFC。按稳定ID与canonical full去重，唯一返回ID/full，多个target_ambiguous及候选full、总数/截断说明，零个target_not_found。没有全局名单、presence查询或网络查询。

## EAF-003 兼容路径
原queue.submit先执行，已有请求、旧full（含离线缓存）及内部地址成功即原样返回。显式dotted full与#传输地址保留原错误结构，不改旧路径。仅缺少新别名时在收到的外部目录中精确补全；ou_/oc_开头但符合外部Agent名字的短名不误走飞书接口；显式飞书地址不变。

## EAF-004 持久绑定
queue.submit只新增可选resolved_binding参数，在原责任事务内固定ID/full，原始输入继续参与摘要。同request ID优先读已有记录；显示名含空格的旧件重查仍用原摘要，不重新选人。原outbound_target建表、update_peer及aliases[:2]写法不动；新函数不写此表，不将短名/display插入索引。

## EAF-005 门和发布
基main edb83a83，新分支独立交付。四形态/歧义/目录外/旧full/内部行为各有真回归及业务红刀，固定SOURCE跑完整构建两profile与strict。无Hub改动，因此不触发另加Hub整包门。仅给包内容和版本位建议，不构建/上传/安装升级包，不携带凭据、env或私有状态。
