package ai

import "strings"

// StubRouter 代码生成类型路由的桩实现：按关键词粗略判断。
// TODO: 替换为真实模型结构化输出（codegen-routing-system-prompt.txt）。
type StubRouter struct{}

// NewStubRouter 构造桩路由。
func NewStubRouter() *StubRouter {
	return &StubRouter{}
}

// Route 依据关键词返回生成类型，默认 html。
func (r *StubRouter) Route(userPrompt string) string {
	p := strings.ToLower(userPrompt)
	switch {
	case containsAny(p, "管理系统", "后台", "看板", "dashboard", "admin", "vue", "应用", "多页面"):
		return CodeGenVueProject
	case containsAny(p, "博客", "官网", "作品集", "portfolio", "blog", "多文件"):
		return CodeGenMultiFile
	default:
		return CodeGenHTML
	}
}

// containsAny 判断字符串是否包含任一子串。
func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
