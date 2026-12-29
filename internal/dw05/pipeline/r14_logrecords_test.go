package pipeline_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/zhangzongchu2019/dingwei/internal/dw05/pipeline"
)

// 现在这一套解析器把下面五样全部判死：
//   - **空行**：出口上一行空白都不许有（记录之间不留空行，末尾恰好一个换行）；
//   - **未知事件**：事件名必须在白名单里，`level=info event=dw05.` 这个前缀
//     本身不作数；
//   - **截断**：每条记录必须整条解析得开——引号成对、没有悬空的 `key=`、
//     该事件要求的字段一个不缺；
//   - **重复**：同一条记录、或同一个 (事件, msg_id, 阶段) 出现两次都拒；
//   - **顺序与次数**：各场景直接登记期望的事件序列，多一条少一条、换个次序都拒。

// logRecord 是解析出来的一条记录。
type logRecord struct {
	event  string
	fields map[string]string
	raw    string
}

// knownEvents 是白名单。出口上出现别的事件名就是判据没覆盖到的东西，一律拒。
var knownEvents = map[string]bool{
	pipeline.EventLocalBasis:    true,
	pipeline.EventLocalSelfHeal: true,
	eventAdmit:                  true,
}

const eventAdmit = "dw05.admit"

// requiredFields 是每类事件**必须**带齐的字段。缺一个就说明这条记录被截断了，
// 或者产出那一侧漏写了。
var requiredFields = map[string][]string{
	eventAdmit: {"sender", "recipient", "device", "msg_id", "generation",
		"accepted", "may_enqueue", "enqueued", "may_handoff"},
	pipeline.EventLocalBasis: {"machine", "principal", "device", "msg_id",
		"phase", "basis"},
	pipeline.EventLocalSelfHeal: {"machine", "principal", "device", "msg_id",
		"phase", "basis", "evidence_ms"},
}

// scanFields 把一条记录切成 key=value。值可以是带引号的（内部的引号按 \" 转义），
// 也可以是裸 token。整条解析不开就报错——这正是「截断」的判法。
func scanFields(line string) (map[string]string, error) {
	fields := map[string]string{}
	i := 0
	for i < len(line) {
		if line[i] == ' ' {
			if i+1 < len(line) && line[i+1] == ' ' {
				return nil, fmt.Errorf("位置 %d 有连续空格", i)
			}
			i++
			continue
		}
		eq := strings.IndexByte(line[i:], '=')
		if eq < 0 {
			return nil, fmt.Errorf("位置 %d 起的 %q 不是 key=value", i, line[i:])
		}
		key := line[i : i+eq]
		if key == "" || strings.ContainsAny(key, "\" ") {
			return nil, fmt.Errorf("位置 %d 的键 %q 不合法", i, key)
		}
		i += eq + 1
		if i >= len(line) {
			return nil, fmt.Errorf("键 %q 后面没有值（记录被截断）", key)
		}
		var val string
		if line[i] == '"' {
			i++
			var sb strings.Builder
			closed := false
			for i < len(line) {
				c := line[i]
				if c == '\\' && i+1 < len(line) {
					sb.WriteByte(c)
					sb.WriteByte(line[i+1])
					i += 2
					continue
				}
				if c == '"' {
					i++
					closed = true
					break
				}
				sb.WriteByte(c)
				i++
			}
			if !closed {
				return nil, fmt.Errorf("键 %q 的值没有收尾引号（记录被截断）", key)
			}
			if i < len(line) && line[i] != ' ' {
				return nil, fmt.Errorf("键 %q 的值收尾引号后面缺分隔空格（字段粘连）：%q",
					key, line[i:])
			}
			val = sb.String()
		} else {
			j := strings.IndexByte(line[i:], ' ')
			if j < 0 {
				val, i = line[i:], len(line)
			} else {
				val, i = line[i:i+j], i+j
			}
			if val == "" {
				return nil, fmt.Errorf("键 %q 的值是空的", key)
			}
			if strings.ContainsAny(val, "\"") {
				return nil, fmt.Errorf("键 %q 的裸值里有引号（未闭合或该加引号）：%q",
					key, val)
			}
			if strings.Contains(val, "=") {
				return nil, fmt.Errorf("键 %q 的裸值里有等号（字段粘连）：%q", key, val)
			}
		}
		if _, dup := fields[key]; dup {
			return nil, fmt.Errorf("键 %q 在同一条记录里出现两次", key)
		}
		fields[key] = val
	}
	return fields, nil
}

