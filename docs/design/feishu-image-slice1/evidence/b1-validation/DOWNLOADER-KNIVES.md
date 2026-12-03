# B1 有界资源下载器撤修刀（internal/feishu/resourcedownload.go，官方 Go 1.22.2）

件：ResourceDownloader.DownloadImage——固定官方 host（默认 https://open.feishu.cn）、原 bot tenant token、禁跳转（CheckRedirect 拒）、path 段白名单防注入、先查 Content-Length 再 io.LimitReader(MaxBytes+1) 流式硬上限（不用 SDK MessageResource.Get，避开 v3.9.7 RawBody 先缓冲）、下载后 inboundimage.Validate。
基线：go test ./internal/feishu/ -count=1 整包 rc0；go vet rc0。

| 刀 | 改动 | 目标用例 | 结果 |
|---|---|---|---|
| K-bound | 去 LimitReader＋超限拒绝（全缓冲）| TestDownloadImageBound / UnknownLengthBounded | rc1 |
| K-redirect | CheckRedirect 放行 | TestDownloadImageRedirectRefused | rc1（跟随到 link-local 超时）|
| K-id | 去 safePathSegment | TestDownloadImageIDInjection | rc1 |
| K-validate | 去 Validate | TestDownloadImageSmallImageRejected | rc1 |

覆盖：正路径/鉴权头、显式超限、未知 Content-Length 超限、非 200、9x9 拒、../ 与 ?/ 空格注入拒、空 token 拒、默认官方 host。每刀单独施加红、还原整包绿。
