# Container Image MCP — 项目设计文档

**版本**：1.0  
**最后更新**：2025-03  
**状态**：设计阶段

---

## 1. 设计目标与原则

### 1.1 设计目标

| 目标 | 说明 |
|------|------|
| **可扩展** | 新增后端 CLI 或工具时改动最小，通过接口与实现解耦 |
| **可测试** | 后端调用可 mock，单元测试覆盖核心逻辑 |
| **可观测** | 日志、错误信息清晰，便于 AI 与用户理解 |
| **可维护** | 目录结构清晰，职责单一，符合 Go 社区惯例 |

### 1.2 设计原则

- **依赖倒置**：工具层依赖抽象接口（Backend），不直接依赖具体 CLI
- **单一职责**：后端执行、提取解析、MCP 工具注册分属不同包
- **最少知识**：各模块仅暴露必要接口，内部实现可独立演进
- **失败快速**：启动时检测后端可用性，工具调用失败时返回可读错误

---

## 2. 技术选型

### 2.1 语言与运行时

| 维度 | 选型 | 理由 |
|------|------|------|
| **语言** | Go | 与 Harpoon 一致；静态编译、单二进制；易调用 CLI；MCP 官方 Go SDK 成熟 |
| **最低版本** | Go 1.21+ | 支持泛型、`slices` 等，与 go-sdk 兼容 |

### 2.2 核心依赖

| 依赖 | 用途 |
|------|------|
| `github.com/modelcontextprotocol/go-sdk` | MCP Server、Tool 注册、Stdio/SSE 传输 |
| 标准库 `os/exec` | 子进程调用 CLI |
| 标准库 `encoding/json` | JSON 序列化 |
| `gopkg.in/yaml.v3`（可选） | YAML 解析（K8s、Compose、Helm） |

### 2.3 调用方式

- **CLI 调用**：通过 `exec.Command` 调用各 CLI，不引入 Docker/containerd 等 SDK
- **原因**：保持无 daemon 兼容性；用户自行安装 CLI，MCP Server 不打包运行时

---

## 3. 架构设计

### 3.1 分层架构

```
┌─────────────────────────────────────────────────────────────────────────┐
│  MCP Layer (cmd/ + mcp/)                                                 │
│  - Server 启动、Tool 注册、Transport 配置                                  │
└─────────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Tool Handlers (tools/)                                                  │
│  - pull_images, push_images, extract_from_dockerfile, ...                │
│  - 参数校验、调用 Backend / Extractor、格式化输出                          │
└─────────────────────────────────────────────────────────────────────────┘
                    │                               │
                    ▼                               ▼
┌─────────────────────────────┐     ┌─────────────────────────────────────┐
│  Backend Interface (backend/)│     │  Extractor (extract/)               │
│  - Backend 接口定义           │     │  - Dockerfile、K8s、Compose、Helm   │
│  - HarpoonBackend            │     │  - 统一输出 ImageRefList            │
│  - SkopeoBackend             │     │  - 去重、标准化                      │
│  - DockerBackend             │     └─────────────────────────────────────┘
│  - PodmanBackend             │
│  - NerdctlBackend            │
│  - Router（自动选择可用后端）  │
└─────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  CLI Executor (executor/)                                                │
│  - 封装 exec.Command、超时、stdout/stderr 捕获、错误解析                   │
└─────────────────────────────────────────────────────────────────────────┘
```

### 3.2 模块职责

