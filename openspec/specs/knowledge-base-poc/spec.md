# 知识库隔离 PoC 基线

## Purpose

本基线把既有知识库接口与尚未接线的隔离 PoC 明确区分，目的是防止路径候选过滤器或文件子串检索被误当成具备授权、强类型元数据和检索审计的生产知识库。涉及 datad 接口事实与本机 PoC 文档，不影响既有服务运行或任何部署配置。

## Requirements

### Requirement: KBK-BASE-001 未接线的 PoC 不宣称生产能力

仓库 MUST 区分既有 datad KBProvider 与隔离 PoC；本机接口草案或纯路径测试通过 MUST NOT 被解释为内容安全、用户授权、完整索引代际或生产接入已经完成。

#### Scenario: 检查 PoC 入口

- **WHEN** 检查开工骨架及服务注册
- **THEN** 不存在本 PoC HTTP 服务、采集后台或 helper 工具接线，现网与既有包不受影响
