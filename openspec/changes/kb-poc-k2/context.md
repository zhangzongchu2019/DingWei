# 上下文

读序：openspec/specs/knowledge-base-poc/context.md、spec.md，K1 change及docs/design/KB-POC-KICKOFF-20261126.md，冻结一期设计2e8f6561的kb-phase1，再读本件。K1独立核收为qwen review/qwen38mvb4/kb-k1-review-20261126 4b22472b，组长已确认；旧K1 tasks中的未勾独立项为当时记录，本单仅新增不改写。

工作分支coder56solzzc/kb-poc-k1-20261126，K1 tip cae96d989之后按令合入main 3ee430cfc，合并基9e3c19d68e32ad5b95b0d0bc03baeea432278faf。本单差集只算合并基之后的新文件，不把继承的r67版本/改动算本单实现。

新增产品internal/kbpoc/provider.go、audit_datad.go、sandbox_policy.go；测试provider_test.go、provider_pg_test.go；工具tools/kb-poc/run-k2-pg.py、k2pgfixture、test-k2-mutations.py；报告docs/reviews/kb-poc-k2-20261128/，用法tools/kb-poc/README-K2.md。

普通UID、官方Go1.22.2、锁Python环境、OpenSpec1.16.0；临时HOME/短TMPDIR，专用临时PG且只接dingwei_test_kb_k2，不读生产DSN，不触真实helper/Hub。生产datad身份未放入request.Context，因此不接原HTTP面；Bind仅可信沙箱harness调用。
