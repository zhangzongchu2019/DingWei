=== RUN   TestDedupCrossingReuseLocksAGsInCanonicalOrder
    dedup_f3_lockorder_pg_test.go:109: DEDUP_AG_LOCK_ORDER_NOT_CANONICAL high AG AG2 already held while both wait on low AG AG1: candidate-priority lock order
--- FAIL: TestDedupCrossingReuseLocksAGsInCanonicalOrder (11.59s)
FAIL
FAIL	github.com/zhangzongchu2019/dingwei/internal/extseat	11.600s
FAIL
