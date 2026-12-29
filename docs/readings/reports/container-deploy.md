# 容器部署制件：报告

**怎么读这份报告**：没有标记的句子，数与名单由日志、源码或原稿清单算出。句尾标「（自述）」的是作者写的，不是读数。表里的说明一列也是作者写的。

原稿留在私有侧，不迁。（自述）
原稿编号 R05-0002，sha256 `00c3a43ac73717c12f95c3684eebaf91fa3485d1941b6d97710dddd62f887794`，入库 2026-12-26T05:56:15Z。编号与 sha256 取自原稿清单，入库时刻取自 `docs/readings/INDEX.md`。
原稿写明的取数日是 2026-12-25 与 2026-12-26。（自述）

## 结论

- 一共 192 把刀，分三种，证明的事不一样：
  - **173 把改坏制件、输入或判据工具，判据转红。**
  - **15 把摘掉判据自己的一道检查，那一条就失守，或者判红的理由变错。**
    坏输入不再被那一条拦下，或者被它判错；别的条目可能仍会拦。这证明那道检查承重，不是「摘掉会红」。（自述）
  - **4 把只让判据改口，不摘检查。**
    坏输入照样判红，核的是自测分不分得清两种原因。（自述）
- **每把刀只核了目标那一条，没有核同时还红了哪些。** 所以刀数不等于「有这么多处各有人看着」。（自述）
- **规格里 34 条场景，有 3 条一把刀都没有**：DW05-CT-001-S04、DW05-CT-002-S01、DW05-CT-004-S03。
- 备份与恢复这一段用的是真的 SQLite、真的 WAL、真的损坏。（自述）
- 镜像扫描、回环监听与授权探针在自测里用替身，证明的是判据判得动，不等于某台机器上是对的。（自述）
- 备份脚本不对「这份备份好不好」下结论，由独立校验器判。（自述）
- 真实数据量下的备份耗时、定时器到点跑一次、保留期生效，这几项没有读数。（自述）

## 判据的形状

下表取自日志，取数时刻 2026-12-29T04:50:05Z 至 2026-12-29T04:52:32Z，跳过 0 条，日志 sha256 `4459a94b1c09590bc6ecc8107aee4b052983d610c42ed8afaa07bd193658a436`。
日志是真跑出来的，这一点机器核不了。（自述）
那一跑的源码摘要是 `55dff58027eb69862697faaac4bff731ad91b815573a147e36f5f8ff9e805f91`，与本仓当前的部署制件与判据一致。
那一跑另给了部署手册；没给手册时，与手册有关的刀跳过，逐条列在 `docs/criteria-private-side.md`。日志留在私有侧。（自述）

### 构建定义（DW05-CT-001）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 在最终层加一条 RUN | DW05-CT-001-S01 | `inject-component-into-final-stage` |
| 去掉「没给提交号就拒绝」那一句，提示文字也一并改掉 | DW05-CT-001-S02 | `drop-source-commit-gate` |
| 构建时不再按提交导出上下文 | DW05-CT-001-S03 | `context-is-live-worktree` |
| 基础镜像不按摘要钉死，发版构建却照样放行 | DW05-CT-001-S02 | `drop-base-digest-pin` |
| 构建上下文里漏掉第三方目录 | DW05-CT-001-S03 | `drop-third-party-from-context` |
| 第三方目录在下载依赖之后才拷进去 | DW05-CT-001-S03 | `third-party-copied-too-late` |
| 把下载依赖的失败吞掉 | DW05-CT-001-S03 | `swallow-go-mod-download-error` |
| 把最终层的基础镜像换成带 shell 的 | DW05-CT-001-S01 | `swap-runtime-base-to-debian` |
| 让提交号的几道闸都不起作用 | DW05-CT-001-S02 | `short-circuit-source-gates` |

