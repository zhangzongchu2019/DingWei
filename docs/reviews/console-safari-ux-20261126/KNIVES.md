# 有效撤修矩阵

同一最终测试锚 4dc9db7bca6f6d74eb1eeb14c3d8669fb40badf3；Chromium141.0.7390.37、WebKit26.6。每刀实际替换至少1处产品JS/CSS/真实handler输出；无源码落盘改写，单独浏览器进程运行。全部22格业务红，恢复/无mutate后两引擎16/0。完整全部红句、命令、UTC在evidence/KNIVES.json与各log.gz/json。

|刀|Chromium rc|WebKit rc|红句（首条；全部见JSON）|
|---|---|---|---|
|input-native|1|1|FAIL SU3 themed input is usable 1440 light textarea must inherit themed font rather than platform native font|
|install-close|1|1|FAIL SU1 mobile help closes and remembers across reload close must hide installation help immediately|
|install-controls-nowrap|1|1|FAIL SU1 mobile help install and update remain hittable together mobile help/install/update center must remain inside viewport: {"id":"pwaUpdate","x":397.234375,"y":27,"inside":false,"hit":false}|
|install-desktop|1|1|FAIL SU1 desktop Safari must not show mobile installation help desktop install help must stay hidden without beforeinstallprompt|
|install-dismiss|1|1|FAIL SU1 mobile help closes and remembers across reload dismissed help must stay hidden after reload|
|login-legacy|1|1|FAIL SU4 legacy login gives correct bot destination login must say UnifiedRobot and never Agent conversation|
|login-newplat|1|1|FAIL SU4 newplat login gives correct bot destination login must say UnifiedRobot and never Agent conversation|
|update-blocked|1|1|FAIL SU2 blocked safety gives visible reason and retains draft safety rejection must state a reason|
|update-controller|1|1|FAIL SU2 controllerchange hides stale update button controllerchange must hide update button|
|update-missing|1|1|FAIL SU2 missing waiting prompts and refreshes only on consent missing waiting must prompt instead of silently returning|
|update-state|1|1|FAIL SU2 waiting activated hides stale update button waiting disappearing via activated must hide update button|
