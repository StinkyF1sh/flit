# Flit

Flit 是一款基于 Go 和 MyGo Native 的原生 AI 助手，强调快捷键优先、键盘操作和本地数据管理。

## 特点

- 使用原生桌面 UI，不依赖 WebView、HTML 或前端框架。
- 支持主窗口与快捷助手，适合快速提问、粘贴图片和继续对话。
- 通过协议适配层连接不同模型服务，协议和供应商配置彼此独立。
- 会话、配置和附件由本机管理；凭据使用平台安全存储。
- UI 组件与业务逻辑分层，保持窗口行为、会话状态和协议实现可替换。

## 工程结构

- `cmd/flit`：应用入口和界面组合。
- `internal/app`：应用编排与运行时协作。
- `internal/domain`：产品实体和值类型。
- `internal/protocol`：模型协议适配。
- `internal/storage`：本地数据库和附件存储。
- `internal/credentials`：凭据存储抽象与实现。
- `internal/platform`：操作系统能力适配。

## 开发

Go 版本、依赖版本和工程规则以仓库文件为准。常用命令：

```powershell
go mod tidy
go test ./...
go vet ./...
go run ./cmd/flit
```

构建产物、测试数据、本地配置和真实凭据不得提交。系统安全存储不可用时，不得将凭据回退到明文保存。
