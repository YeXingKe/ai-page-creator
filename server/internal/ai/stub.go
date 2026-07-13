package ai

import (
	"fmt"
	"strings"
	"time"
)

// StubService AI 服务的桩实现：返回带 ```html 代码块的示例响应，
// 分块推送以模拟流式效果。真实实现见 TODO。
type StubService struct{}

// NewStubService 构造桩 AI 服务。
func NewStubService() *StubService {
	return &StubService{}
}

// GenerateCodeStream 产出示例代码流。
// TODO: 替换为真实 DeepSeek OpenAI 兼容流式调用（config.ai.base_url/api_key/model）。
func (s *StubService) GenerateCodeStream(codeGenType, userMessage string, appID int64) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		full := stubCode(codeGenType, userMessage)
		// 按字符块分片，模拟 token 流。
		const chunkSize = 24
		runes := []rune(full)
		for i := 0; i < len(runes); i += chunkSize {
			end := i + chunkSize
			if end > len(runes) {
				end = len(runes)
			}
			out <- string(runes[i:end])
			time.Sleep(20 * time.Millisecond)
		}
	}()
	return out
}

// stubCode 依据生成类型返回示例代码（含 markdown 代码块，与真实模型输出格式一致）。
func stubCode(codeGenType, userMessage string) string {
	title := strings.TrimSpace(userMessage)
	if title == "" {
		title = "AI 生成页面"
	}
	switch codeGenType {
	case CodeGenMultiFile:
		return fmt.Sprintf("这是根据你的需求「%s」生成的多文件示例（桩实现）：\n\n"+
			"```html\n<!DOCTYPE html>\n<html lang=\"zh\">\n<head>\n<meta charset=\"UTF-8\">\n"+
			"<link rel=\"stylesheet\" href=\"style.css\">\n<title>%s</title>\n</head>\n<body>\n"+
			"<h1>%s</h1>\n<script src=\"script.js\"></script>\n</body>\n</html>\n```\n\n"+
			"```css\nbody{font-family:sans-serif;margin:2rem;}\nh1{color:#4f46e5;}\n```\n\n"+
			"```javascript\nconsole.log('hello from stub');\n```\n", title, title, title)
	default:
		return fmt.Sprintf("这是根据你的需求「%s」生成的示例页面（桩实现）：\n\n"+
			"```html\n<!DOCTYPE html>\n<html lang=\"zh\">\n<head>\n<meta charset=\"UTF-8\">\n"+
			"<title>%s</title>\n<style>body{font-family:sans-serif;margin:2rem;}"+
			"h1{color:#4f46e5;}</style>\n</head>\n<body>\n<h1>%s</h1>\n"+
			"<p>由 AI 页面生成器（桩）创建。</p>\n</body>\n</html>\n```\n", title, title, title)
	}
}
