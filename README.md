# agp (Go)

`agp` 切换 Antigravity 的 Google 账号，同时保持一份共享 HOME。这是原
`~/.local/bin/agp` bash 脚本的 Go 重写版：同样的命令行、同样的数据布局、
同样的行为，但**一个静态二进制、零运行时依赖、三平台通用**。

## 为什么重写

| | bash 版 | Go 版 |
|---|---|---|
| 运行时依赖 | bash + `python3`（解析 token JSON） | 无 |
| Windows | 不可用 | 支持（单 exe） |
| 安装方式 | 手工放 `~/.local/bin` | `mise use -g github:lrobot/agp` |
| 产物 | 13 KB 脚本 | 2.6–3.0 MB 静态二进制 |
| 交叉编译 | — | `GOOS`/`GOARCH` 两个环境变量 |

行为与原脚本一一对应：`AGP_VAULT`、`AGP_HOMES`、`AGY_PROXY`、`AGP_NO_RUN`、
`AISW_HOME`、`AGP_STRIP_VARS` 全部沿用；vault 文件仍是 `<vault>/<name>.token`
（0600），隔离 HOME 仍在 `<homes>/<name>`，token 仍写到
`~/.gemini/antigravity-cli/antigravity-oauth-token`。

## 构建与测试

```bash
mise run check          # go vet + go test
mise run build 0.1.0    # 六平台产物到 dist/
mise run install-local  # 只编译本机并覆盖 ~/.local/bin/agp
```

## 发布与安装

```bash
mise run release 0.1.0            # 构建 + tag + 推送 + gh release create
mise use -g github:lrobot/agp@0.1.0
mise exec -- agp --version        # 验证
```

资产命名 `agp-<os>-<arch>[.exe]`，正好是 mise `github:` 后端自动打分的格式。

## 使用

```text
agp                      显示当前账号与 vault
agp <name> [args...]     切到 <name>（共享 HOME），然后启动
agp switch <name>        只切换，不启动
agp -j <name> [args...]  独立 HOME 启动，多账号可并发
agp -s <name>            把当前 live 凭证存成 <name>
agp -l [--json]          列出已保存账号；--json 输出机器可读 JSON
agp -a <name>            交互登录新账号并保存
agp -i <name>            从系统钥匙串/secret-service 导入
agp --from-aisw          从 aisw 导入全部 profile
agp -r                   恢复切换前的 live 凭证
agp -w <name>            删除账号及其隔离 HOME
agp statusline           从 stdin 的 JSON 渲染状态栏
```

## 账号列表（list）

`agp -l` 保持原有的文本状态输出。`agp -l --json`（或 `agp --json --list`）只输出
JSON 到 stdout，方便脚本读取：

```json
{
  "current": { "email": "active@example.com", "expiry": "2030-02-01T00:00:00Z" },
  "accounts": [
    { "name": "work", "email": "active@example.com", "expiry": "2030-02-01T00:00:00Z", "active": true }
  ]
}
```

账号按 `name` 排序，`active` 按凭证内容是否与 live 凭证一致判断，不依赖邮箱。
vault 为空时 `accounts` 是 `[]`；没有 live 凭证时 `current.email` 和 `current.expiry`
为空字符串。JSON 不包含 token、refresh token、文件路径或隐藏备份账号。

## 状态栏（statusline）

Antigravity CLI 会把会话 JSON 从 stdin 喂给 `statusLine.command`，渲染它打印的第一行。
原来的实现是 `statusline.sh`（bash + jq + tput），在 Windows 上跑不起来：裸路径的
`.sh` 无法执行（文件关联无效 → `exit status 1 (stderr: )`），WSL 里没有 jq，
msys2 里也没有 jq，`tput` 又没有 terminfo。

`agp statusline` 是同一套布局逻辑的 Go 移植，**三个平台用同一个命令字符串**：

```json
"statusLine": { "type": "command", "command": "agp statusline", "enabled": true }
```

不依赖 bash / jq / tput，也不需要 `~` 展开；agp 已经通过 mise 安装，命令天然在 PATH 上。

移植严格对齐原行为：CJK/emoji 双宽、`…` 截断、取最紧的额度窗口、`5h`/`weekly` 标签、
六档按宽度降级、`terminal_width` 优先于 `COLUMNS`、窄屏退化成 `left,right`。验证方式：

```bash
./scripts/statusline-parity.sh <fixtures-dir>   # 与旧 statusline.sh 逐字节对比
mise run check                                  # 冻结的期望值测试
```

## 额度查询（usage）

```bash
agp usage                  # 所有已保存账号（表格），live 账号标 *
agp usage qq               # 只查指定 vault 账号（详细格式）
agp usage --json           # 脚本用 JSON
agp usage --yaml           # 脚本用 YAML
agp usage --models         # 附加每个模型的剩余额度
agp usage --json --models  # 组合
```

