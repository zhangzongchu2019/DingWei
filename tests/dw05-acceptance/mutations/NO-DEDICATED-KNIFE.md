# 没有专属变异的断言码

「刀够不着」只能按条论证，不许多条共用一个理由。本件不写会随判据增减而动的总数，总数由工具打印：

    python3 tests/dw05-acceptance/mutations/run_mutations.py --census

取法：把两份判据件里的断言码映射到它所在的最内层函数；那个函数不是任何一把刀的目标，就算没有专属变异。名单由 `test_codes_without_a_dedicated_knife_are_listed_with_reasons` 核对。

| 码 | 它所在的用例 | 为什么没有专属刀 |
|---|---|---|
| `K18` | `_assert_recomputed_red`（助手，不是用例） | 这个码是那个助手的默认参数，不是一条独立判据；它代表的「独立复算应落在哪一支」由刀 `K18` 咬住。 |
| `K86` | `test_this_consumer_is_registered_in_the_unified_gate` | 它读的是仓根的 `scripts/dw05/run-gate.sh`，在被变异的子树之外，副本里任何改动都翻不动它。 |
| `K92` | `test_six_bit_variant_of_the_same_construction` | 与 `K91` 同一处责任，换六位规模并不另开一处责任，是同一条判据在另一个规模上的第二条读数。 |
| `K101` | `test_missing_invalidation_and_reason_still_reaches_s11` | 与 `K100` 同一处责任：撤掉原因位的条件展开时两条同时红，没有只翻这一条的变异。 |
| `K121` | `test_pregeneration_failure_path_writes_and_clears` | 它的断言全在会派生子进程的集成测试里，刀跑判据时必置防递归闸，该用例在闸下跳过，副本里没有变异能让它红。 |
| `K124` | `test_three_tampering_constructions_are_rejected` | 三种构造各自被别的判据拦下，撤掉本码对应的那一处之后该用例仍绿，没有只翻它的变异。 |
| `K99` | `test_gate_can_be_made_to_require_verified` | 仓内没有产品样本时，非零退出由「前置缺失不算达标」那一条给出，强制开关自己的分支够不着。 |

其余各码都有自己的刀，补丁在 `patches/`。

## 已声明的冗余保护

`test_report_folds_in_the_capture_self_digest_check` 核的那一处，在配置层已经先被拦下，所以撤掉报告层这一处时用例仍绿。刀 `K142` 按冗余保护登记，核的时候看配置层那一处。
