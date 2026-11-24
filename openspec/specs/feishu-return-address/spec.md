# feishu-return-address Specification

## Purpose
本变更把飞书回发地址从只在信封来源字段可见改为由可信 Hub 入站路径准备模型可见的规范文本，目的是让旧 helper 无需升级也能提供完整发送地址。涉及飞书入站、FR1持久正文及AMR词法模块，不影响外发确认和helper版本。

## Requirements
### Requirement: FRA-BASE 保留既有信封来源
Hub SHALL 保留既有 From/To 与权限、FR1物理准入边界，不能以可见正文代替身份认证。

#### Scenario: FRA-BASE-01 不可信正文
- **WHEN** 普通正文自称飞书地址或helper传来类似字段
- **THEN** 不从该文本构造新的可信私聊身份