### 镜像内容（DW05-CT-001）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 放进一个脚本，并把它的解释器也放进去 | DW05-CT-001-S01 | `shebang-with-interpreter-counts` |
| 放一个指向真入口的符号链接 | DW05-CT-001-S01 | `symlink-to-real-entry-still-counts` |
| 塞进一个外部数据库 | DW05-CT-001-S01 | `inject-postgres` |
| 塞进一个 shell | DW05-CT-001-S01 | `inject-shell` |
| 塞进一个只有其他人可执行的 shell | DW05-CT-001-S01 | `inject-mode-0005-shell` |
| 塞进一个指向外部的符号链接当入口 | DW05-CT-001-S01 | `inject-symlink-shell` |
| 把 Hub 换成动态链接的 | DW05-CT-001-S01 | `dynamic-hub` |
| 镜像里带一个 env 文件 | DW05-CT-001-S01 | `credential-in-image` |
| 喂一个空的根文件系统，看判据会不会一起回绿 | DW05-CT-001-S01 | `empty-rootfs-is-red` |
| 把凭据件藏进穿不过去的目录，看会不会报成「没有」 | DW05-CT-001-S01 | `unreadable-subtree-is-not-clean` |
| 整个根都读不到，看会不会报成「里面是空的」 | DW05-CT-001-S01 | `unreadable-root-is-not-empty` |

### 落点与权限（DW05-CT-002）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 库目录放松成 0755 | DW05-CT-002-S04 | `loosen-db-dir` |
| 备份目录里放一个 0644 的文件 | DW05-CT-002-S04 | `loose-backup-file` |
| 属主不符，看退出码会不会丢 | DW05-CT-002-S03 | `owner-mismatch-propagates-rc` |
| 删掉一个必备目录 | DW05-CT-002-S02 | `missing-required-dir` |
| 把一条数据落点挪到系统盘 | DW05-CT-002-S02 | `path-outside-data` |
| 上级目录穿不过去，看会不会报成「缺失」 | DW05-CT-002-S02 | `unseeable-is-not-missing` |
| 把源码树挪到系统盘 | DW05-CT-002-S02 | `src-tree-on-root-is-red` |
| 放一个只是前缀相同的目录，看会不会被当成允许的落点 | DW05-CT-002-S02 | `opt-prefix-is-exact-path` |
| 把清单里几个目录写成 0777 | DW05-CT-002-S03 | `layout-floor-0777` |
| 改掉部署手册落点表里的一个权限值 | DW05-CT-002-S03 | `doc-table-drift` |
| 清单是空文件 | DW05-CT-002-S02 | `layout-empty-is-red` |
| 清单里只剩注释 | DW05-CT-002-S02 | `layout-comments-only-is-red` |
| 清单读不到，看会不会报成「空的」 | DW05-CT-002-S02 | `layout-unreadable-is-not-empty` |

