![Larkite](./images/banner.png)

# Larkite 🐦 `v0.1.0`

> **极简 · 现代 · 跨平台原生飞书 / Lark 客户端**  
> 基于 **Go + [NSGo](https://github.com/nsgo-dev/nsgo)** 构建，一套代码原生编译至 **macOS / Windows / Linux / iOS / Android / Web**。

## 🌟 核心特性

- 🚀 **跨平台原生架构**：基于 Go 与 NSGo 原生渲染引擎构建，支持桌面端（macOS、Windows、Linux）与移动端（iOS、Android）自适应布局（桌面分栏 / 移动端单栏导航），并在支持的 Apple 平台上启用 Liquid Glass 材质效果。
- 🔐 **多模式与多账号认证**：
  - **飞书 / Lark 网页授权登录 (OAuth 2.0)**：内置本地 Loopback HTTP 回调服务（`http://127.0.0.1:8989/callback`），浏览器授权后自动捕获 Code 并完成 Token 交换与刷新。
  - **自建应用免登录 (`tenant_access_token`)**：配置 `App ID` 与 `App Secret` 即可直接以应用/机器人身份连接。
  - **Direct Access Token**：支持直接输入现有 `user_access_token` 或 `tenant_access_token` 快速调试。
  - **多账号与凭证导入导出**：支持多账号独立会话与缓存隔离，支持通过配置链接 / 二维码跨设备导入凭证。
- 💬 **会话、消息与富媒体**：
  - 会话列表、未读计数与实时搜索过滤，支持后台轮询拉取更新。
  - 富消息气泡渲染：支持文本、富文本（Post）、交互卡片（Interactive Card）、回复引用、@提及、链接预览、图片、视频、文件与贴纸。
  - 消息输入框（Composer）：支持附件、图片粘贴、草稿保存与系统 Emoji 面板，内置媒体全屏预览与本地缓存。
  - 基于 `modernc.org/sqlite` 的纯 Go 本地结构化缓存与媒体磁盘配额管理。
- 🎨 **主题与外观定制**：
  - 支持浅色 / 深色 / 跟随系统模式、自定义强调色（Accent）与材质切换（Liquid Glass / Blur / Solid）。
  - 支持内置壁纸与自定义壁纸，兼容 Telegram `.tdesktop-theme` / `.attheme` 主题预设导入。
- 🛠️ **设置中心与开发者工具**：
  - 提供通用、账号、凭证、外观、通知、数据与存储、网络代理、轮询、省电及开发者选项（OpenAPI 实时调试台等）。

---

## 📁 目录架构

```text
Larkite/
├── app.go                      # 应用入口与 Root 组件
├── app_test.go                 # 集成测试
├── nsgo.yaml                   # NSGo 项目与跨平台打包配置
├── go.mod / go.sum             # Go 依赖与 nsgo tool 声明
├── assets/                     # 应用图标与 SVG 图标资源
├── images/                     # README 展示资源
├── .github/workflows/          # CI 验证与跨平台 Release 工作流
│   ├── ci.yml
│   └── release.yml
└── internal/
    ├── assets/wallpapers/      # 内置聊天壁纸资源
    ├── models/                 # 认证、会话、消息、设置与共享配置模型
    ├── services/               # 飞书 OpenAPI 客户端、OAuth 回调、SQLite 缓存、通知等
    ├── state/                  # 全局与模块响应式状态管理
    ├── theme/                  # 主题引擎与 Telegram 主题预设解析
    └── views/                  # 登录、主界面、消息列表、输入框及设置页面视图
```

---

## ⚙️ 快速上手与跨平台编译

### 环境要求

- **Go**：`1.27.3` 及以上（详见 [go.mod](go.mod)）
- **NSGo**：通过 `go.mod` 中的 `tool github.com/nsgo-dev/nsgo/cmd/nsgo` 管理，无需额外全局安装
- **Xcode**：仅编译/打包 `macos_*`（DMG）或 `ios` / `ios_simulator` 时需要在 macOS 上安装

### 1. 检查、测试与本地运行

```bash
# 检查运行环境与可用目标平台
go tool nsgo doctor

# 静态检查（支持指定跨平台目标）
go tool nsgo check

# 运行单元测试
go tool nsgo test

# 启动开发模式（默认使用 nsgo.yaml 中的 dev.target: native）
go tool nsgo dev

# 指定其他开发目标（如 web / ios_simulator / android）
go tool nsgo dev -target web
```

### 2. 跨平台编译打包

默认构建目标配置在 [nsgo.yaml](nsgo.yaml) 中（`macos_arm64`、`windows_x64`、`ios_simulator`、`android_arm64`），输出目录为 `dist/` 与 `dist/releases/`：

```bash
# 按 nsgo.yaml 默认目标构建
go tool nsgo build

# 在 Linux / macOS 上交叉编译桌面端与移动端安装包
go tool nsgo build -target linux_x64,linux_arm64,windows_x64,windows_arm64,android_arm64,web

# 在 macOS 上构建 Apple 平台（.app / .dmg / iOS Simulator）
go tool nsgo build -target macos_arm64,macos_x64,ios_simulator
```

---

## 🔑 飞书开放平台配置

1. 在 [飞书开放平台](https://open.feishu.cn/)（或 Lark Open Platform）创建企业自建应用。
2. 在 **开发配置 -> 安全设置 -> 重定向 URL** 中添加：
   ```text
   http://127.0.0.1:8989/callback
   ```
3. 在 **开发配置 -> 权限管理** 中按需申请以下权限：
   - 获取群信息：`im:chat:readonly` 或 `im:chat`
   - 读取/发送消息：`im:message`、`im:message:send_as_bot` 等
   - 获取用户基本信息：`contact:user.base:readonly`
   - 获取离线刷新 Token：`offline_access`
4. 在 **添加能力** 中添加「机器人」能力并发布版本。
5. 在应用中输入 `App ID` 和 `App Secret`，点击「飞书授权登录」或使用 Tenant Token 模式即可开始使用。
