# P2BC-R3 F-P2BC-R2-02 补件

分支 coder56solzzc/delivery-backlog-p2bc-20261203。本补件接在证据 17f17f9edfcf9ea543a43040b000063739a25e09 之后，只增加文档证据，不改产品或测试。产品/测试 SOURCE 仍为 36ec8c3a6dd2fddcb7becc3a53b1b6491259f2db；原 R3 SOURCE a8b0f376dbe3eb348a614de17910726328bc8671 的全 runner 96/96 aggregate0 原文保持，新 main 合并后全 runner NOT_RUN 的限制保持。

## 缺件原因与原件

两文件一直存在于原工作树，但 .gitignore:18 的 `*secret*` 忽略了 libsecret 包名；Git 树未包含。两者为 Ubuntu 公共包索引字段，不含凭据。逐字节读回原件并与既有 SHA256SUMS、MANIFEST.json 相符后，仅对此两文件使用 git add -f；不修改忽略规则，不删清单，不重新下载或重造原件。

路径均在 docs/reviews/helper-progress-close-r2-followup-20261204/evidence/system-dependencies/：

| 文件 | 原登记 SHA256 |
| --- | --- |
| libsecret-1-0.package-index.stanza | 27f8437cf7f9295b358523b046a672e86cd952803bd64a05d8d85dd4081ee2b7 |
| libsecret-common.package-index.stanza | 9a96ad8b95f47f6149f3ea13a2e715faabceaf75d252815e7e59ccb39bf6e074 |

## 验证与范围

在独立 detached 工作树检出被审历史 807c3e795f8a960a653f5f6a90ebcade78e8ae62：未补件 VERIFY.py rc1，FileNotFoundError 正确复现；只复制上述两原件后，原 VERIFY.py rc0（272 artifacts、依赖及可见性审计），SHA256SUMS 全项 rc0、OpenSpec strict 91 passed/0 failed。原 verifier 包含旧 SOURCE 产品范围断言，因此在历史锚运行，未改脚本以适配当前合并范围。

当前分支 SHA256SUMS 全项 rc0，main-merge VERIFY.py rc0，OpenSpec strict 92 passed/0 failed。新增 VERIFY.py 独立逐项读取原 MANIFEST 与 SHA256SUMS，且核两文件在 Git index、HEAD 中的 blob，防止本地忽略文件再冒充交件。所有运行原文随 evidence 保留。

本次纯证据补齐，无系统包/运行时安装、无 apt 操作、不改宿主源或依赖、不改产品和测试、不部署。无需重复浏览器/build/PG 产品门；既有原红、NOT_RUN 与 F6 cd9a96ba/807c3e79 的历史移除实证保持，不能把补件说成系统依赖重新安装。

原包索引以空行分隔 stanza；git diff --check rc2 仅报两原件 EOF 空行。为保持登记 SHA，不删空行；新说明与校验脚本单独 diff --check rc0。