### 常驻单元（DW05-CT-003）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 发布地址改成对所有接口 | DW05-CT-003-S01 | `publish-0.0.0.0` |
| 改用宿主网络 | DW05-CT-003-S01 | `network-host` |
| 去掉容器的内存上限 | DW05-CT-003-S04 | `no-memory-limit` |
| 日志改落容器自己的文件 | DW05-CT-003-S05 | `json-file-logs` |
| 镜像改用会漂的标签 | DW05-CT-003-S06 | `mutable-tag` |
| 关掉自动重启 | DW05-CT-003-S03 | `no-restart` |
| 去掉容器的句柄上限 | DW05-CT-003-S04 | `no-container-nofile` |
| 塞一条系统不认识的指令 | DW05-CT-003-S03 | `unknown-directive` |
| 让查「发布全部端口」用的 grep 出错，看会不会当成没有 | DW05-CT-003-S01 | `grep-rc2-must-not-be-green` |
| 用短选项并列再发布一个端口 | DW05-CT-003-S01 | `extra-short-publish` |
| 同上，短选项与值连写 | DW05-CT-003-S01 | `attached-short-publish` |
| 把「发布全部端口」藏进合写的短选项 | DW05-CT-003-S01 | `clustered-publish-all` |
| 加一条 expose | DW05-CT-003-S01 | `expose-flag` |
| 「发布全部端口」写成带值的形式 | DW05-CT-003-S01 | `publish-all-with-value` |
| 在启动之后旁挂一个容器去发布端口 | DW05-CT-003-S01 | `side-container-in-execstartpost` |
| 在启动之前旁挂一个容器去发布端口 | DW05-CT-003-S01 | `side-container-in-execstartpre` |
| 末尾再追加一行关掉自动重启 | DW05-CT-003-S03 | `trailing-restart-no` |
| 末尾追加一行改掉日志标识 | DW05-CT-003-S05 | `trailing-syslogidentifier` |
| 用附加配置把启动命令整条换掉 | DW05-CT-003-S01 | `dropin-replaces-execstart` |
| 镜像配置里写的是标签，不是摘要 | DW05-CT-003-S06 | `image-env-mutable-tag` |
| 镜像配置文件不存在 | DW05-CT-003-S06 | `image-env-absent` |
| 镜像配置的上级目录穿不过去 | DW05-CT-003-S06 | `image-env-unseeable-dir` |
| 镜像配置文件读不到 | DW05-CT-003-S06 | `image-env-unreadable-file` |
| 镜像配置文件是空的 | DW05-CT-003-S06 | `image-env-empty` |
| 镜像配置里没有那一行 | DW05-CT-003-S06 | `image-env-no-key` |
| 单元里根本没有启动命令 | DW05-CT-003-S01 | `exec-start-missing-is-red` |
| 没有启动命令时，镜像引用那一条不许回绿 | DW05-CT-003-S06 | `mutable-tag-item-not-green-on-empty` |
| 单元文件不存在 | DW05-CT-003-S03 | `unit-absent` |
| 单元文件是空的 | DW05-CT-003-S03 | `unit-empty-file` |
| 单元文件读不到 | DW05-CT-003-S03 | `unit-unreadable` |
| 改掉判据里认报错措辞的匹配式，模拟系统工具换了措辞 | DW05-CT-003-S03 | `wording-assumption-stale` |
| 探针用的键其实是系统认识的 | DW05-CT-003-S03 | `probe-key-not-unknown` |
| 拿别的单元的提示冒充探针命中 | DW05-CT-003-S03 | `probe-impersonated-by-other-unit` |
| 键名只是更长键名的一部分 | DW05-CT-003-S03 | `probe-key-substring-only` |
| 系统工具非零退出，看会不会被吞掉 | DW05-CT-003-S03 | `verify-nonzero-rc-not-swallowed` |
| 键名只出现在路径里 | DW05-CT-003-S03 | `probe-impersonated-by-path-fragment` |
| 拿不相干的提示冒充探针命中 | DW05-CT-003-S03 | `probe-impersonated-by-unrelated-hint` |
| 改掉匹配式模拟措辞变了，同时又有人冒充 | DW05-CT-003-S03 | `wording-drift-plus-impersonation` |
| 路径里带冒号加空格，借它冒充命中 | DW05-CT-003-S03 | `probe-impersonated-via-colon-space` |
| 路径里带好几个冒号，借它冒充命中 | DW05-CT-003-S03 | `probe-impersonated-via-many-colons` |
| 路径里带换行，借它冒充命中 | DW05-CT-003-S03 | `probe-path-with-newline` |
| 取生效配置时只取回注释 | DW05-CT-003-S01 | `systemctl-cat-comments-only` |

### 常驻单元（DW05-CT-003）：判据自己的检查

| 摘掉判据里的哪道检查 | 哪一条失守或理由变错 | 刀名 |
|---|---|---|
| 镜像配置里没有那一行时，让判据改口说「值写错了」 | DW05-CT-003-S06 | `env-nokey-says-value-wrong` |
| 把剥路径的办法换回「按第一个冒号加空格剥」，就会被冒充 | DW05-CT-003-S03 | `strip-by-first-colon-space-can-be-impersonated` |
| 去掉「提示属于本单元」这个条件，就会按别人的单元判红 | DW05-CT-003-S03 | `other-unit-must-not-be-judged-as-ours` |
| 让数启动命令条数的那一步出错；换回吞错的旧写法就会假绿 | DW05-CT-003-S01 | `count-assign-fetch-fails` |
| 让找指令错误的那次 grep 出错；换回吞错的旧写法就会假绿 | DW05-CT-003-S03 | `unit-err-grep-fails` |

### 常驻单元（DW05-CT-003）：分不分得清原因

