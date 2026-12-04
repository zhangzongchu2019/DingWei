# guide-staging Specification

## Purpose
本变更把真实驱动边界夹具从继承外层构建协议改为显式绑定所测驱动协议，目的是消除跨适配器轮询时的假超时并保留原业务期限。涉及 sessionhelper 测试与构建验证，不改变 helper 产品协议、账本接口或部署行为。

## Requirements

### Requirement: 真实驱动边界夹具必须绑定对应协议
构建 MUST 在两种外层 profile 中执行全量测试；注入真实 Claude 或 Codex 驱动的边界夹具 MUST 显式选择同种适配协议，不得借助另一驱动的账本接口。

#### Scenario: 延迟写帧仍正确消费 guide
- **GIVEN** Claude 首帧已写入且原生接收已确认，flush 人为延迟 80ms 跨越适配器轮询
- **WHEN** 在 codex 或 claude 外层构建 profile 中投递首个业务输入
- **THEN** 原有 2 秒内 guide 被消费，第二个业务帧只含第二份正文，guide 本身不产生独立回合

#### Scenario: 撤掉协议绑定必须业务红
- **WHEN** 撤掉 Claude 夹具显式协议绑定并在 codex 外层 profile 执行相同延迟场景
- **THEN** guide 未被消费的业务断言失败，不得以编译错误、缺依赖或放宽期限代替验证
