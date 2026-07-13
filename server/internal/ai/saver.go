package ai

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// 代码块正则：匹配 ```lang\n...``` 形式。
var (
	htmlBlockRe = regexp.MustCompile("(?is)```html\\s*\\n(.*?)```")
	cssBlockRe  = regexp.MustCompile("(?is)```css\\s*\\n(.*?)```")
	jsBlockRe   = regexp.MustCompile("(?is)```(?:javascript|js)\\s*\\n(.*?)```")
)

// SaveCode 解析完整 AI 响应并按生成类型写盘。
// 目录格式 outputDir/{codeGenType}_{appId}/，对齐 Java CodeFileSaver。
func SaveCode(outputDir, codeGenType string, appID int64, fullResponse string) error {
	dirName := codeGenType + "_" + strconv.FormatInt(appID, 10)
	dirPath := filepath.Join(outputDir, dirName)
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return err
	}

	switch codeGenType {
	case CodeGenMultiFile:
		html := firstGroup(htmlBlockRe, fullResponse)
		css := firstGroup(cssBlockRe, fullResponse)
		js := firstGroup(jsBlockRe, fullResponse)
		if html == "" {
			html = fullResponse
		}
		if err := writeFile(dirPath, "index.html", html); err != nil {
			return err
		}
		if err := writeFile(dirPath, "style.css", css); err != nil {
			return err
		}
		if err := writeFile(dirPath, "script.js", js); err != nil {
			return err
		}
	default:
		// HTML 单文件：取 ```html 代码块，取不到则用整段。
		html := firstGroup(htmlBlockRe, fullResponse)
		if html == "" {
			html = fullResponse
		}
		if err := writeFile(dirPath, "index.html", html); err != nil {
			return err
		}
	}
	return nil
}

// firstGroup 返回正则首个捕获组（去除首尾空白），无匹配返回空串。
func firstGroup(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// writeFile 内容非空才写入文件。
func writeFile(dir, name, content string) error {
	if strings.TrimSpace(content) == "" {
		return nil
	}
	return os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
}
