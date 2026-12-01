# r691b OpenSpec结项（方案甲1～3步）

派单：发布SOURCE acc84f98cf1f871acfc36e48196573d6d8ef9a0f，主干edb83a8345e4599caf938b65c36b38e453fdd9fd；依据rulings㊿-补240 @10ba68222a23e73117b81be42ec53d3057527b2e。只文档变更，主干快进与镜像由组长执行。

清账30个活动变更、267个任务（含嵌套项），229完成、38待办。原r67的21个变更212任务的正文和勾选逐项一致，本轮只追加证据与交接。新增5项由未完成转为完成：续约T04/T05、socketT07、入站T06、历史排序T05；PM新增真实租户T05未勾。全部267个证据坐标由原版check_coords.py验证0缺。

7个归档与23个未归档名单见ARCHIVE.json；逐项来源见TABLE.md；38个未完成要求与owner/下一步见HANDOFF.md。外部真实验收不以通用发版或合成测试替代。原始失败不抹去。

## 门

NOT_RUN：下一步在本归档提交的干净工作树运行完整canonical与指定8包PG strict、OpenSpec all strict。DEF-R691B-001 TestGroupReplyMCP是已知既有失败，若整包仍红将如实列rc与原断言，不跳过或换算rc0。
