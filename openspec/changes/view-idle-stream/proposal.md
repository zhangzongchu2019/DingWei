## Why

业主报告 macOS Safari View 页空闲后仍能发送消息，却收不到实时输出，重新打开才能看到历史。现有 Hub 仅发浏览器不可监听的 SSE 注释，页面只依赖 open/error，没有最后收帧时间守卫。本变更用命名心跳与客户端活性检测恢复半开连接，保持既有游标补缺和去重语义，不以本地模拟替代 macOS 现场确认。

来源：组长 S-VIEW-IDLE-STREAM-20261126 派单；基 r66 SOURCE 22887ead7f0a0ebe3721e6e5204291bb8bf94a6e。

## What Changes

Hub 每30秒在原注释心跳内增加命名 heartbeat；View 透明转发且不把控制帧计入成本；renderer 超过90秒无可见帧则关闭并按现有退避带 after 重连，恢复焦点／可见及发送前后复核；双引擎实闲置与丢帧不断连回归。

## Impact

仅 Hub SSE、View 转发、renderer、相关测试与规格。无版本/迁移/helper改动；不并入r66、不部署。命名心跳不带id、不占业务序号、不清完整性告警；managed mux 由父页协议管理，本守卫不得创建第二条EventSource。

## 待确认假设

尚无现场网络记录证明 macOS 的故障就是半开；源码缺口及可控代理复现分别报告。仓库nginx配置不是现网配置证明。


## 现场假设补记（HTTP2）

组长转prodops证据不支持把nginx3600s空闲超时直接定因；本地H2静默半开可以复现而普通3分钟闲置不能复现。原macOS Safari断点仍未知，业务过滤或渲染异常未被排除；帧持续进入JS但渲染失败不在无帧守卫覆盖内。待组长安排独立复核和原机事件/console复测，未授权部署。
