# Proposal

## Why

旧的投递方式把「发出去」当成「送到了」，也没有办法证明一条消息只交了一次。地址指向一个机器人，外来文本能混进权限判断；在途状态会被误读成「对方看过了」。这一批先把 0.5 的主干立起来，让每一条承诺都有会转红的判据。

## What Changes

- 信封分成 verified 与 declared 两块：验过的字段参与授权，自述字段只进渲染。
- 投递拆成入队与交接两种凭据，责任止于 given；断线后先对账再续投。
- 设备发证用设备码形状，发证时把主体与设备公钥绑死，token 由常驻体自持。
- ViewPage 改成每会话一条可续读的事件流，去掉「已读」。
- 安装全程不提权，常驻用操作系统自己的用户级机制。

## Capabilities

### New Capabilities

- `dw05-addressing-bridge`：寻址、信封分块、bridge 与本地 IPC
- `dw05-delivery-receipt`：投递状态机、两种凭据、对账与续投
- `dw05-identity-device`：身份入口、设备发证、token 保管
- `dw05-install-residency`：三家系统的安装与常驻基线
- `dw05-viewpage-stream`：会话事件流与在途呈现

## Impact

- 代码：`internal/dw05/`。
- 判据：`tests/dw05-acceptance/` 与各包的测试；变异登记在 `tools/dw05-mutation/run.py` 与 `tests/dw05-acceptance/mutations/run_mutations.py`。
- 容器部署、运维底座、节点寻址各有姊妹变更，编号互不复用。
