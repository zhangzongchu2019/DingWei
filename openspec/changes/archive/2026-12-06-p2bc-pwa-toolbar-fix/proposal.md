# Why

P2bc候选组合包含P2a积压面板，打断原PWA工具栏与panes紧邻的插入锚点，导致安装和更新控件走fixed兜底，窄屏关闭按钮越界。相同环境main基线三项通过而候选失败，必须修复组合回归，不能当作既有观察豁免或只调整测试预期。

# What Changes

- 复用r71已验证的tabs独立锚点及真实Console保护测试，两份Go文件逐字节一致。
- 不改CSS、无tabs页面的兜底、积压功能或授权与ACK路径。
- 在新SOURCE重跑相关回归与完整门，保留旧红和基线原文。

# Source

业主/组长request_id49745281追加：基线绿则修复后交；上游修复3b8bd09f33403c02d8b4ca41b31465daddf8903f；本支旧SOURCE5c1c9cc6；main基线1d5941bc。
