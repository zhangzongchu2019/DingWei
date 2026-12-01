# 方案

复用现有tabs Map、activate、closeTab及group-workspace section。保留独立页及其frame-ancestors none，不用嵌入iframe。Console handler追加惰性template和同源静态挂载脚本；只在用户打开页签后查询既有API，重复打开只激活现存tab。左栏入口放在Work platform链接附近，沿用现有链接样式和移动抽屉事件委托。

独立页与属性页使用同一feishuContactsFormHTML和mountFeishuContacts(root)，所有元素查找限定root；请求格式、同源credentials、nonce/owner认证、生成/撤销及失败清除旧码行为不变。code仅在对应DOM，不入URL/存储；关闭由既有closeTab移除整pane，不把未确认POST重发。表单挂载不设置轮询或全局监听器。

保留/隔离：不刷新邻页iframe、不改src、不动草稿，不新增后端接口、状态、权限或迁移。新属性页的生成与撤销仍使用FPM-008的接口与来源守卫。