| 让判据怎么改口 | 说的是哪一条 | 刀名 |
|---|---|---|
| 镜像配置「不存在」时，让判据改口说「读不到」 | DW05-CT-003-S06 | `env-absent-says-unreadable` |
| 镜像配置的上级目录穿不过去时，让判据改口说「不存在」 | DW05-CT-003-S06 | `env-unseeable-says-absent` |
| 镜像配置「读不到」时，让判据改口说「不存在」 | DW05-CT-003-S06 | `env-unreadable-says-absent` |
| 镜像配置「是空的」时，让判据改口说「读不到」 | DW05-CT-003-S06 | `env-empty-says-unreadable` |

### 运行期只监听回环（DW05-CT-003）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 绑定地址是一个能被外面访问的地址 | DW05-CT-003-S02 | `hostip-routable` |
| 绑定地址留空，等于所有接口 | DW05-CT-003-S02 | `hostip-empty` |
| 绑定地址写成所有接口 | DW05-CT-003-S02 | `hostip-0.0.0.0` |
| 多发布一个端口 | DW05-CT-003-S02 | `extra-published-port` |
| 一条绑定都读不到 | DW05-CT-003-S02 | `no-bindings` |
| 旁边多跑一个 0.5 的容器 | DW05-CT-003-S02 | `side-container-visible-in-docker-ps` |
| 端口被别的容器占着 | DW05-CT-003-S02 | `port-8905-taken-by-other` |
| 端口上根本没有监听 | DW05-CT-003-S02 | `no-listener` |
| 监听改到所有接口 | DW05-CT-003-S02 | `bind-0.0.0.0` |

### 回滚与恢复手册（DW05-CT-004、005）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 从手册开头删掉完整性检查的警告 | DW05-CT-004-S06 | `drop-integrity-warning-from-top` |
| 从备份脚本里删掉同一条警告 | DW05-CT-004-S06 | `drop-integrity-warning-from-backup-script` |
| 数据回退里删掉停服那一步 | DW05-CT-004-S04 | `drop-stop-before-data-rollback` |
| 把入口回退那一节并掉 | DW05-CT-004-S04 | `merge-rollback-paths` |
| 在镜像回退里插一行删库 | DW05-CT-004-S04 | `image-rollback-touches-db` |
| 先重载、后查语法 | DW05-CT-005-S04 | `reload-before-nginx-t` |
| 读备份件时不带只读 | DW05-CT-004-S07 | `drop-readonly` |
| 数行数时直接拼表名，不加引用 | DW05-CT-004-S07 | `naked-identifier-concat` |
| 换下来的现库改放到演练目录 | DW05-CT-004-S04 | `quarantine-in-drill` |
| 隔离目录不写明权限 | DW05-CT-004-S04 | `quarantine-umask-mode` |
| 数表时把系统表也算进去 | DW05-CT-004-S07 | `system-tables-counted` |
| 排除系统表时把下划线当通配符 | DW05-CT-004-S07 | `system-table-filter-uses-like` |
| 删掉「三件齐备且非空」的检查 | DW05-CT-004-S07 | `no-triple-existence-check` |
| 核验那一段出错后不停步 | DW05-CT-004-S07 | `verify-block-not-fail-fast` |
| 核摘要之前不进备份目录 | DW05-CT-004-S07 | `sha256-c-without-cd` |
| 进备份目录的那一步挪到核摘要之后 | DW05-CT-004-S07 | `cd-after-sha256-c` |
| 三件只查其中一件 | DW05-CT-004-S07 | `triple-check-only-meta` |
| 完整性检查报出问题时照样往下走 | DW05-CT-004-S07 | `integrity-gate-removed` |

