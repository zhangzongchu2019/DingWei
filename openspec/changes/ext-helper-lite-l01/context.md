# L01实施上下文

组长已核准b88b31ac八片计划；R8复审68cce0cd已交。L01从b88b31ac追加，main仍1d5941bc，尚不含r71，日后按令追加merge。冻结设计33775b52§10.3/13及补246是信任边界；既有package_release.py允许清单/verify及default_rules.canonical/strict_json复用。

运行依赖锁有websockets/pexpect/ptyprocess/certifi，没有Ed25519库；不因本机偶然存在cryptography而加隐式依赖。验签使用已安装OpenSSL pkeyutl，RFC8032公开向量先验工具能力，缺工具/支持就退出；不装包、不写密码算法。Linux本机OpenSSL3.0.13，Mac原生未核，NOT_RUN。

文件：tools/sessionhelper/install-lite.sh（待release渲染模板）、sessionhelper/lite_install.py、package_release.py按profile扩展、tests/test_lite_install.py/test_lite_package.py、helper库存，docs/lite安装与发布信任页。渲染器从同一干净Git SOURCE嵌入可信stdlib验证代码与公开根，不先执行未验证下载模块。

本片只安装到版本目录并保存准备凭据，不启动CLI、服务或激活current。L02外部运行接线和L07激活/健康回退/完整升级调度仍NOT_RUN；真实签名custody、公开分发和Mac资源不擅自创建。测试仅用已公开RFC8032向量的固定种子，不生成真实凭据，不把测试材料打入包。

配套库存位置补记：新增两套用例后deploy/test_build_entrypoints.py仍有r70/r71库存109的硬钉；首轮e0完整门在111!=109处rc1，双profile各1521已过。将精确钉值更新为111并显式要求两套L01文件，缺文件/清单项及重复项负测全部保留；属于本片必要测试配套，不降低库存门。新SOURCE重新完整跑门，原红保留。
