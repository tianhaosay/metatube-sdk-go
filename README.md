# metatube-plus（本仓库的定制说明）

> 本仓库是 [metatube-community/metatube-sdk-go](https://github.com/metatube-community/metatube-sdk-go) 的定制版。
> 上游原始的 README 快照保留在 [README.upstream.md](README.upstream.md)，安装方式与 API 文档见 [官方文档](https://metatube-community.github.io)。

[![Build Status][build-badge]](https://github.com/tianhaosay/metatube-sdk-go/actions)
[![Go Version][go-badge]](https://github.com/tianhaosay/metatube-sdk-go/blob/main/go.mod)
[![License][license-badge]](https://github.com/tianhaosay/metatube-sdk-go/blob/main/LICENSE)
[![GitHub Stars][stars-badge]](https://star-history.com/#tianhaosay/metatube-sdk-go&Date)
[![Releases][release-badge]](https://github.com/tianhaosay/metatube-sdk-go/releases)

[build-badge]: https://img.shields.io/github/actions/workflow/status/tianhaosay/metatube-sdk-go/docker.yml?style=flat-square&branch=main&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyBmaWxsPSJ3aGl0ZXNtb2tlIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNiIgaGVpZ2h0PSIxNiIgdmlld0JveD0iMCAwIDE2IDE2Ij48cGF0aCBkPSJNMCAxLjc1QzAgLjc4NC43ODQgMCAxLjc1IDBoMy41QzYuMjE2IDAgNyAuNzg0IDcgMS43NXYzLjVBMS43NSAxLjc1IDAgMCAxIDUuMjUgN0g0djRhMSAxIDAgMCAwIDEgMWg0di0xLjI1QzkgOS43ODQgOS43ODQgOSAxMC43NSA5aDMuNWMuOTY2IDAgMS43NS43ODQgMS43NSAxLjc1djMuNUExLjc1IDEuNzUgMCAwIDEgMTQuMjUgMTZoLTMuNUExLjc1IDEuNzUgMCAwIDEgOSAxNC4yNXYtLjc1SDVBMi41IDIuNSAwIDAgMSAyLjUgMTFWN2gtLjc1QTEuNzUgMS43NSAwIDAgMSAwIDUuMjVabTEuNzUtLjI1YS4yNS4yNSAwIDAgMC0uMjUuMjV2My41YzAgLjEzOC4xMTIuMjUuMjUuMjVoMy41YS4yNS4yNSAwIDAgMCAuMjUtLjI1di0zLjVhLjI1LjI1IDAgMCAwLS4yNS0uMjVabTkgOWEuMjUuMjUgMCAwIDAtLjI1LjI1djMuNWMwIC4xMzguMTEyLjI1LjI1LjI1aDMuNWEuMjUuMjUgMCAwIDAgLjI1LS4yNXYtMy41YS4yNS4yNSAwIDAgMC0uMjUtLjI1WiIvPjwvc3ZnPg%3D%3D
[go-badge]: https://img.shields.io/github/go-mod/go-version/tianhaosay/metatube-sdk-go?style=flat-square&color=00ADD8&logo=go&logoColor=white
[license-badge]: https://img.shields.io/github/license/tianhaosay/metatube-sdk-go?style=flat-square&color=D22128&logo=apache&logoColor=white
[stars-badge]: https://img.shields.io/github/stars/tianhaosay/metatube-sdk-go?style=flat-square&color=yellow&logo=github
[release-badge]: https://img.shields.io/github/v/release/tianhaosay/metatube-sdk-go?style=flat-square&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyBmaWxsPSJ3aGl0ZXNtb2tlIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNiIgaGVpZ2h0PSIxNiIgdmlld0JveD0iMCAwIDE2IDE2Ij48cGF0aCBkPSJNMSA3Ljc3NVYyLjc1QzEgMS43ODQgMS43ODQgMSAyLjc1IDFoNS4wMjVjLjQ2NCAwIC45MS4xODQgMS4yMzguNTEzbDYuMjUgNi4yNWExLjc1IDEuNzUgMCAwIDEgMCAyLjQ3NGwtNS4wMjYgNS4wMjZhMS43NSAxLjc1IDAgMCAxLTIuNDc0IDBsLTYuMjUtNi4yNUExLjc1MiAxLjc1MiAwIDAgMSAxIDcuNzc1Wm0xLjUgMGMwIC4wNjYuMDI2LjEzLjA3My4xNzdsNi4yNSA2LjI1YS4yNS4yNSAwIDAgMCAuMzU0IDBsNS4wMjUtNS4wMjVhLjI1LjI1IDAgMCAwIDAtLjM1NGwtNi4yNS02LjI1YS4yNS4yNSAwIDAgMC0uMTc3LS4wNzNIMi43NWEuMjUuMjUgMCAwIDAtLjI1LjI1Wk02IDVhMSAxIDAgMSAxIDAgMiAxIDEgMCAwIDEgMC0yWiIvPjwvc3ZnPg%3D%3D

在 [metatube-community/metatube-sdk-go](https://github.com/metatube-community/metatube-sdk-go) 基础上增强的元数据中文化后端，自带运维控制台；与 Emby 的 MetaTube 插件配套使用，适合个人/家庭的 Emby 媒体库（部署在 NAS、小主机或 Docker 里都可以）。

> A fork of `metatube-sdk-go` that adds metadata Sinicization (Chinese actor and genre normalization), an operator console, JavDB actor fallback and batch library repair, for personal Emby libraries.

[![Go Linter](https://img.shields.io/github/actions/workflow/status/tianhaosay/metatube-sdk-go/linter.yml?branch=main&style=flat-square&logo=githubactions&label=golangci-lint)](https://github.com/tianhaosay/metatube-sdk-go/actions/workflows/linter.yml)
[![Test](https://img.shields.io/github/actions/workflow/status/tianhaosay/metatube-sdk-go/test.yml?branch=main&style=flat-square&logo=github-actions&label=test)](https://github.com/tianhaosay/metatube-sdk-go/actions/workflows/test.yml)
[![Release](https://img.shields.io/github/v/release/tianhaosay/metatube-sdk-go?style=flat-square&label=release)](https://github.com/tianhaosay/metatube-sdk-go/releases)
[![Go Version](https://img.shields.io/badge/go-1.27-30dff3?style=flat-square&logo=go)](go.mod)
[![License](https://img.shields.io/badge/license-Apache--2.0-e4682a?style=flat-square)](LICENSE)

## 直接用现成镜像（最快上手）

已构建好的镜像公开发布在 Docker Hub，**无需登录、无需自己构建**：

```bash
docker pull tianhaosay/metatube-plus
```

或者直接在 compose 里用（把 `deploy/docker-compose.fork.yml` 的 `image` 换成下面这行即可）：

```yaml
services:
  metatube:
    image: tianhaosay/metatube-plus
    ports:
      - "8080:8080"
    restart: unless-stopped
```

不写标签时默认拉取 `latest`，也就是**当前最新版本**。当前版本为 `v1.04`；需要精确锁定时写 `tianhaosay/metatube-plus:v1.04`。

需要锁定到某个具体版本（比如排查问题）时，可以用提交号作为标签，例如 `tianhaosay/metatube-plus:dd3c04a`。

需要自己改代码、重新编译时，再走下面的[部署](#部署)章节。

## 与上游的关系

- 这是**功能增强分支**，不是替代品：刮削逻辑、数据源实现、数据库层都沿用上游，新增能力以独立包「外挂」在关键位置挂钩子。
- 规模：新增约 50 个文件（约 6000 行），对上游代码的改动只有 3 行（都是功能必需），其余上游文件保持原样。
- 上游仍是权威来源；同步方式见[升级上游](#升级上游)。

## 三个部件，别搞混

| 部件 | 在哪 | 来源 | 负责什么 |
|---|---|---|---|
| MetaTube 插件 | Emby 内（`MetaTube.dll`） | **上游原版即可** | 取数通道、标题/简介翻译、插件设置页 |
| 后端（本仓库） | 容器 `metatube`，默认 `:8080` | 本 fork | 演员/流派中文化、简介处理、运行开关、无码破解类型整理、体检、批量修复、日志 |
| 控制台（本仓库） | `http://<host>:8080/ui` | 本 fork | 库体检、运行开关、数据源与映射同步、日志 |

## 职责划分：谁写什么

两个部件各管一摊，**同一份数据只有一个写入方**，避免两边抢写：

| 数据 | 写入方 | 说明 |
|---|---|---|
| 标题 / 简介 / 演员 / 流派翻译 | **后端** | enrich 管线，刮削后入库前处理 |
| 「中文字幕」+「无码破解」类型 | **插件** | Organize Metadata 任务，一次遍历同时写两个类型 |
| 隐藏简介 / 演员兜底 / 冷却间隔 | **后端** | 存在 `manage-settings.json`，控制台可改 |

**类型整理为什么归插件**：它要读文件名（`-LTX` / `-U` / `-UC`）和同目录的外挂字幕文件，
这些在 Emby 进程里天然可得；而且「中文字幕」本来就是上游插件的能力，把「无码破解」
放在同一个 `switch`、同一次 `UpdateItem` 里写，两个类型天然一致，也不会与插件升级冲突。

后端因此**不**碰这两个类型。

## 运行开关为什么在后端

隐藏简介、演员兜底、FANZA/JavDB 冷却这些开关，本来挂在插件设置页上。
**上游原版插件不声明这些字段**，Emby 保存设置时会把它们从 `MetaTube.json` 里删掉，
所以现在由后端自己掌管，存在数据目录的 `manage-settings.json` 里：

- 在控制台 `http://<host>:8080/ui` 的「运行开关」卡片里改，保存后立即生效；
- 也可以直接编辑 `manage-settings.json`，后端 15 秒内自动跟随；
- **插件升级不会丢**，它们不在 `MetaTube.json` 里。

首次启动时如果 `MetaTube.json` 里还有这些老字段，后端会自动读一次做迁移，之后以 `manage-settings.json` 为准。

## 与上游保持一致的约定

这个 fork 的改动刻意压缩到最小，**上游文件只留钩子，功能放在 fork 独占的文件里**，
这样拉取上游更新时几乎不会冲突：

- `cmd/cmd.go` 保持上游结构，只调用三个钩子（`registerExtraFlags` / `prepareExtra` / `mountExtra`），
  全部实现放在 `cmd/extra.go`；该文件相对上游的差异约 8 行。
- 配置字段通过内嵌的 `Extra` 结构体加入，不改上游的字段列表。
- `manage/`、`common/enrich/`、`common/mapping/`、`internal/seed/` 等是 fork 独占的包，
  上游没有同名文件，天然零冲突。
- 插件侧同理：「无码破解」块与上游「中文字幕」块**写法完全同构**（同样的 `switch`、
  同样复用 `HasTag` 辅助方法），配置项放在 `PluginConfiguration.Plus.cs` 这个新文件里，
  上游的 `PluginConfiguration.cs` 只加 `partial` 关键字。

## 配套插件

插件需用定制版 [`tianhaosay/metatube-plus`](https://github.com/tianhaosay/metatube-plus)，
它在上游基础上只多了「无码破解」类型的维护（与「中文字幕」同一套逻辑同时写入）。

> 插件设置页的 **Enable auto update** 保持开启即可：它会跟随上游更新，
> 但定制内容在独立文件里，实际影响很小；若想锁定版本可关掉。

## 功能

| 能力 | 说明 |
|---|---|
| 中文化管线 | 演员名按映射表归一、流派先查词典再翻（结果写回词典）、简介折叠空行或清空；对所有刮削源生效 |
| 演员映射表 | 从 GitHub 定时同步（约 2.6 万条），文件变动后热加载，无需重启 |
| 演员兜底 | 主源没有演员时向 JavDB 查询一次；失败结果缓存 12 小时，避免全库刷新反复打空 |
| 全库体检 | 6 类问题（无标题 / 标题日文 / 演员日文 / 无演员 / 流派日文 / 无封面）+ 「演员未收录（需人工）」提示 |
| 批量修复 | 重刮、标题修正、清空元数据；分批、可暂停、进度存盘可续跑，双进度条区分「已派发」与「后台已完成」 |
| 自动类型整理 | 「中文字幕」与「无码破解」由插件的 Organize Metadata 任务（每天 03:00）自动维护，文件名变化会同步增删；无需在控制台操作 |
| 运维控制台 | `/ui` 三个页签；基础设置只读镜像，真正修改入口在插件页 |
| 日志检索 | 按番号 / 级别 / 来源（抓取、兜底、翻译、引擎、接口）过滤 |
| JavDB 数据源 | 内置但默认关闭（优先级 0），需要时显式开启 |

## 翻译与配置的分工

**只有一个配置入口：Emby → 插件 → MetaTube 设置页。** 后端通过只读挂载读取同一份 `MetaTube.json`，约 15 秒热加载，不需要重启。

| 内容 | 负责方 | 备注 |
|---|---|---|
| 标题 / 简介 | Emby 插件 | 插件的 `TranslationMode` **必须非 `Disabled`**，否则没人翻 |
| 流派 / 标签 | 后端 | 词典优先，未命中时调用插件配置的引擎，结果写回词典 |
| 演员名 | 后端 | 映射表归一 |
| 简介隐藏 | 后端 | 单纯清空字段，与翻译无关 |

引擎、密钥、翻译模式、隐藏简介、演员兜底、数据源冷却都在插件页；控制台「数据源与映射同步」只做只读展示。

## 下载

- 版本与变更记录：[Releases](https://github.com/tianhaosay/metatube-sdk-go/releases)
- 源码：`git clone` 或下载 Release 的源码包
- 镜像：已发布在 Docker Hub（`tianhaosay/metatube-plus`，**免登录直接拉取**，默认最新版）；自行构建用 `make image`（需要 Docker），或按下面的 compose 模板

## 部署

镜像用发布版 `tianhaosay/metatube-plus`（免登录，默认最新版），也可自行构建为本地 `metatube-plus:latest`。模板 [`deploy/docker-compose.fork.yml`](deploy/docker-compose.fork.yml)。
模板里的地址、密钥、库 ID 都是占位值，按自己的环境替换：

```bash
cp deploy/docker-compose.fork.yml docker-compose.yml
# 改三处：Emby 地址、Emby API Key、媒体库 ID（可留空表示全部库）
docker compose up -d
```

### 流派词典：内置，开箱即用

流派词典 `mapping_info.xml` **已内置在镜像里**：首次启动时若运行目录没有该文件，后端会自动写入一份词库（435 条），**不需要手动复制**。

- 想自定义：直接编辑运行目录里的 `mapping_info.xml`（服务按 mtime 热重载，已有文件不会被覆盖）。
- `genre_dict.json` 是「引擎翻过的词」的缓存，**不要预置**；若运行中存下低质量译名，删掉它会重新按词典映射。
- 词典格式、更新方式与缓存清理细节见 [deploy/mapping/README.md](deploy/mapping/README.md)。

**最小配置**分两部分，只跑刮削时其实不需要控制台：

```yaml
# 1) 映射表与词典（中文化管线；三者的目录必须可写）
MT_MAPPING_ACTOR_FILE=/data/mapping/mapping_actor.xml
MT_MAPPING_INFO_FILE=/data/mapping/mapping_info.xml
MT_GENRE_DICT=/data/mapping/genre_dict.json

# 2) 控制台（不装控制台可以不配这一段）
MT_MANAGE=true
MT_MANAGE_EMBY_URL=http://<emby-host>:8096   # Emby 默认端口 8096，改过端口按实际填
MT_MANAGE_EMBY_API_KEY=<emby api key>        # Emby → 设置 → 高级 → API 密钥
MT_MANAGE_EMBY_LIBRARIES=<library id>        # 逗号分隔；留空表示不限定媒体库
```

- 端口的默认值：后端 `8080`，Emby `8096`。本项目没有规定 Emby 端口，模板里写的是默认值。
- `MT_TOKEN` 留空表示不鉴权，插件 Token 也留空即可（仅限内网）。
- 映射表目录**必须可写**：流派词典、刷新进度、负缓存都写在这里。
- `MT_EMBY_PLUGIN_DIR` 指向 Emby 插件配置目录（只读挂载），后端据此读取**翻译引擎与密钥**（这部分仍以插件设置页为准）；不挂载则只是读不到插件设置，映射仍工作。
- `MT_MANAGE_SETTINGS_FILE` 是后端自己的运行开关文件，默认 `/data/manage-settings.json`，**必须放在可写卷里**，否则重启后开关会回到默认值。
- `MT_DISABLE_SUMMARY`、`MT_ACTOR_FALLBACK`、`MT_MAPPING_SYNC_INTERVAL` 是**启动默认值**；运行期以控制台「运行开关」卡片（即 `manage-settings.json`）为准，两者冲突时后者胜出。

健康检查：

```yaml
healthcheck:
  test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8080/healthz"]
  interval: 30s
  timeout: 5s
  retries: 3
```

构建镜像（需要 Docker）：`make image`。

## 控制台

`http://<host>:8080/ui`

| 页签 | 用途 |
|---|---|
| 库体检 | 全库扫描、按文件夹筛选、问题清单分页与勾选重刮、批量刷新、清空元数据 |
| 数据源与映射同步 | 基础设置只读展示、演员映射表手动同步 |
| 日志 | 按番号 / 级别 / 来源过滤处理时间线 |

## HTTP API

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/healthz` | 存活探针（无鉴权） |
| GET | `/ui`、`/ui/` | 控制台页面 |
| GET | `/ui/api/status` | Emby 连接与映射表状态 |
| GET | `/ui/api/audit` | 全库体检 |
| POST | `/ui/api/fix` | `{"action":"refresh"\|"retitle","ids":[...],"replace_all":bool}` |
| POST | `/ui/api/refresh/start` | 批量刷新或清空（`mode=wipe`） |
| POST | `/ui/api/refresh/stop` | 停止当前批次 |
| GET | `/ui/api/refresh/status` | 派发与后台完成进度 |
| POST | `/ui/api/refresh/reset` | 重置某范围的续跑进度 |
| GET | `/ui/api/paths` | 可选文件夹列表 |
| POST | `/ui/api/mapping/sync` | 立即同步在线映射表 |
| GET | `/ui/api/logs` | 处理日志 |
| GET | `/ui/api/settings` | 运行开关（可读写） |
| POST | `/ui/api/settings` | 保存运行开关 |
| GET | `/ui/api/plugin-translation` | 翻译联动状态 |

> 「中文字幕」与「无码破解」两个类型都由**插件**的 Organize Metadata 任务维护
> （一次遍历同时写入，见[职责划分](#职责划分谁写什么)），后端不提供相关接口。

刮削接口与上游一致：`/v1/movies/{provider}/{id}`、`/v1/search`、`/v1/actors/...`、`/v1/translate` 等，见上游文档。

## Emby 插件侧

1. `Server` 指向 `http://<host>:8080`。
2. `Token` 留空（后端未启用鉴权时）。
3. `TranslationMode` 必须非 `Disabled`：标题与简介由插件翻译。
4. 数据源过滤器按需要填写，常用组合是 `fanza,javbus,fc2`，与映射/翻译无关。
5. 用定制版插件时，设置页另有「隐藏作品简介 / 演员兜底 / FANZA 冷却 / JavDB 冷却」四项；用原版插件则把同名键直接写进 `MetaTube.json`。

## 数据源

- **JavDB**：默认关闭（代码里 `Priority=0`，域名被 Cloudflare 限速）。作为长尾兜底启用时，只需要给一个正数优先级：

  ```yaml
  MT_PROVIDER_JAVDB__PRIORITY=900   # 任意正数即可，数字越大越优先
  ```

  - **冷却不用跟着写**：本项目把 JavDB 的默认冷却定为 **10s**（代码内建与插件默认值都是 10s），一般情况够用。确需调整时二选一：
    `MT_PROVIDER_JAVDB__RATE_LIMIT=<间隔>`（启动值）或插件页的「JavDB 冷却间隔」（运行期生效并覆盖启动值）。
  - 也就是说冷却有三层：代码默认 10s → 环境变量启动值 → 插件页运行期值（最后生效）。只改一处就行，别两处各写一个数。
  - **禁用 ≠ 兜底失效**：即使 JavDB 处于禁用状态，`EnableActorFallback`（默认开）仍会直接调用它查演员；`Priority` 只决定它是否作为候选刮削源参与搜索。
- **FANZA**：既接受 DMM content id，也接受普通番号（含 `START-015`、`T-38027` 这类带工作室前缀的 cid，走搜索回退）。冷却默认 0（不限制），可在插件页调。
- **限速**：所有 provider 共用一张冷却表；运行期以插件页的 `FanzaRateLimit` / `JavdbRateLimit` 为准。

## 开发

```bash
make check     # gofmt + go vet + 离线单元测试
make server    # 编译二进制到 build/
make image     # 构建 metatube-plus:latest
```

- Go 1.26+；CI 会跑 `go test` 与 `golangci-lint`（配置见 `.golangci.yaml`）。
- 单元测试覆盖 `common/enrich`（映射、词典、兜底）、`common/throttle`、`common/number` 等离线逻辑。
- 新增或修改代码时保持：注释英文、`gofmt`/`gofumpt` 干净、`go vet` 通过。

## 目录结构

| 路径 | 内容 |
|---|---|
| `cmd/` | 进程入口、启动参数与装配 |
| `engine/` | 刮削编排、缓存、图片处理 |
| `provider/` | 各数据源实现（含 `javdb`、`fanza`） |
| `common/enrich/` | 中文化管线（映射、流派词典、简介处理） |
| `common/mapping/` | XML 映射表加载与在线同步 |
| `manage/` | 运维控制台后端与内嵌前端（`manage/web/index.html`） |
| `deploy/` | 部署模板与插件配置示例 |
| `translate/` | 翻译引擎与流派兜底 |

## 升级上游

```bash
git fetch upstream --tags
git merge upstream/main
# 确认 engine/register.go 保留了 provider/javdb 的 import
# 确认 cmd/extra.go 没有重复注册 /healthz（上游 route/route.go 已注册）
make check
```

`provider/javdb` 是本 fork 新增的数据源，上游从未有过（上游 PR #389 加的是 `FC2DB`）。**同步时务必保留 `engine/register.go` 中那一行 import**，否则演员兜底和 JavDB 源会消失。

本 fork 目前同步到上游 `fe67280`（2026-12-27，v1.04）。2026-12-28 这一轮同步（19 个提交）的实际冲突面：

| 文件 | 冲突类型 | 处理方式 |
|---|---|---|
| `README.md` | Git 文本冲突（ compose 示例撞上游依赖表） | 保留 fork 的 compose 示例，不引入上游依赖表 |
| `cmd/extra.go` | **隐性冲突**（Git 不报）：上游 #466 新增 `/healthz`，与 fork 的 `ginApp.GET("/healthz", manage.HealthHandler)` 重复注册，Gin 启动会 panic | 删除 fork 中的那一行，统一用上游 `route/route.go` 的 `/healthz` |

`provider/fanza/fanza.go`、`provider/factory.go` 已自动合并，fork 的 3 处 `throttle.Wait(Name)` 与 `engine/register.go` 的 `javdb` import 均保留；`Dockerfile` 本轮未与上游冲突。

> 本 fork 的发布镜像并非用仓库里的 `Dockerfile` 构建（部署脚本在构建机上用 `golang:alpine` 编译二进制再换进镜像），
> 因此 `Dockerfile` 的冲突只影响仓库整洁度，不影响线上行为；真正改变运行行为的是 `provider/` 下的代码。

## Credits 与许可

- 上游项目：[metatube-community/metatube-sdk-go](https://github.com/metatube-community/metatube-sdk-go)（Apache-2.0），本仓库基于其代码。
- 在线演员映射源：[li-peifeng/Jav-Actors-Mapping](https://github.com/li-peifeng/Jav-Actors-Mapping)。
- 依赖清单见 `go.mod`；主要框架为 colly、gin、gorm。
- 许可证：[Apache-2.0](LICENSE)。
