// Package ai 封装 AI 代码生成能力。本轮为桩实现：
// 返回可用的示例代码流，保证前后端全链路联通；真实 DeepSeek 调用留 TODO。
package ai

// CodeGenType 代码生成类型取值，对齐 Java CodeGenTypeEnum。
const (
	CodeGenHTML       = "html"
	CodeGenMultiFile  = "multi_file"
	CodeGenVueProject = "vue_project"
)

// Service AI 代码生成服务接口。
// 真实实现应调用 DeepSeek（OpenAI 兼容）流式接口，此处为桩实现。
type Service interface {
	// GenerateCodeStream 按生成类型流式产出代码片段。
	// 返回的 channel 会在生成结束后关闭。
	GenerateCodeStream(codeGenType, userMessage string, appID int64) <-chan string
}

// CodeGenTypeRouter 根据用户 prompt 智能选择生成类型（桩：关键词匹配）。
type CodeGenTypeRouter interface {
	Route(userPrompt string) string
}
