# 用 Go 重写 ai-page-gen-backend（Java）

用 Go + Gin + GORM + Redis 在 `server/` 中重写 Java 后端，对齐前端 `web/` 已有的 API 契约（真正的事实来源）。本轮先搭完整骨架，AI 生成部分用桩实现（返回可用的假数据流），保证前后端能全链路跑通。

## 契约要点（必须严格对齐前端）
- context-path `/api`，端口 `8123`（前端 vite 代理 + `config/env.ts` 都指向它）。
- 统一响应信封 `BaseResponse{ code, data, message }`，成功 `code=0`；错误码对齐 Java `ErrorCode`（40100 未登录、40101 无权限、42900 限流等）。前端拦截器靠 `code===40100` 跳登录。
- JSON 字段全部 **camelCase**（`userAccount`、`appName`、`codeGenType`、`deployKey`…）。
- 分页对象对齐 MyBatis-Flex `Page`：`{ records, pageNumber, pageSize, totalPage, totalRow, optimizeCountQuery }`。
- 会话：Cookie（前端 `withCredentials: true`）+ Redis 存登录态，30 天过期。登录态里存 `user_login`。
- 密码：MD5(password + 盐 `"mason"`)，与 Java 一致，保证已有账号可迁移。
- 时间字段序列化为字符串 `"2006-01-02 15:04:05"`（dayjs 可解析）。
- SSE：`GET /app/chat/gen/code?appId=&message=`，`EventSource` 消费；每帧 `data: {"d":"<chunk>"}`，结束发 `event: done`。

## 关键实现决策
- **ID 用自增 bigint**（GORM auto-increment），不用雪花。SQL 建表本就是 `bigint auto_increment`，且自增 ID 在 JS 安全整数范围内，避免 `id?: number` 精度丢失。
- **软删除** 用 `isDelete` tinyint 标志位（`gorm.io/plugin/soft_delete`，flag 模式），对齐 Java 逻辑删除。
- **列名** 显式用 `gorm:"column:userAccount"` 标签（DB 是 camelCase 列）。
- **AI 桩实现**：`AIService` 定义接口，桩返回分块的示例 HTML 流；路由服务桩按关键词返回 `html`/`multi_file`/`vue_project`。真实 DeepSeek 调用留 TODO，key 在 config 占位。

## 目录结构（server/）
```
server/
├── main.go                     # 装配 config→db→redis→router
├── config.yaml / config.example.yaml   # 加 redis、ai(base_url/api_key/model)、deploy
├── internal/
│   ├── config/                 # 扩展 Redis/AI/Deploy 配置
│   ├── database/               # GORM MySQL + AutoMigrate 三张表
│   ├── redisclient/            # go-redis 客户端
│   ├── models/                 # User / App / ChatHistory 实体 + 建表标签
│   ├── dto/                    # 请求体 + VO + BaseResponse + Page
│   ├── response/               # ResultUtils 等价：Success/Error + ErrorCode
│   ├── middleware/             # 会话解析、AuthCheck(admin)、限流(Redis)、CORS
│   ├── session/                # Redis session store（存取登录用户）
│   ├── handler/                # gin handler：user/app/chatHistory/health/static
│   ├── service/                # user/app/chatHistory 业务逻辑
│   └── ai/                     # AIService 接口 + 桩实现 + 路由桩 + 代码保存器
└── tmp/code_output, tmp/code_deploy   # 生成/部署目录
```

## 端点清单（全部实现）
- **user**: `/register` `/login` `/get/login` `/logout` `/add`(admin) `/get`(admin) `/get/vo` `/delete`(admin) `/update`(admin) `/list/page/vo`(admin)
- **app**: `/add` `/update` `/delete` `/get/vo` `/my/list/page/vo` `/good/list/page/vo` `/deploy` `/download/{appId}` `/chat/gen/code`(SSE, 限流 5/60s/user) + admin: `/admin/delete` `/admin/update` `/admin/list/page/vo` `/admin/get/vo`
- **chatHistory**: `/app/{appId}`(游标分页, `lastCreateTime`) `/admin/list/page/vo`(admin)
- **health**: `/health/`
- **static**: `/static/{deployKey}/**`（部署产物预览，默认 index.html，目录重定向）

> 注：Java 的 `AppController` 缺 `/app/deploy` 端点但前端要调它、service 也实现了 `deployApp`——我按前端契约**补上** `/app/deploy`。

## 步骤
1. 扩展 `config.yaml` + `internal/config`（redis / ai / deploy 字段）。
2. Redis 客户端 + session store。
3. 三个 models + `AutoMigrate`（列名/软删除标签）。
4. `response` 包（BaseResponse/ErrorCode/Page）+ dto（请求体、VO）。
5. middleware：CORS、session、AuthCheck、Redis 限流。
6. service 层：user（注册/登录/脱敏/查询）、app（CRUD/权限/部署/VO 组装避免 N+1）、chatHistory（游标分页）。
7. ai 包：接口 + 桩流 + 路由桩 + 代码保存器（html/multi_file 写盘）。
8. handler + 路由装配（`/api` 分组），SSE handler 按 `{"d":..}`+`done` 输出。
9. `go build ./...` 验证编译；梳理 README/CLAUDE.md 里前后端契约那节（端口已一致）。

## 验证
- `go build ./...` 通过。
- 说明手动联调方式：需本地 MySQL(`ai_page_gen`)+Redis；`go run .` 起 8123，`cd web && pnpm dev` 起前端，走注册→登录→建应用→对话(桩流)→部署→预览。
- 真实 AI 需填 `config.yaml` 的 DeepSeek key（占位），本轮桩实现不阻塞联调。

## 不在本轮范围
- 真实 DeepSeek/langchain 调用、Vue 工程 tool-calling 智能体循环、npm 构建、Selenium 截图、精选应用缓存。均留 TODO 注释。
