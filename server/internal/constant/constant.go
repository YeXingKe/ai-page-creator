package constant

// 用户角色，对齐 Java UserConstant。
const (
	DefaultRole = "user"
	AdminRole   = "admin"
)

// 用户登录态键。
const UserLoginState = "user_login"

// 应用相关常量，对齐 Java AppConstant。
const (
	// GoodAppPriority 精选应用优先级。
	GoodAppPriority = 99
	// DefaultAppPriority 默认应用优先级。
	DefaultAppPriority = 0
)

// 代码生成类型，对齐 Java CodeGenTypeEnum 与 ai 包取值。
const (
	CodeGenHTML       = "html"
	CodeGenMultiFile  = "multi_file"
	CodeGenVueProject = "vue_project"
)

// 对话消息类型，对齐 Java ChatHistoryMessageTypeEnum。
const (
	ChatMessageTypeUser = "user"
	ChatMessageTypeAI   = "ai"
)