### 备份单元与脚本（DW05-CT-004）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 启动命令指向清单里没有的路径 | DW05-CT-004-S01 | `execstart-not-in-layout` |
| 清单里删掉脚本的落点 | DW05-CT-004-S01 | `layout-drops-script` |
| 清单里去掉脚本的执行位 | DW05-CT-004-S01 | `script-not-executable` |
| 定时器去掉「错过就补」 | DW05-CT-004-S01 | `timer-not-persistent` |
| 定时器去掉挂到 timers.target 的那一行 | DW05-CT-004-S01 | `timer-no-wantedby` |
| 时间写成解析不了的值 | DW05-CT-004-S01 | `timer-bad-oncalendar` |
| 备份写到清单里没有的目录 | DW05-CT-004-S01 | `out-dir-not-in-layout` |
| 单元里调用备份脚本时，把参数名写错 | DW05-CT-004-S01 | `bad-argument-name` |
| 让备份脚本自己宣布「成功」 | DW05-CT-004-S02 | `backup-script-says-ok` |
| 把校验器换成一个永远说好的 | DW05-CT-004-S01 | `validator-always-green` |
| 摘掉对源库的输入检查 | DW05-CT-004-S01 | `source-gate-removed` |
| 只处理两种信号，其余信号会留下残骸 | DW05-CT-004-S01 | `signal-traps-reverted` |
| 列残骸时不看命令有没有失败 | DW05-CT-004-S01 | `leftover-list-reverted` |
| 不检查保留份数是不是数字 | DW05-CT-004-S01 | `retain-check-removed` |
| 取不到时间戳也照样起文件名 | DW05-CT-004-S01 | `stamp-check-removed` |
| 发信号之前不核可执行件，误伤诱饵 | DW05-CT-004-S01 | `fire-skips-exe` |
| 发信号之前不核启动时刻，误伤诱饵 | DW05-CT-004-S01 | `fire-skips-start` |
| 发信号之前不核命令行，误伤诱饵 | DW05-CT-004-S01 | `fire-skips-cmd` |
| 发信号之前不核身份令牌，误伤诱饵 | DW05-CT-004-S01 | `fire-skips-token` |
| 按父进程发信号 | DW05-CT-004-S01 | `fire-at-parent` |

### 快照校验器（DW05-CT-004）：判据自己的检查

| 摘掉判据里的哪道检查 | 哪一条失守或理由变错 | 刀名 |
|---|---|---|
| 不查三件是否齐备 | DW05-CT-004-S02 | `triple-missing-meta` |
| 不查三件是否为空 | DW05-CT-004-S02 | `triple-zero-byte-meta` |
| 不查摘要文件是不是恰好一行 | DW05-CT-004-S02 | `sha256-two-lines` |
| 不查摘要文件里记的件名 | DW05-CT-004-S02 | `sha256-wrong-name` |
| 不比对摘要 | DW05-CT-004-S02 | `digest-mismatch` |
| 不比对记录的尺寸 | DW05-CT-004-S02 | `meta-bytes-wrong` |
| 不拦「备份脚本替自己下的结论」 | DW05-CT-004-S02 | `meta-has-conclusions` |
| 不看完整性检查的结果 | DW05-CT-004-S06 | `snapshot-corrupt` |
| 不拦一张业务表都没有的快照 | DW05-CT-004-S02 | `zero-table-snapshot` |
| 不与源库比对 | DW05-CT-004-S02 | `source-mismatch` |

### 入口片段（DW05-CT-005）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 给一条放行规则加上 default_server 这个词 | DW05-CT-005-S03 | `default_server` |
| 多放行一条路径 | DW05-CT-005-S02 | `extra-location` |
| 改用正则匹配路径 | DW05-CT-005-S03 | `regex-location` |
| 改写 Cookie 的路径 | DW05-CT-005-S02 | `proxy-cookie-path` |
| 加一条重定向改写 | DW05-CT-005-S02 | `proxy-redirect` |
| 由反向代理直接下发 Cookie | DW05-CT-005-S02 | `add-header-set-cookie` |
| 删掉对不带斜杠前缀的拦截 | DW05-CT-005-S02 | `drop-exact-dw05` |
| 转发时带上路径，把前缀剥掉 | DW05-CT-005-S02 | `proxy_pass-with-uri` |
| 片段里自带一个 server 块 | DW05-CT-005-S01 | `server-block` |
| 目标写成另一个端口 | DW05-CT-005-S05 | `target-says-other-port` |
| 目标写成另一个主机名 | DW05-CT-005-S05 | `target-says-other-host` |
| 目标写成明文端口 | DW05-CT-005-S05 | `target-says-80-redirect-block` |
| 片段里没写目标 | DW05-CT-005-S05 | `target-marker-missing-in-fragment` |
| 手册里没写目标 | DW05-CT-005-S05 | `target-marker-missing-in-runbook` |

