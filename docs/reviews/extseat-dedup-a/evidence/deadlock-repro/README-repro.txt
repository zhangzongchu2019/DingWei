死锁复现脚本与插桩（a1，临时诊断、用后两树均已还原）
1 diag-original.patch：apply_patch 格式，改 extseat_sender_e2e_test.go（import pgconn＋diagPgErr helper＋ALTER SYSTEM log_lock_waits=on/pg_reload_conf＋两处 Wait Fatalf 改 %s diagPgErr）与 pgtest.go（stop 前 DW_PGLOG_KEEP 抄日志；注意用 proto.get("LOGDIR")，ac 在 stop 闭包外）。
2 应用后还需 sed 扩展（覆盖 Ack/ProjectOne 等其余错误打印点）：
   sed -i 's/t\.Fatal(e)/t.Fatal(diagPgErr(e))/g; s/err=%v", replies, err)/err=%s", replies, diagPgErr(err))/; s/err=%v", did, err)/err=%s", did, diagPgErr(err))/; s/project %v", e)/project %s", diagPgErr(e))/; s/cli %v", err)/cli %s", diagPgErr(err))/; s/inbound err=%v", err)/inbound err=%s", diagPgErr(err))/; s/ZERO_DELIVERY cli err=%v", err)/ZERO_DELIVERY cli err=%s", diagPgErr(err))/' internal/m8/extseat_sender_e2e_test.go
   sed -i 's/os.ReadDir(ac.logDir)/os.ReadDir(proto.get("LOGDIR"))/; s/filepath.Join(ac.logDir, en.Name())/filepath.Join(proto.get("LOGDIR"), en.Name())/' internal/store/pgtest/pgtest.go
3 deadlock-repro-loop.sh（cand，W=/tmp/wt-extseat-dedup-a）／deadlock-repro-loop-base.sh（base，W=/tmp/wt-dedup-base）：单格 -count=1 循环，DW_PGLOG_KEEP 逐次目录，首个 40P01 即停。
4 m8diag-full.sh：整包诊断轮（m8diag 前缀，不计 Z-3）。
5 还原：git checkout -- internal/m8/extseat_sender_e2e_test.go internal/store/pgtest/pgtest.go。
读数：cand ×20 1/20（cand-15）＋诊断 1/13（run-13）；base ×20 0/20＋诊断 1/24（base-run-24）。DETAIL 见 DETAIL-verbatim.txt／DETAIL-base-verbatim.txt。
