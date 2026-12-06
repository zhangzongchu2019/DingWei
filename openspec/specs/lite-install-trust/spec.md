# lite-install-trust Specification

## Purpose
本能力约束 lite 外部 helper 的安装与信任边界：安装入口只执行同 SOURCE 内嵌验证代码、TOFU 默认 A 与固定根 0444／trust 0700、签名与包完整性硬门、本地文件安全、干净源码与资源边界。由 ext-helper-lite-l01 变更归档形成；不授权同源替根、不执行未验证包内代码、缺工具诚实退出。

## Requirements

### Requirement: L01-001 首次信任与加固入口
安装入口与发布页 SHALL 明示首次信任下载源、源失陷时首次安装不设防；可选入口 MUST 在执行下载脚本前核独立可信公告摘要。

#### Scenario: L01-S01 加固摘要错误
- **WHEN** 下载入口摘要与独立公告不一致
- **THEN** 不执行该脚本，不创建安装结果

### Requirement: L01-002 固定根与签名硬门
安装器 MUST 用既有trust/root.pub验签，首次才采TOFU根；根0444且目录0700，不静默替换。canonical JSON须拒重复键；Ed25519不通过或验证工具缺失均拒绝。

#### Scenario: L01-S02 同源替根
- **WHEN** 已固定A根后同源入口携B根与B签名
- **THEN** 不按B验证通过、不安装新版本，A根不变

### Requirement: L01-003 包完整性与准备边界
安装器 MUST 在任何包代码执行或版本安装前校验签名catalog的包SHA、原manifest及平台/版本/lite profile；只准备版本目录，不启动CLI/服务或修改current。

#### Scenario: L01-S03 外层包被改
- **WHEN** 包的gzip外层被改但内容manifest仍自洽
- **THEN** 因签名摘要不匹配拒绝且无新版本安装结果

### Requirement: L01-004 本地文件安全
安装器 SHALL 串行写入本席私有安装目录，拒符号链接、不安全权限/属主、已有目标和部分固定根状态；失败保持旧根、旧版本/current。

#### Scenario: L01-S04 安装根为链接
- **WHEN** ~/.dingwei-lite是指向其它目录的符号链接
- **THEN** 不跟随写入，清楚报告拒绝

### Requirement: L01-005 干净源码与资源边界
lite包与安装入口 MUST 从干净Git SOURCE按允许清单生成，排除key/env/凭据/状态；下载有大小/时限上限且无代理/重定向/凭据，缺工具明确退出，不安装系统包。

#### Scenario: L01-S05 缺验签工具
- **WHEN** OpenSSL不存在或不能验证公开Ed25519能力向量
- **THEN** prerequisite_unavailable，未安装或执行包代码，不尝试装工具