| 模块 | 职责 | 对外暴露 |
|------|------|----------|
| **cmd/** | 入口、CLI 参数、Server 启动 | `main` |
| **mcp/** | MCP Server 组装、Tool/Resource 注册 | Server 实例 |
| **tools/** | 各 Tool 的 handler 实现 | 无（内部注册） |
| **backend/** | Backend 接口、各 CLI 实现、Router | `Backend` 接口 |
| **executor/** | 子进程执行、超时、输出捕获 | `Executor` 接口 |
| **extract/** | 从各类文件提取镜像引用 | `ExtractFromDockerfile` 等函数 |
| **models/** | 统一数据结构（ImageRef、ImageRefList 等） | 类型定义 |

---

## 4. 目录结构

```
container-image-mcp/
├── cmd/
│   └── container-image-mcp/
│       └── main.go              # 入口，解析 flag，启动 Server
├── internal/
│   ├── mcp/
│   │   └── server.go            # MCP Server 初始化，注册 Tools/Resources
│   ├── tools/
│   │   ├── pull.go              # pull_images handler
│   │   ├── push.go
│   │   ├── save.go
│   │   ├── load.go
│   │   ├── list.go
│   │   ├── inspect.go
│   │   ├── extract_dockerfile.go
│   │   ├── extract_manifests.go
│   │   ├── extract_compose.go
│   │   ├── extract_helm.go
│   │   ├── extract_directory.go
│   │   └── workflow.go          # prepare_offline_bundle, mirror, validate, diff
│   ├── backend/
│   │   ├── backend.go           # Backend 接口定义
│   │   ├── harpoon.go
│   │   ├── skopeo.go
│   │   ├── docker.go
│   │   ├── podman.go
│   │   ├── nerdctl.go
│   │   └── router.go            # 检测可用 CLI，按优先级选择
│   ├── executor/
│   │   └── executor.go          # Run(cmd, args, opts) -> stdout, stderr, error
│   └── extract/
│       ├── dockerfile.go
│       ├── manifests.go
│       ├── compose.go
│       ├── helm.go
│       └── directory.go
├── pkg/
│   └── models/
│       ├── image_ref.go         # ImageRef 结构
│       └── extract_result.go    # ImageRefList 统一输出格式
├── docs/
│   ├── roadmap.md
│   ├── USAGE.md
│   └── DESIGN.md
├── examples/                    # 可选：示例配置、脚本
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

**说明**：
- `internal/` 表示仅本模块使用，不对外暴露
- `pkg/models` 若需被外部引用可放在 `pkg`，否则可移至 `internal/models`
- 按 Phase 分步实现，先完成 `backend`、`executor`、`tools` 中的 Phase 1 工具

---

## 5. 核心接口设计

### 5.1 Backend 接口

```go
// backend/backend.go
package backend

type Backend interface {
    Name() string
    Pull(ctx context.Context, images []string, opts PullOpts) (stdout, stderr string, err error)
    Push(ctx context.Context, images []string, registry string, opts PushOpts) (stdout, stderr string, err error)
    Save(ctx context.Context, images []string, path string) (stdout, stderr string, err error)
    Load(ctx context.Context, path string) (stdout, stderr string, err error)
    List(ctx context.Context, source ListSource) ([]ImageInfo, error)
    Inspect(ctx context.Context, ref string) (*ManifestInfo, error)
}

type PullOpts struct {
    AllPlatforms bool
}

type ListSource struct {
    Type  string // "runtime" | "path" | "file"
    Value string
}
```

**设计要点**：
- 各后端实现该接口，未支持的能力返回 `ErrNotSupported`
- `Router` 在多个后端间按能力路由（如 save/load 可能仅 Docker/Podman 支持，Skopeo 支持 copy/inspect）

### 5.2 能力矩阵与回退

| 能力 | Harpoon | Skopeo | Docker | Podman | nerdctl |
|------|---------|--------|--------|--------|---------|
| Pull | ✓ | ✓ (copy) | ✓ | ✓ | ✓ |
| Push | ✓ | ✓ (copy) | ✓ | ✓ | ✓ |
| Save | ✓ | ✓ (docker-archive) | ✓ | ✓ | ✓ |
| Load | ✓ | ✗ | ✓ | ✓ | ✓ |
| List | ✓ | ✗ | ✓ | ✓ | ✓ |
| Inspect | ✓ | ✓ | ✓ | ✓ | ✓ |

- Router 根据操作类型选择支持该操作的后端
- 用户指定 `--backend` 时优先使用指定后端，若该后端不支持则报错

### 5.3 提取结果统一格式

```go
// pkg/models/extract_result.go
type ImageRefList struct {
    Images  []string       `json:"images"`
    Sources []SourceInfo   `json:"sources,omitempty"`
}

type SourceInfo struct {
    File   string `json:"file"`
    Refs   []string `json:"refs"`
}
```

- 所有 `extract_from_*` 工具返回此结构
- `extract_from_directory` 聚合各文件的 `Sources`

---

## 6. 工具参数与 Schema

### 6.1 参数设计原则

- 使用 JSON Schema 描述参数，便于 AI 生成正确调用
- 必填参数明确标注，可选参数有合理默认值
- 路径类参数支持相对路径，基于工作目录解析

### 6.2 示例：pull_images

```go
type PullImagesInput struct {
    Images []string `json:"images" jsonschema:"required,description=镜像引用列表"`
    Path   string   `json:"path,omitempty" jsonschema:"description=保存路径，空则拉取到默认存储"`
}
```

### 6.3 示例：extract_from_directory

```go
type ExtractFromDirectoryInput struct {
    Path    string   `json:"path" jsonschema:"required,description=目录路径"`
    Ignore  []string `json:"ignore,omitempty" jsonschema:"description=忽略模式，如 .git, node_modules"`
}
```

---

## 7. 错误处理

### 7.1 错误类型

| 类型 | 场景 | 返回给 AI/用户 |
|------|------|----------------|
| `ErrBackendNotFound` | 无可用后端 | 明确提示安装 hpn/skopeo/docker 之一 |
| `ErrNotSupported` | 当前后端不支持该操作 | 建议切换后端或使用其他工具 |
| `ErrCLIExecution` | CLI 执行失败 | 转发 CLI 的 stderr，附带退出码 |
| `ErrInvalidInput` | 参数校验失败 | 指出缺失或非法参数 |
| `ErrFileNotFound` | 文件/目录不存在 | 文件路径 |

### 7.2 MCP Tool 返回格式

- 成功：`TextContent` 中包含 JSON 或可读文本
- 失败：`IsError: true`，`Content` 中为错误描述，便于 AI 理解并重试或提示用户

---

## 8. 配置与启动

### 8.1 配置源优先级

1. 命令行 `--backend`、`--config`
2. 环境变量 `BACKEND`、`CONTAINER_IMAGE_MCP_CONFIG`
3. 默认：自动检测后端

### 8.2 配置结构（可选 config 文件）

```yaml
backend: skopeo
timeout: 300
docker_config: ~/.docker
```

### 8.3 启动流程

1. 解析 flag/env
2. 加载可选 config
3. 初始化 Backend Router（检测 CLI 可用性）
4. 创建 MCP Server，注册 Tools（传入 Backend、Extractor）
5. 选择 Transport（stdio / SSE），启动 Server

---

## 9. 测试策略

### 9.1 分层测试

| 层级 | 范围 | 手段 |
|------|------|------|
| **单元测试** | extract 解析逻辑、Router 选择逻辑 | 使用 mock Backend，无真实 CLI |
| **集成测试** | 真实 CLI 调用 | 需本地安装 skopeo/docker，CI 可选执行 |
| **E2E 测试** | MCP 协议往返 | 使用 MCP Client 调用 Server，验证 Tool 输出 |

### 9.2 Mock Backend

```go
type MockBackend struct {
    PullFunc  func(...) (string, string, error)
    PushFunc  func(...) (string, string, error)
    // ...
}
```

- 各 Tool handler 接收 `Backend` 接口，测试时注入 MockBackend
- 验证参数传递、错误处理、输出格式

### 9.3 测试数据

- `testdata/` 下放置示例 Dockerfile、compose.yml、K8s YAML
- 提取类测试不依赖网络，可稳定运行

---

## 10. CI/CD 与发布

### 10.1 CI 流水线建议

| 步骤 | 命令 | 说明 |
|------|------|------|
| Lint | `golangci-lint run` | 代码规范 |
| Unit Test | `go test ./...` | 不含需真实 CLI 的测试 |
| Build | `go build -o bin/container-image-mcp ./cmd/container-image-mcp` | 多平台构建 |
| Integration Test | `go test -tags=integration ./...` | 可选，需 CI 安装 skopeo |

### 10.2 多平台构建

```makefile
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64
build:
	for p in $(PLATFORMS); do \
		GOOS=$${p%/*} GOARCH=$${p#*/} go build -o bin/container-image-mcp-$${p%/*}-$${p#*/} ./cmd/...; \
	done
