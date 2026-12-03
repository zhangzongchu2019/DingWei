# helper-reader-strframe Specification

## Purpose
本变更把 Claude 管道对单一列表字典形态的假定改为兼容原生内容多形态与逐帧隔离，目的是防止单个异常帧终止整个 reader 并吞掉之后的真实结果。涉及 helper Claude driver 与回归测试，不影响 Hub 授权、回执代次和部署版本。

## Requirements

### Requirement: HRF-001 逐帧隔离与无正文诊断
Claude reader MUST 独立处理每一输入帧，解析或处理异常 SHALL 只计数并限频记录异常类名，不记录正文或异常文本；之后的真实 result MUST 继续正常处理。
#### Scenario: HRF-S001 异常帧后真实结果
- **WHEN** stream_event 内部形态错误或 JSON 无效，之后到达真实成功 result
- **THEN** reader 不退出，异常被计数，真实投递终态仍写入 done

### Requirement: HRF-002 内容形态兼容且不伪造回执
user 与 assistant 的 content MUST 容忍字符串、单字典、混合列表；未知形态 SHALL 安全跳过且不影响后续块。字符串工具 ID 以外的值不得操作 pending 集合。user 摘要字符串 MUST NOT 合成 admission 或终态。
#### Scenario: HRF-S002 字符串和混合块
- **WHEN** user 摘要为字符串，assistant 为文本字符串或含未知成员的混合列表
- **THEN** 不拒绝合法字符串，assistant 文本正确保留，user 摘要不产生 ACK，后续 result 正常处理
#### Scenario: HRF-S003 字典与未知形态
- **WHEN** content 为单工具结果字典、文本字典或未知非容器值
- **THEN** 已知字典正常处理，未知值安全跳过，reader 继续运行

### Requirement: HRF-003 自动压缩证据边界
自动压缩风险评估 MUST 使用隔离真实 CLI 的普通输入实测并保存原始帧，版本、合成 provider 与未触发尝试 MUST 明示；若观察到自动压缩后非 replay 字符串，SHALL 即时上报升级判断，不等候交件。
#### Scenario: HRF-S004 未观察到危险字符串
- **WHEN** 本机特定版本记录到 trigger=auto 边界但没有非 replay 字符串
- **THEN** 报告仅陈述本次观测，不推断现网不同版本没有风险
