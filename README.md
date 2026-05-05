# NodePulse

轻量级服务器探针管理系统，支持 Linux / Windows Agent，卡片式管理面板，单容器 Docker 部署。

## 特性

- **低内存占用**：Go 编写，面板 ~15MB，Agent ~8MB 运行时内存
- **卡片式面板**：直观的服务器状态卡片，在线/离线一目了然
- **加密通信**：Agent 与面板之间使用 AES-256-GCM 加密通信
- **安全登录**：SHA-256 客户端密码哈希 + bcrypt 存储，防爆破登录保护
- **远程命令执行**：通过面板向任意 Agent 发送 Shell 命令，实时查看输出
- **自动刷新**：面板可见时 2s/次自动刷新，切换标签后暂停，节省资源
- **一键安装/卸载**：Agent 支持从面板或 GitHub 拉取安装脚本
- **备份导入/导出**：支持 JSON 格式数据备份与恢复
- **单容器部署**：Docker 一键部署，SQLite 数据库，无需外部依赖
- **跨平台 Agent**：支持 Linux (systemd) 和 Windows (计划任务)

## 快速开始

### 面板部署 (Docker)

```bash
# 克隆仓库
git clone https://github.com/poouo/nodepulse.git
cd nodepulse

# 修改默认密码 (settings.yaml)
# auth.admin_password: "your-password"

# 启动
docker-compose up -d

# 访问 http://localhost:5000
# 默认账号: admin / admin
```

### Agent 安装

在面板中创建服务器后，点击「安装指南」按钮，复制安装命令在目标服务器上执行。

**从面板拉取 (推荐，自动获取 API Key)：**

Linux:
```bash
curl -sSfL http://<面板地址>:5000/api/agent/install.sh?server_id=<ID>&panel_url=<面板地址> | sudo bash
```

Windows:
```powershell
powershell -Command "Invoke-WebRequest http://<面板地址>:5000/api/agent/install.ps1?server_id=<ID>&panel_url=<面板地址> -OutFile install.ps1; .\install.ps1"
```

**从 GitHub 拉取 (需要手动配置 API Key)：**

Linux:
```bash
curl -sSfL https://raw.githubusercontent.com/poouo/nodepulse/main/agent/scripts/install.sh | sudo bash
```

Windows:
```powershell
powershell -Command "Invoke-WebRequest https://raw.githubusercontent.com/poouo/nodepulse/main/agent/scripts/install.ps1 -OutFile install.ps1; .\install.ps1"
```

### Agent 卸载

Linux:
```bash
curl -sSfL http://<面板地址>:5000/api/agent/uninstall.sh | sudo bash
```

Windows:
```powershell
powershell -Command "Invoke-WebRequest http://<面板地址>:5000/api/agent/uninstall.ps1 -OutFile uninstall.ps1; .\uninstall.ps1"
```

## 技术栈

- **后端**: Go 1.25 (net/http 标准库路由)
- **数据库**: SQLite (modernc.org/sqlite, 纯 Go 实现)
- **前端**: 原生 HTML/CSS/JS (零框架, 无构建步骤)
- **认证**: JWT (HS256) + bcrypt + SHA-256
- **加密**: AES-256-GCM (Agent ↔ 面板通信)
- **Agent**: Go 独立二进制, 无外部依赖

## 项目结构

```
nodepulse/
├── main.go                # 面板入口
├── cmd/agent/main.go      # Agent 入口
├── config/                # 配置加载
├── database/              # SQLite 初始化 & schema
├── handlers/              # API 处理器
├── middleware/             # JWT / API Key / 频率限制
├── agent/scripts/         # Agent 安装/卸载脚本
├── static/                # 前端静态资源 (embed)
├── Dockerfile             # 多阶段构建
├── docker-compose.yml     # Docker 部署配置
└── settings.yaml          # 配置文件
```

## 安全特性

| 特性 | 说明 |
|------|------|
| 密码传输 | 客户端 SHA-256 哈希后传输，服务器永不接触明文 |
| 密码存储 | bcrypt 加盐哈希存储 |
| 登录保护 | IP 级别频率限制 (5次/分钟，封禁5分钟) |
| Agent 通信 | AES-256-GCM 加密，API Key 作为预共享密钥 |
| Agent 认证 | 每服务器独立 API Key，支持 Key 轮换 |
| SQL 注入防护 | 全部参数化查询 |

## API 概览

### Web 接口 (JWT 认证)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/login` | 登录 |
| GET | `/api/dashboard` | 仪表盘统计 |
| CRUD | `/api/servers` | 服务器管理 |
| CRUD | `/api/commands` | 命令管理 |
| GET/PUT | `/api/settings` | 系统设置 |
| GET/POST | `/api/backup/*` | 备份导入/导出 |

### Agent 接口 (API Key 认证，加密通信)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/agent/register` | Agent 注册 |
| POST | `/api/agent/heartbeat` | 心跳上报 |
| GET | `/api/agent/poll` | 拉取待执行命令 |
| POST | `/api/agent/command/{id}/*` | 命令生命周期回调 |

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `PROBE_DB_PATH` | SQLite 数据库路径 | `data/probe.db` |
| `PROBE_JWT_SECRET` | JWT 签名密钥 | 自动生成 |

## 作者

**poouo**

- GitHub: [@poouo](https://github.com/poouo)

## 开源协议

[MIT](LICENSE)

---

<p align="center">Made with ❤️ by <a href="https://github.com/poouo">poouo</a></p>