```

### 10.3 发布物

- GitHub Release：二进制 + 校验和
- 可选：Docker 镜像（用于 SSE 部署场景）

---

## 11. 安全考虑

### 11.1 输入校验

- 路径参数：禁止 `../` 逃逸，限定在工作目录或白名单内
- 镜像引用：校验格式，避免注入命令
- 列表长度：对 `images` 等列表设置合理上限，防止 DoS

### 11.2 凭据

- 不读取、不记录 Registry 密码
- 复用 `~/.docker/config.json` 或 `--authfile`，由 CLI 自行处理

### 11.3 子进程

- 使用 `exec.CommandContext` 设置超时
- 不将用户输入直接拼接到 shell，使用 `exec.Command(cmd, args...)` 传递参数

---

## 12. 开发最佳实践

### 12.1 代码规范

- 遵循 [Effective Go](https://go.dev/doc/effective_go)
- 使用 `golangci-lint` 默认配置 + 项目自定义规则
- 导出函数必须有注释，符合 `go doc` 规范

### 12.2 提交规范

- Conventional Commits：`feat:`, `fix:`, `docs:`, `refactor:`
- 每个 PR 聚焦单一改动，便于 review

### 12.3 分支策略

- `main`：稳定可发布
- `develop`：集成开发（可选）
- 功能分支：`feat/xxx`, `fix/xxx`

### 12.4 增量开发顺序建议

1. **Phase 1a**：`executor` + `SkopeoBackend` + `pull`/`push`/`inspect`（Skopeo 无 daemon）
2. **Phase 1b**：`DockerBackend` 或 `PodmanBackend` + `save`/`load`/`list`
3. **Phase 1c**：`Router`、`HarpoonBackend`（若有需求）
4. **Phase 2**：`extract` 各实现，统一 `ImageRefList`
5. **Phase 3**：Registry 查询、工作流工具
6. **Phase 4**：Resources、安全扩展

---

## 13. 参考

- [MCP 官方 Go SDK](https://github.com/modelcontextprotocol/go-sdk)
- [MCP 协议规范](https://modelcontextprotocol.io/)
- [Skopeo 文档](https://github.com/containers/skopeo)
- [Harpoon](https://github.com/Ghostwritten/harpoon)
- [nerdctl](https://github.com/containerd/nerdctl)
- [项目路线图](./roadmap.md)
