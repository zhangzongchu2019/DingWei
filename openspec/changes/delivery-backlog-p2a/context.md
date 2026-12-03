# 实施上下文

基线 1d5941bc690182d7c54250833e665229f9614cb5，产品树等同 r70.1。新main推进后合并，联系人身份字段实施令到达时在安全点提交推送并暂停本单。

代码：internal/model/receiver_backlog.go 七字段；internal/store/delivery_backlog.go 只读聚合；internal/m8/receiver_backlog.go 验证/合并/Console接口；ACK/cap/status入口复用现有文件；tools/sessionhelper/sessionhelper/app.py/inbox.py/driver_adapter.py/outbound_receipt.py/outbound_recovery.py/send_dingwei.py；既有 tests/test_delivery_status.py 内新增用例，不另造测试库存或允许清单。Console 模板 internal/m8/console_auth.go；相关双引擎套件 view-service/console-receiver-backlog-regression.js 已登记全量runner。

环境：官方 Go1.22.2、锁定 Python、OpenSpec1.16.0、Chromium/WebKit。测试剥继承 SH_/DINGWEI_、独立HOME/数据库/回环监听/短TMPDIR；不使用在线helper/现网库或凭据。没有新增权限、schema或版本号。源码只经Git。