不带账号名时的表格输出（列由各账号实际拥有的额度窗口并集决定）：

```text
account  live  gemini-weekly  gemini-5h  3p-weekly  3p-5h  plan
aron           24.8% (3d5h)   100% (5h)  100%  100%  Google AI Pro (g1-pro-tier)
hd             56.3% (6d3h)      -          -     -  Antigravity Starter Quota (g1-plus-tier)
qq       *     68.7% (4d)     100% (5h)  100%  100%  Google AI Pro (g1-pro-tier)

fetched 2026-12-10T09:24:43+08:00  (* = live credential)
```

百分比右边紧跟的是**剩余重置时间**，紧凑格式：`45m` / `6.5h` / `3d7h` / `4d`（整点不带 `.0`，整天的省略 `0h`）。API 没返回 `resetTime` 的窗口只显示百分比。

- vault 为空时退回只查 live 凭证
- `--json` / `--yaml` 此时是 `{"fetched_at":..., "accounts":[<单账号结构>...]}`，每个账号同为 snake_case
- `--models` 在多账号模式下只进入 JSON/YAML（文本表格不展开模型）
- 单个账号查询失败不会中断其余账号，错误汇总在 `warnings` / `errors[]`；仅当**全部**失败时退出码为 1

输出契约（`--json` / `--yaml` 字段一致，均为 snake_case）：

| 字段 | 含义 |
|---|---|
| `account` / `email` | vault 账号名（live 凭证为 `(live)`）与邮箱 |
| `plan` | 优先 `paidTier`，回退 `currentTier` |
| `project_id` | `loadCodeAssist` 返回的项目 |
| `fetched_at` | RFC3339 时间戳 |
| `groups[].buckets[]` | 额度窗口：`remaining_fraction` / `remaining_percent` / `reset_in`（紧凑）/ `reset_in_seconds` |
| `models[]` | 仅在 `--models` 时出现 |
| `errors[]` | 部分失败不中断（例如免费套餐的 quota summary 403） |

行为说明：

- 凭证过期时自动用 `refresh_token` 续期（OAuth token endpoint），**并把新凭证写回** vault 文件或 live 文件，以免轮换后的 refresh token 丢失；写入保留文件里 agp 不认识的字段。
- 默认打 `daily-cloudcode-pa.googleapis.com`，失败回退 `cloudcode-pa.googleapis.com`；可用 `AGP_BASE_URL` 覆盖。
- 代理沿用启动器那套：`AGY_PROXY` / `ANTIGRAVITY_PROXY` / `ALL_PROXY`，支持 http(s) 与 socks5（`socks5h` 自动映射）。
- User-Agent 是 CLI 指纹（服务端按版本决定可见的模型）；可用 `AGP_USER_AGENT` 覆盖。

## 代理

`AGY_PROXY` 会同时写入 `HTTPS_PROXY`/`HTTP_PROXY`/`ALL_PROXY`，例如
`AGY_PROXY=socks5h://host:7890`。

只影响**构建机**的网络配置（Go 工具链自身的代理）：

```sh
export ALL_PROXY=socks5://proxy:7890          # Go 不认 socks5h 这个 scheme，
export GOPROXY=https://goproxy.cn,direct      # 但 socks5 会把域名交给代理解析
```

## Windows 已知限制

- `-j` 隔离模式靠符号链接共享 `conversations`/`brain` 等目录。非管理员且未开
  Developer Mode 时符号链接会失败，此时 agp 打印一行警告，让该目录保留私有副本，
  不会中断运行。
- `--import` 在 Windows 返回明确错误：agp 强制 `AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1`，
  token 文件本身就是权威来源，不需要从钥匙串导入。
- 无法 `exec` 替换进程，启动走子进程，退出码与输出透传。

## 从 bash 版迁移

```bash
agp -l                      # 先看当前状态
mise run install-local      # 用二进制覆盖 ~/.local/bin/agp
agp -l                      # 输出应与之前一致（vault 与 live 凭证未改变）
```

vault、隔离 HOME、`.live-before-switch.token` 全部沿用原路径，无需迁移数据。

## 代码结构

| 文件 | 职责 |
|---|---|
| `main.go` | 参数分发、帮助文本、退出码 |
| `paths.go` | 所有路径与环境变量解析、strip 列表 |
| `cred.go` | token 编解码、钥匙串读取、名称校验、0600 写入 |
| `vault.go` | status/save/wipe/restore/import/aisw |
| `launch.go` | 共享切换、隔离 HOME、登录、env 构造 |
| `statusline.go` | 状态栏渲染（jq 实现的移植） |
| `usage.go` | 额度查询：凭证续期、API 调用、报告组装 |
| `usage_render.go` | 文本渲染 + 内置 YAML 编码器 |
| `exec_unix.go` / `exec_windows.go` | 进程替换与子进程启动的差异 |
