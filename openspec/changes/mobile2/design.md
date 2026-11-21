## Context

基线 eb1d47a6；393×852 DPR3 WebKit，PC1440×900。第10项先独立产品提交，其余产品与测试分提交。

## Decisions

1. M2-001：PC 状态栏保留；窄屏只显示异常细提示。原文件、截屏、终端切换、未知条目入口移入“更多”，不删除功能；时钟、主题、解锁入口在窄屏隐藏。告警只读现有事件/注入/资源状态，不授予权限、不接管自动重连。
2. M2-002：没有人工存储时跟随系统且不把系统默认值写成手选；既有广播与存储手选优先。
3. M2-003/005：权限失效即时禁用当前聚焦输入和发送。移动输入字号16px避免 Safari 聚焦自动放大；正文仍14px。
4. M2-004：body.console-view 仅由既有 isConsoleView 判定，隐藏重复 header。
5. M2-006：展示间距减半，40px透明按钮框，伪元素只绘制中间较薄背景。新增工具更多摘要仍有40px点击区。Console菜单、标签和管理按钮同样使用透明40px框和内缩背景；输入/选择保留紧凑本体，由原生关联label提供40px透明点击区，并实点框外留白验证聚焦。Console表单字号16px避免Safari聚焦放大，正文保持14px。
6. M2-007：第一张历史事件卡充当顶部哨兵，不插入额外 timeline 子项，以免影响排序/锚点/容量既有不变量。IntersectionObserver 根为 timeline，提前160px；historyLoading保留。scroll/wheel/touchend仅在哨兵附近触发，失败后不自旋，下一手势可重试。原生按钮默认视觉隐藏，键盘聚焦显现；无IO时可见。
7. M2-008：visualViewport resize/scroll 及窗口resize更新高度和offsetTop；页面固定，iframe占顶行外剩余区域。缩放时不强制重置用户放大。
8. M2-009：窄屏按钮与属性tabs同一flex行，PC display:contents不改布局。
9. M2-010：border-box宽度min(80vw,300px)，保留遮罩/ESC/菜单选择关闭，新增内部关闭并还焦点。

## Risks / Trade-offs

WebKit仿真不等于真实iOS软键盘；测试以视口缩小和visualViewport事件对照。图片只记尺寸和SHA，进入对话前先核两边均≥10px，细线使用DOM测量。PC默认深色及只读发送禁用的明确要求按单独对照披露。
