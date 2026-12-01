package bus

import (
	"github.com/zhangzongchu2019/dingwei/internal/model"
	"github.com/zhangzongchu2019/dingwei/internal/redact"
)

func protectContactCode(m model.Message) model.Message {
	if m.SensitiveContent == "" && redact.ContactCodeContent(m.Content) {
		m.SensitiveContent = m.Content
	}
	return m
}
