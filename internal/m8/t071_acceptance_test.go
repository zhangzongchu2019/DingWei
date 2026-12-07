package m8

import "testing"

// T-071 验收：裸 @token 经模糊匹配投给意外 Agent。
// 四格逐条对应卡片 verify_level。
func TestT071_Acceptance(t *testing.T) {
	const src = "zzc-public53-2642"

	// ① 阳性：与某席短名存在 ≥3 字符**子串**关系、但并非其短名的 token，不得被投给该席。
	//    历史成因：`@zzc` 曾以中间子串命中 相关身份**zzc**。
	for _, tok := range []string{"zzc", "sol", "56sol", "us50"} {
		if ownerSessionFuzzyMatch("agentbravo157", tok) {
			t.Errorf("① 中间子串 %q 不应命中 agentbravo157（T-071 回归）", tok)
		}
		if ownerSessionFuzzyMatch("agentalpha167", tok) && tok != "us50" {
			t.Errorf("① 中间子串 %q 不应命中 agentalpha167", tok)
		}
	}

	// ② 反向对照：真实短名与合法前缀仍须能命中 —— 否则等于把功能关掉冒充修好。
	for _, ok := range []struct{ session, req string }{
		{"agentbravo157", "agentbravo157"}, {"agentbravo157", "agentbravo"},
		{"agentalpha167", "agentalpha167"}, {"agentalpha167", "agentalpha"},
		{"prodagent", "prodagent"}, {"prodagent", "prod"},
	} {
		if !ownerSessionFuzzyMatch(ok.session, ok.req) {
			t.Errorf("② 合法前缀 %q 应命中 %q，却没有（功能被关掉）", ok.req, ok.session)
		}
	}

	// ③ 过短 token 不得进入模糊匹配（<3 字符直接不匹配，避免 @zz 命中一片）
	for _, tok := range []string{"z", "zz", "op"} {
		if ownerSessionFuzzyMatch("agentalpha167", tok) {
			t.Errorf("③ 过短 token %q 不应进入模糊匹配", tok)
		}
	}

	// ④ 两条入口：#选择器 与 @提及 最终都落到同一解析，故解析层一致性须成立。
	for _, in := range []string{"#agentalpha167 hi", "@agentalpha167 hi"} {
		got, _ := parseAMRCandidatesDetailed(in, src, 20)
		if len(got) != 1 || got[0].selector != "#agentalpha167" {
			t.Errorf("④ 入口 %q → 候选=%d %v，两条入口应等价", in, len(got), got)
		}
	}
}
