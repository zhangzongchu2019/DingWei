## Context

r63 eb1d47a6有header/main/composer三项，.app为auto 1fr auto。MOBILE-2隐藏Console iframe内header，却留下三轨。main占auto，composer占1fr，composer内输入仍在其顶部：页脚盒底虽贴底，输入实际浮空。因此仅检查footer.bottom会漏检。

## Decisions

body.console-view .app改为minmax(0, 1fr) auto，与剩余main/composer两项匹配。独立页仍三轨；不取消隐藏标题栏，不改sticky、权限、可视高度变量或手机间距。判据测composer-inner.bottom + footer padding-bottom与iframe视口底的差（≤2px），同时测footer底、外壳到iframe高度链、长历史真实滚动和横向溢出。保留原底部18px/5px设计留白，不以position:fixed覆盖历史。

## Verification

生产Console模板＋renderer原字节，HTTP依赖仅用本地合成fixture。三宽×短长×嵌入/独立，提供原发布锚/r63/修后/撤修矩阵。PNG只记录sha256和尺寸，不在对话打开。新脚本已注册统一runner。完整门读数见docs/reviews/r64a-composer-float-20261124/REPORT.md（交件时补齐）。

## 历史补查

r63与81b的startApp均主动await loadSessionHistory；本修不改history产品路径。正式回归增加首屏Network HTTP200和短内容上滑请求before参数，另加删bootstrap负测。r63没有MOBILE-2的上滑入口，其同格使用原可见分页按钮作旧行为对照；当前与修后均实测wheel/touch事件。现场第二张截图的数据保留范围仍待真实HTTP聚合证据，不将本地mock当现网响应。

## 补充二：有界初屏补足

来源dw-dlv_c081ace7da2a3d59e0fa827ce48003e0，现场聚合由组长转prodops：两席首屏HTTP200、100事件；qwen为97状态＋3工具，k31为94assistant片段＋6状态，均100个agent_capacity gaps。当前新增fillInitialHistory仅在初页成功且输入授权完成后后台执行；正文计数读取当前阅读投影里的非空用户/助手正文，不计工具、状态、缺口提示，不以原始事件条数或当屏像素数代替可读正文区。每回合94流片段通常只形成一个正文区，按回合分组不改。

初次请求起8秒预算（约束后续发页及可取消网络等待，无法抢占浏览器同步渲染），最多5总页，单请求2.1秒覆盖headers与JSON body。停止于20正文区、无旧页、游标不前进、初/续页失败、预算或用户时间线交互。只读GET重复仍走原event_id去重。不会自动耗尽9436个状态事件；若前500原始事件仍无正文，保留上滑，语义分页索引应另单。

r15原短页夹具扩成五个背景稀疏页后再测原手动101游标；tap／方向／空页／幂等等断言保留，唯一请求序列断言从latest,101扩为latest,501,401,301,201,101。原首屏失败提示断言检出初次失败后被SSE游标误触发补页，产品已加initialHistoryLoaded成功门；未删旧错误语义断言。

## 补充三：相邻缺口合并

组长要求dw-dlv_5fac708e56a290254596f81dae1de9dc。r63和81b对gaps数组都是每页一次提示，但每个实时_history_gap可以各插一行，属于既有行为；有界自动补页会另增加跨页堆叠。给两种生成点增加history-gap-notice标记并记录来源条目计数，在原timeline MutationObserver中合并直接相邻的标记，再刷新首元素观察；有可见节点隔开则不跨越。保留首个节点和文字，合并来源计数（允许重复，不对外展示唯一缺口段数），不删历史事件或改变缺口事实。DOM回调再入时无新合并即稳定。单页100gaps、实时100条、五页纯控制、正文隔开四格及撤合并刀均独立登记新套件；旧版同形读数分别1、100、5、2，修后1、1、1、2。

## 最终测试适配与来源

未选格首轮60/62，timeline/epoch旧脚本等按钮可用时已被默认自动补页读尽。原字节脚本＋81b renderer均rc0；测试18ed77b1e添加默认自动场景，并在首个响应前真实点timeline暂停后台补页，再用原HTTP/wheel路径验证手动场景，旧assert表达式保留。Go/helper在4b79ff024完成；与18ed只差两个浏览器测试文件，产品/Go/helper相同。最终全62套rc0，Go/canonical/WebKit/strict均收齐；报告不把独立复核或真实手机目视说成完成。
