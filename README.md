# ai-page-creator

AI 驱动的页面生成器,采用 monorepo 架构。

## 结构

```
ai-page-creator/
├── web/       前端 (React + TypeScript + Vite)
├── server/    后端 API (Go + GORM + MySQL)
├── Makefile   统一的构建/运行/测试入口
└── .gitignore
```

## 环境要求

- Node.js 20+
- Go 1.25+
- MySQL 8+
- make (Windows 可用 `choco install make` 或 `scoop install make`)

## 快速开始

```bash
# 安装依赖
make install

# 准备后端配置(复制模板后填入本地 MySQL 账号)
cp server/config.example.yaml server/config.yaml

# 在 MySQL 中建库
#   CREATE DATABASE ai_page_creator;

# 分别在两个终端启动
make dev-server   # Go API,默认 :8080
make dev-web      # Vite 前端
```

运行 `make help` 查看全部可用命令(build / test / lint / clean 等)。

## 配置

后端配置在 `server/config.yaml`(含数据库密码,已被 gitignore)。
以 `server/config.example.yaml` 为模板。可用环境变量 `CONFIG_PATH` 指定其他路径。