// parseRecords 是纯函数版的解析器：拒绝的理由以 error 回出，便于直接固定成读数。
func parseRecords(out string) ([]logRecord, error) {
	if out == "" {
		return nil, nil
	}
	if !strings.HasSuffix(out, "\n") {
		return nil, fmt.Errorf("最后一条记录没有收尾换行（被截断了）: %q", out)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	var recs []logRecord
	seenRaw := map[string]bool{}
	seenKey := map[string]bool{}
	for idx, line := range lines {
		if strings.TrimSpace(line) == "" {
			return nil, fmt.Errorf("第 %d 行是空行——出口上不许有空行", idx+1)
		}
		rest, ok := strings.CutPrefix(line, "level=info event=")
		if !ok {
			return nil, fmt.Errorf("第 %d 行不是一条完整记录（没有记录头）: %q", idx+1, line)
		}
		event := rest
		if sp := strings.IndexByte(rest, ' '); sp >= 0 {
			event, rest = rest[:sp], rest[sp:]
		} else {
			rest = ""
		}
		if !knownEvents[event] {
			return nil, fmt.Errorf("第 %d 行是**未知事件** %q——"+
				"判据只认白名单里的事件，同前缀不作数", idx+1, event)
		}
		fields, err := scanFields(rest)
		if err != nil {
			return nil, fmt.Errorf("第 %d 行解析不开（%w）: %q", idx+1, err, line)
		}
		var missing []string
		for _, k := range requiredFields[event] {
			if _, okf := fields[k]; !okf {
				missing = append(missing, k)
			}
		}
		if fields["basis"] == pipeline.LocalBasisHistory {
			if _, okf := fields["evidence_ms"]; !okf {
				missing = append(missing, "evidence_ms(history 必填)")
			}
		}
		if len(missing) > 0 {
			sort.Strings(missing)
			return nil, fmt.Errorf("第 %d 行的 %s 记录缺字段 %v（截断或漏写）",
				idx+1, event, missing)
		}
		if seenRaw[line] {
			return nil, fmt.Errorf("第 %d 行与前面某一条**一字不差地重复**", idx+1)
		}
		seenRaw[line] = true
		key := event + "\x00" + fields["msg_id"] + "\x00" + fields["phase"]
		if seenKey[key] {
			return nil, fmt.Errorf("(事件 %s, msg_id %q, 阶段 %q) 这一组出现了两次",
				event, fields["msg_id"], fields["phase"])
		}
		seenKey[key] = true
		recs = append(recs, logRecord{event: event, fields: fields, raw: line})
	}
	return recs, nil
}

// —— 下面这些**一律是纯函数**：拒绝的理由以 error 回出，由各场景在**自己的
// 用例体里**判红。

// wantEvents 核事件的**类型、顺序与次数**。
func wantEvents(recs []logRecord, want ...string) error {
	got := make([]string, 0, len(recs))
	for _, r := range recs {
		got = append(got, r.event)
	}
	if len(got) != len(want) {
		return fmt.Errorf("事件条数不符，期望 %v、实为 %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("第 %d 条事件应为 %s，实为 %s（顺序或类型不符）；"+
				"整串实为 %v", i+1, want[i], got[i], got)
		}
	}
	return nil
}

// checkEvents 一次做完「严格解析 ＋ 核事件序列」。
func checkEvents(content string, want ...string) ([]logRecord, error) {
	recs, err := parseRecords(content)
	if err != nil {
		return nil, err
	}
	if err := wantEvents(recs, want...); err != nil {
		return nil, err
	}
	return recs, nil
}

