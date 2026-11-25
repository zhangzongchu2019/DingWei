# 最小基线

基5c64fdb5的helper external fence为五列，只存source/digest，one-shot WS后固定unknown；Hub main writer API结果只有日志且普通失败最多3次，FR1标记件另有PG栅栏。全部当前位置与blob见../../../../../HOOKS.md和raw/SOURCE-ANCHORS.json。旧规范helper-outbound-recovery SL-009仍适用于无B协商路径。本增量未实现，准备先审后迁入openspec/changes，T-04以后未勾。
