# 最小基线

r71的package_release.py只校验SHA与manifest，内部bootstrap带Docker/已有凭据路径，不适合外部首次安装。L01新增独立stdlib安装准备，复用原package verifier和JSON规范；不声称完成后续外部运行/升级激活。对应冻结设计33775b52§10.3/13与补246，代码位置见上级context。
