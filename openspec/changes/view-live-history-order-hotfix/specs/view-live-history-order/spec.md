## ADDED Requirements

### Requirement: 历史与实时事件按世代顺序显示

View renderer MUST 保持历史事件先于其后的 Hub 实时事件，即使历史数据在实时流建立后加载、两者属于不同 generation，且事件没有 timestamp。epoch 字符串是不透明标识，不得依赖其词法顺序。

#### Scenario: 跨 generation 且没有 timestamp

- **WHEN** 旧 generation 的历史事件无 timestamp，随后新 generation 的实时输入和回复也无 timestamp
- **THEN** 时间线仍将旧历史置于新输入和回复之前，实时回复保持在新输入之后

#### Scenario: 撤掉 epoch 分桶保护

- **WHEN** 移除 history 与 Hub epoch 的稳定顺序分桶，并恢复仅按首次观察次序分配 rank
- **THEN** 上述正式回归必须在时间线顺序业务断言上失败