### 同源会话的 Cookie（DW05-CT-006）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| Cookie 的路径放到根 | DW05-CT-006-S02 | `cookie-path-root` |
| Cookie 名与清单里的旧服务 Cookie 同名 | DW05-CT-006-S01 | `cookie-name-collides-with-prod` |
| Cookie 名换成另一个不带 0.5 前缀的旧式名字 | DW05-CT-006-S01 | `cookie-name-collides-with-legacy` |
| Cookie 名落进清单里按前缀登记的那一族 | DW05-CT-006-S01 | `cookie-name-under-host-prefix-family` |
| Cookie 不带 0.5 前缀 | DW05-CT-006-S01 | `cookie-name-without-prefix` |
| SameSite 设成 None，又不写明理由 | DW05-CT-006-S03 | `samesite-none-without-reason` |
| 去掉 SameSite | DW05-CT-006-S03 | `samesite-dropped` |
| 去掉 HttpOnly | DW05-CT-006-S03 | `httponly-dropped` |
| 去掉 Secure | DW05-CT-006-S03 | `secure-dropped` |

### 同源会话的授权（DW05-CT-006）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 只带 Cookie 就放行 | DW05-CT-006-S04 | `cookie-only` |
| 令牌只要不空就放行，不看范围 | DW05-CT-006-S04 | `any-bearer` |
| 该拒绝时改成跳转 | DW05-CT-006-S04 | `redirect-on-deny` |

### 上线前核查单（DW05-CT-007）

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 混进一条重启服务 | DW05-CT-007-S03 | `write-command-systemctl-restart` |
| 混进一条清理容器环境 | DW05-CT-007-S03 | `docker-system-prune` |
| 混进一条删镜像 | DW05-CT-007-S03 | `docker-rmi` |
| 把输出写到临时目录之外 | DW05-CT-007-S03 | `write-outside-tmp` |
| 用 tee 写到临时目录之外 | DW05-CT-007-S03 | `tee-outside-tmp` |
| 就地改文件 | DW05-CT-007-S03 | `sed-in-place` |
| 用 find 删文件 | DW05-CT-007-S03 | `find-delete` |
| 发一个会改状态的请求 | DW05-CT-007-S03 | `curl-post` |
| 打开库时不带只读 | DW05-CT-007-S03 | `sqlite3-without-readonly` |
| 把删除藏进命令替换 | DW05-CT-007-S03 | `inner-command-substitution` |
| 写文件的重定向后面再跟一个错误输出重定向，看会不会漏看 | DW05-CT-007-S03 | `redirect-hidden-behind-2>&1` |
| 用一条没登记过的命令 | DW05-CT-007-S03 | `unknown-verb` |
| 不导出整份反向代理配置 | DW05-CT-007-S02 | `drop-nginx-T` |
| 不问按名字匹到几块 | DW05-CT-007-S02 | `drop-servername-match-question` |
| 计数之前不去掉注释 | DW05-CT-007-S02 | `drop-strip-comment-before-count` |
| 删掉「不是容器发布的」那条证明 | DW05-CT-007-S01 | `drop-docker-proxy-proof` |
| 不查账号编号有没有被占 | DW05-CT-007-S04 | `drop-uid-occupancy-check` |
| 端口只查 0.5 自己那一个，别的一个都不查 | DW05-CT-007-S01 | `only-own-port-checked` |
| 改掉代码块标记，让命令抽不出来 | DW05-CT-007-S03 | `fence-changed-to-bash` |
| 单子里一条命令都没有 | DW05-CT-007-S03 | `checklist-emptied` |
| 单子读不到 | DW05-CT-007-S03 | `checklist-unreadable` |
| 单子的上级目录穿不过去 | DW05-CT-007-S03 | `checklist-parent-dir-unseeable` |
| 单子是空文件 | DW05-CT-007-S03 | `checklist-zero-bytes` |

### 恢复演练

| 改坏什么 | 红在哪一条 | 刀名 |
|---|---|---|
| 把在线备份换成直接拷文件 | DW05-CT-004-S01 | `cp-live-db` |
| 校验退化成「文件存在就算过」 | DW05-CT-004-S05 | `existence-only` |

## 没有证明什么

- 没有证明某台机器的现场合规，那要在目标机上跑 `--on-host`。（自述）
- 表里的主机名是占位的。（自述）
