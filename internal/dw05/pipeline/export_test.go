package pipeline

import "context"

// —— 只在测试构建里存在的薄口子 ——
//
// 放在 `export_test.go` 里之后：外部测试（`pipeline_test` 包）照样调得到，
// **普通构建里这个导出符号不存在**。外部测试一个字都不用改。
//
// 它只做登记这一件事，不写日志、不碰收件箱；给读数用来钉「冲突即不算插入」。
func (n *Node) RegisterLocalDeviceForTest(ctx context.Context, principal, device,
	basis string, evidenceMS int64) (bool, error) {
	return n.registerLocalDeviceWith(ctx, principal, device, basis, evidenceMS)
}