// pickRecord 取出唯一的那一条指定事件。
func pickRecord(recs []logRecord, event string) (logRecord, error) {
	var found []logRecord
	for _, r := range recs {
		if r.event == event {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		return logRecord{}, fmt.Errorf("%s 应当恰好一条，实为 %d 条", event, len(found))
	}
	return found[0], nil
}

// admitRecord 严格解析之后取出那条受理记录的原文。
func admitRecord(content string) (string, error) {
	recs, err := parseRecords(content)
	if err != nil {
		return "", err
	}
	r, err := pickRecord(recs, eventAdmit)
	if err != nil {
		return "", err
	}
	return r.raw, nil
}

// noLocalTrace 核「一条归属痕迹都没留」。
func noLocalTrace(content string) error {
	recs, err := parseRecords(content)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if r.event == pipeline.EventLocalBasis || r.event == pipeline.EventLocalSelfHeal {
			return fmt.Errorf("留下了放行痕迹: %s", r.raw)
		}
	}
	return nil
}

// TestR14_ParserRejectsTheFourConstructions 把解析器自己的**七种**拒绝固定成读数。
func TestR14_ParserRejectsTheFourConstructions(t *testing.T) {
	good := "level=info event=dw05.local_basis machine=\"m\" principal=\"p\" " +
		"device=\"d\" msg_id=\"x\" phase=write_inbox basis=registry\n"
	if _, err := parseRecords(good); err != nil {
		t.Fatalf("前提不成立: 合法记录被判红: %v", err)
	}
	cases := []struct{ name, content, want string }{
		{"额外空行", good + "\n", "空行"},
		{"字段间缺分隔（带引号的值后面直接接下一个键）",
			"level=info event=dw05.local_basis machine=\"m\"principal=\"p\" " +
				"device=\"d\" msg_id=\"x\" phase=write_inbox basis=registry\n",
			"缺分隔空格"},
		{"裸值里有未闭合的引号",
			"level=info event=dw05.local_basis machine=\"m\" principal=\"p\" " +
				"device=\"d\" msg_id=\"x\" phase=write\"inbox basis=registry\n",
			"引号"},
		{"裸值里有等号（字段粘连）",
			"level=info event=dw05.local_basis machine=\"m\" principal=\"p\" " +
				"device=\"d\" msg_id=\"x\" phase=write_inbox basis=registry=extra\n",
			"等号"},
		{"同前缀未知事件",
			good + "level=info event=dw05.local_unknown machine=\"m\" principal=\"p\" " +
				"device=\"d\" msg_id=\"x\" phase=write_inbox basis=registry\n",
			"未知事件"},
		{"截断的记录",
			good + "level=info event=dw05.local_basis machine=\"m\" principal=\"p",
			"截断"},
		{"重复的记录", good + good, "重复"},
	}
	// 白名单里没有的**合法新事件**必须明确报失败：产品那边新加一类记录时，
	// 判据要立刻红，而不是默默放过去。
	t.Run("新事件未登记即报失败", func(t *testing.T) {
		_, err := parseRecords(good +
			"level=info event=dw05.local_purge machine=\"m\" principal=\"p\" " +
			"device=\"d\" msg_id=\"x\" phase=write_inbox basis=registry\n")
		if err == nil {
			t.Fatal("[DW05-MUT-T-R15W] 目标断言失败: 出口上出现了判据没登记过的事件，" +
				"却被放过去了——新事件必须先登记名字与字段，再由场景断言限制顺序与次数")
		}
		if !strings.Contains(err.Error(), "未知事件") {
			t.Fatalf("目标断言失败: 拒绝理由应点明未知事件，实为 %v", err)
		}
	})

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := parseRecords(c.content)
			if err == nil {
				t.Fatalf("[DW05-MUT-T-R14P] 目标断言失败: %s 这种构造没有被判红——"+
					"只看前缀、丢空行的判法正是这么被糊弄过去的", c.name)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("目标断言失败: 拒绝理由应点明 %q，实为 %v", c.want, err)
			}
		})
	}
}
