# lite L01 安装准备

**首次安装信任下载源，若下载源已失陷则首次安装不设防。** 可选加固先从独立可信公告核验入口摘要，再执行；详见[发布信任页](RELEASE-TRUST.md)。安装器不会安装系统包。

L01为安装与信任边界检查点：只写用户私有 `~/.dingwei-lite/<version>/` 与固定公开根，不启动CLI/服务、不改current。外部运行接线在L02、升级激活/健康回退在L07完成。本文件不授权发布或真实凭据操作。

用户须已有 Python3.9+、支持Ed25519的OpenSSL；安装器用公开RFC8032向量核工具能力。Mac原生尚未验收，缺支持则明确退出；Windows原生不支持，WSL2另按Linux环境前提判断。不要为通过测试自行apt/brew/系统pip安装依赖。

发布方从干净SOURCE渲染入口并打包（公钥由获准的运维流程提供，示例路径仅指公钥，不是私钥）：

```sh
python3 tools/sessionhelper/package_release.py --repo . --commit "$SOURCE_COMMIT" --profile lite --output lite-package.tgz
python3 tools/sessionhelper/package_release.py --repo . --commit "$SOURCE_COMMIT" --profile lite --installer-root-public-key /approved/public/root.pub --output lite-install.sh
```

签名catalog与包必须同SOURCE且包含平台、版本、SHA256、sequence、issued_at/valid_until（不超过14天）、min_version及source_commit。L01实现本次catalog期限检查；跨启动最高序列、双钟与完整升级策略仍待L07，不能作为目前具备的防重放能力。真实签名/分发服务本片不创建；测试材料仅用于隔离HOME。

安装本地已下载材料：

```sh
sh lite-install.sh --catalog catalog.json --signature catalog.json.sig --package lite-package.tgz
```

公共端点经授权发布后，可使用 `--catalog-url https://<approved-origin>/public/lite/catalog.json`；签名位于同URL追加`.sig`，签名中的包URL须同源HTTPS。当前真实端点NOT_RUN。下载不使用代理、重定向、Cookie或席位凭据，限时60秒、包上限32MiB。

可选加固必须发生在执行候选入口之前。已从独立可信渠道取得并核准的验证器可调用 `verify_and_execute(candidate, announcement_sha256)`，执行的是核验过的字节快照；公告摘要不符则执行次数0。渲染入口的 `--verify-installer <candidate> --installer-sha256 <independent-sha>` 仅适用于**验证器本身已可信**的情况，不得从同一个未可信下载源取得验证器后宣称已经获得独立保护。默认TOFU路径没有这一承诺。

失败只显示固定原因码，不输出包内容或凭据。权限/链接/缺根/目标已有等本地状态错误需人工核对，安装器不递归删除旧安装，不清共享缓存。准备成功只表示归档被验证并写入，保留原CLI直接操作；当前不提供本地loopback View降级页。

格式补记：root.pub为Ed25519 SubjectPublicKeyInfo PEM，catalog.json.sig为64字节原始detached签名。上述package_release命令是离线源码打包/入口渲染接口，不替代正式发版的干净SOURCE_COMMIT=… ./build.sh及发布授权流程；本片没有运行正式发版构建。
