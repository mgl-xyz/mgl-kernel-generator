# mgl-kernel-generator

**模板驱动**的代码生成器：连接数据库、导入表结构元数据，用 Go `text/template` 渲染出任意语言的源码。**不绑定**特定语言或框架——模板写什么，就生成什么。

English: [README.md](README.md)

[![Docker](https://github.com/mgl-ee/mgl-kernel-generator/actions/workflows/docker.yml/badge.svg)](https://github.com/mgl-ee/mgl-kernel-generator/actions/workflows/docker.yml)

## 它是什么

| 层次 | 作用 |
|------|------|
| **元数据** | SQLite 存表/字段配置；业务库通过多数据源提供 schema |
| **上下文** | 表名、字段、类型、主键、查询/列表/编辑开关、树表选项、包名等 |
| **模板** | Go `text/template`（`.tmpl`）——输出语法、目录结构、目标技术栈全由模板决定 |
| **交付** | Web 预览、ZIP 下载、写入目录；内嵌管理端 + REST API |

仓库**自带一套默认模板**（Java、MyBatis XML、Vue、TypeScript、SQL），只是开箱示例，不是能力上限。换成 Rust、Go、Python、PHP 或纯 SQL，做法一样：**写好模板并注册即可**。

扩展说明见 [docs/templates.md](docs/templates.md)。

## 特性

- **Go 单二进制**，内嵌 Web 管理端
- **多数据源**：MySQL、PostgreSQL、Oracle、SQL Server
- **CRUD / 树表** 两种模板分类（决定跑哪些模板文件）
- **按模块导出**，可只生成部分模板
- **可选 AI**：字段注释建议、批量配置辅助

## 环境要求

- Go 1.26+（源码构建）或 [Docker](#docker)
- Node.js 20+（仅前端构建/开发）

## 快速开始

```bash
git clone https://github.com/mgl-ee/mgl-kernel-generator.git
cd mgl-kernel-generator

make dev    # API :8090，Vite :5173 → http://127.0.0.1:5173
make build  # UI 打进 bin/mgl-gen
./bin/mgl-gen   # http://127.0.0.1:8090
```

流程：配置数据源 → 导入表 → 在界面调整字段 → 预览 / 下载。

## 自带模板包（默认）

当前内置并注册的模板：

| 模板路径 | 典型输出 |
|----------|----------|
| `go/java/*.java.tmpl` | 分层 Java 源码 |
| `go/xml/mapper.xml.tmpl` | MyBatis Mapper XML |
| `go/sql/**/*.tmpl` | SQL 脚本（按数据库方言） |
| `go/ts/*.ts.tmpl` | TypeScript API / 类型 |
| `go/vue/*.vue.tmpl` | Vue 管理端页面 |

在 `internal/render/templates/go/` 增改 `.tmpl`，并在 `internal/gen/export.go`、`internal/gen/context.go` 的 `OutputFileName` 中注册即可扩展。

## 配置

```bash
mkdir -p ~/.config/mgl-kernel-generator
cp config/config.example.yaml ~/.config/mgl-kernel-generator/config.yaml
```

| 项 | 默认 |
|----|------|
| 配置文件 | `~/.config/mgl-kernel-generator/config.yaml` |
| SQLite | `~/.config/mgl-kernel-generator/generator.db` |
| 监听 | `:8090` |

[docs/configuration.md](docs/configuration.md) · `./bin/mgl-gen -config /path/to/config.yaml`

## Docker

```bash
docker build -t mgl-kernel-generator:local .
docker run --rm -p 8090:8090 -v mgl-gen-data:/data mgl-kernel-generator:local
```

镜像：`ghcr.io/mgl-ee/mgl-kernel-generator:latest`

## 目录结构

| 路径 | 说明 |
|------|------|
| `cmd/mgl-gen/` | 服务入口 |
| `web/` | 管理端（Vue 3） |
| `internal/render/templates/go/` | 运行时模板 |
| `internal/render/templates/vm/` | Velocity 参照（不参与渲染） |
| `internal/gen/` | 模板列表、输出路径、渲染上下文 |
| `internal/metadata/` | 各数据库 schema 读取 |

## API

- `/tool/gen/*` — 代码生成
- `/generator/dataSourceConfigurations/*` — 数据源
- `/health`

[docs/api.md](docs/api.md)

## 开发

```bash
make dev
make build
go test ./...
```

## 参与贡献

[CONTRIBUTING.md](CONTRIBUTING.md)

## 许可证

[Apache License 2.0](LICENSE)。
