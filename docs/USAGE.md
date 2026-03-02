# Container Image MCP — 使用文档手册

**版本**：1.0  
**最后更新**：2025-03  
**适用对象**：开发者、SRE、DevOps、平台工程师

---

## 1. 概述

### 1.1 什么是 Container Image MCP

**Container Image MCP** 是基于 [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) 的容器镜像管理服务端，为 Cursor、Claude Desktop 等 AI 助手提供标准化工具接口，使其能够执行镜像拉取、推送、提取、查询及工作流自动化等操作。

通过 MCP，AI 助手在对话中可直接调用底层容器 CLI（Harpoon、Skopeo、Docker、Podman 等），无需用户逐条输入命令，实现自然语言驱动的容器镜像运维。

### 1.2 核心价值

| 维度 | 说明 |
|------|------|
| **多后端抽象** | 统一接口，支持 Harpoon、Skopeo、Docker、Podman，自动检测并路由 |
| **镜像引用提取** | 从 Dockerfile、K8s、Compose、Helm 等文件中自动提取镜像列表 |
| **Registry 查询** | 支持列出标签、获取 manifest、检查存在性、本地与远程 digest 对比 |
| **工作流自动化** | 离线打包、镜像迁移、可访问性校验等端到端流程 |
| **AI 原生** | 面向 AI 助手设计，支持自然语言驱动与工具编排 |

### 1.3 技术架构概览

```
┌─────────────────────────────────────────────────────────────────┐
│  AI 客户端 (Cursor / Claude Desktop / 其他 MCP Client)           │
└─────────────────────────────┬───────────────────────────────────┘
                              │ MCP Protocol (stdio / SSE)
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│  Container Image MCP Server                                      │
│  ├── Tools (pull, push, extract, list, inspect, workflow...)     │
│  ├── Resources (container-image://local, registry://...)         │
│  └── Backend Router (自动选择可用 CLI)                            │
└─────────────────────────────┬───────────────────────────────────┘
                              │ 子进程调用
         ┌────────────────────┼────────────────────┐
         ▼                    ▼                    ▼
   ┌──────────┐        ┌──────────┐        ┌──────────┐
   │ Harpoon  │        │ Skopeo   │        │ Docker   │
   │ (hpn)    │        │          │        │ Podman   │
   └──────────┘        └──────────┘        └──────────┘
```

---

## 2. 适用人群与角色

### 2.1 目标用户画像

| 角色 | 典型职责 | 使用该 MCP 的主要诉求 |
|------|----------|------------------------|
| **应用开发者 (Application Developer)** | 开发微服务、编写 Dockerfile、本地调试 | 快速拉取/加载基础镜像、从 Dockerfile/Compose 提取依赖、本地镜像管理 |
| **后端 / 全栈工程师** | 维护服务端应用、多仓库镜像构建 | 批量镜像操作、CI 中集成、与 AI 协作编写部署脚本 |
| **SRE / 运维工程师 (Site Reliability Engineer)** | 生产环境部署、镜像审计、离线环境准备 | 离线打包、镜像迁移、Registry 查询、可访问性校验 |
| **DevOps 工程师** | CI/CD 流水线、多环境发布、镜像治理 | 提取项目镜像清单、镜像同步、策略检查（如禁止 latest） |
| **平台工程师 (Platform Engineer)** | 内部平台、开发者工具链、私有 Registry 运营 | 端到端工作流、批量迁移、安全与合规集成 |
| **安全工程师** | 镜像安全审计、漏洞扫描、供应链安全 | 提取镜像清单、与 Trivy/Grype 等工具配合、签名验证 |

### 2.2 技能与背景要求

- **必需**：具备 Docker 或 OCI 镜像基本概念，了解 `docker pull`、`docker push`、registry 等操作  
- **推荐**：熟悉 Kubernetes、Helm、Docker Compose 中的至少一种  
- **可选**：了解 MCP 协议及 Cursor/Claude 中 MCP 的配置方式  

---

## 3. 适用项目与场景

### 3.1 按项目类型

| 项目类型 | 典型场景 | 常用 MCP 工具 |
|----------|----------|---------------|
| **微服务应用** | 多服务镜像管理、本地/测试环境部署 | `pull_images`、`extract_from_compose`、`list_images` |
| **Kubernetes 应用** | 从 manifest 提取镜像、离线部署、版本审计 | `extract_from_manifests`、`prepare_offline_bundle`、`list_registry_tags` |
| **Helm Chart 项目** | 提取 Chart 依赖镜像、打包离线部署 | `extract_from_helm`、`extract_from_directory`、`prepare_offline_bundle` |
| **多仓库 Monorepo** | 统一镜像清单、批量拉取/推送 | `extract_from_directory`、`pull_images`、`push_images` |
| **CI/CD 流水线** | 构建后推送、镜像同步、前置校验 | `push_images`、`check_image_exists`、`mirror_images` |
| **离线/边缘部署** | 内网环境、无外网环境部署 | `prepare_offline_bundle`、`save_images`、`load_images` |
| **多集群/多 Region** | 镜像跨 Region 迁移、镜像预热 | `mirror_images`、`compare_local_remote` |
| **安全与合规** | 镜像审计、漏洞扫描前置、策略检查 | `extract_from_*`、`inspect_image`、后续安全工具集成 |

### 3.2 按工作流阶段

| 阶段 | 场景描述 | 典型工具组合 |
|------|----------|--------------|
| **开发** | 本地拉取基础镜像、构建调试 | `pull_images`、`list_images`、`inspect_image` |
| **构建** | 构建完成后推送、打 tag | `push_images`、`inspect_image` |
| **测试** | 测试环境加载离线包、预拉镜像 | `load_images`、`pull_images`、`validate_images_accessible` |
| **发布** | 发布到生产 Registry、跨环境同步 | `push_images`、`mirror_images`、`check_image_exists` |
| **部署** | 离线/内网部署、Helm/K8s 安装 | `prepare_offline_bundle`、`load_images` |
| **运维/审计** | 镜像清单核对、版本追溯、安全扫描 | `extract_from_*`、`list_registry_tags`、`diff_image_lists` |

---

## 4. 典型使用场景详解

### 4.1 场景一：从项目提取镜像清单并离线打包

**角色**：SRE / DevOps  
**背景**：客户环境无外网，需要提前准备所有依赖镜像的 tar 包。

**流程**：
1. 使用 `extract_from_directory` 从 Helm Chart 或 K8s 目录递归提取所有镜像引用  
2. 使用 `prepare_offline_bundle` 拉取镜像并保存为 tar（或分步：`pull_images` → `save_images`）

**AI 对话示例**：
> 用户：「帮我把 `./charts/my-app` 下 Helm Chart 用到的所有镜像打成离线包，输出到 `./offline-images.tar`」  
> AI 调用：`extract_from_directory` → `prepare_offline_bundle`（或 `pull_images` + `save_images`）

---

### 4.2 场景二：多环境镜像同步

**角色**：平台工程师 / DevOps  
**背景**：镜像在开发 Registry，需同步到测试/生产 Registry。

**流程**：
1. 用 `extract_from_manifests` 或 `extract_from_helm` 得到目标镜像列表  
2. 调用 `mirror_images` 从源 Registry 拉取并推送到目标 Registry

**AI 对话示例**：
> 用户：「把 `docker.io/myorg/*` 的镜像同步到 `registry.internal:5000/myorg/`」  
> AI 调用：`mirror_images`（source_registry, target_registry, image_list）

---

### 4.3 场景三：部署前镜像可访问性校验

**角色**：SRE / DevOps  
**背景**：发布前确认所有镜像在目标 Registry 存在且可拉取。

**流程**：
1. `extract_from_manifests` 或 `extract_from_compose` 提取镜像列表  
2. `validate_images_accessible` 检查是否可访问，返回失败项

**AI 对话示例**：
> 用户：「检查 `deploy/k8s/` 下所有 manifest 里的镜像在 `registry.prod.internal` 是否都可访问」  
> AI 调用：`extract_from_manifests` → `validate_images_accessible`

---

### 4.4 场景四：本地开发环境快速恢复

**角色**：应用开发者  
**背景**：新同事入职或换机器，需快速拉取项目所需镜像。

**流程**：
1. `extract_from_dockerfile` 或 `extract_from_compose` 提取镜像  
2. `pull_images` 批量拉取

**AI 对话示例**：
> 用户：「根据 `docker-compose.yml` 拉取所有需要的镜像」  
> AI 调用：`extract_from_compose` → `pull_images`

---

### 4.5 场景五：镜像版本审计与差异对比

**角色**：安全工程师 / SRE  
**背景**：对比两套环境（如测试 vs 生产）的镜像版本差异。

**流程**：
1. 分别从两套 manifest 提取镜像列表  
2. `diff_image_lists` 对比两个清单  
3. 可选：`compare_local_remote` 对比本地与远程 digest

**AI 对话示例**：
> 用户：「对比 `staging/` 和 `production/` 的 K8s manifest，看镜像版本有哪些不同」  
> AI 调用：`extract_from_manifests` × 2 → `diff_image_lists`

---

### 4.6 场景六：CI 中无 Daemon 的 Registry 操作

**角色**：DevOps / 平台工程师  
**背景**：CI 环境无 Docker daemon，需要直接操作 Registry（如检查镜像是否存在、获取 manifest）。

**流程**：
1. 使用 Skopeo 作为后端（无需 daemon）  
2. 调用 `check_image_exists`、`get_image_manifest`、`list_registry_tags`

**AI 对话示例**：
> 用户：「在 CI 里检查 `myapp:v1.2.3` 是否已推送到 registry」  
> AI 调用：`check_image_exists`

---

## 5. 工具能力速查

### 5.1 基础镜像操作 (Phase 1)

| 工具 | 输入 | 输出 | 典型用途 |
|------|------|------|----------|
| `pull_images` | image list, path | stdout/stderr | 批量拉取镜像 |
| `push_images` | image list, registry, opts | stdout/stderr | 批量推送到 Registry |
| `save_images` | image list, output path | stdout/stderr | 保存为 tar |
| `load_images` | path | stdout/stderr | 从 tar 加载 |
| `list_images` | source (runtime/path/file) | JSON | 列出本地/路径下镜像 |
| `inspect_image` | image ref | JSON | manifest、元数据、layers |

### 5.2 镜像引用提取 (Phase 2)

| 工具 | 输入 | 输出 | 典型用途 |
|------|------|------|----------|
| `extract_from_dockerfile` | Dockerfile path | image refs | 提取 FROM、COPY --from= |
| `extract_from_manifests` | K8s YAML path(s) | image refs | 提取 image: 字段 |
| `extract_from_compose` | docker-compose path | image refs | 提取 services.*.image |
| `extract_from_helm` | Helm chart path | image refs | 模板渲染后提取 |
| `extract_from_directory` | directory path | image refs | 递归扫描上述格式 |

### 5.3 Registry 查询与工作流 (Phase 3)

| 工具 | 输入 | 输出 | 典型用途 |
|------|------|------|----------|
| `list_registry_tags` | registry, repo | tag list | 列出镜像 tag |
| `get_image_manifest` | image ref | manifest JSON | digest、架构、layers |
| `check_image_exists` | image ref, registry | bool + digest | 存在性检查 |
| `compare_local_remote` | local ref, remote ref | diff | digest 对比 |
| `prepare_offline_bundle` | source, output path | - | 提取→拉取→保存，离线部署 |
| `mirror_images` | source/target registry, image list | - | 镜像迁移 |
| `validate_images_accessible` | image list, registry | 失败项 | 可访问性校验 |
| `diff_image_lists` | list A path, list B path | diff | 镜像清单对比 |

### 5.4 Resources (Phase 4)

| Resource URI | 说明 |
|--------------|------|
| `container-image://local` | 本地 runtime 镜像列表 |
| `container-image://tar-files?path=./images` | 指定目录下 tar 文件列表 |
| `registry://{registry}/{repo}/tags` | 某镜像的 tag 列表 |

---

## 6. 后端 CLI 说明

### 6.1 支持的后端

| 后端 | 优先级 | 特点 | 适用场景 |
|------|--------|------|----------|
| **Harpoon (hpn)** | P0 | 批量操作、多运行时、CI 友好 | 大批量镜像、CI/CD |
| **Skopeo** | P0 | 无 daemon、直接 Registry 操作 | CI、无 Docker 环境 |
| **Docker CLI** | P1 | 最常见 | 本地开发、通用 |
| **Podman CLI** | P1 | 无 root、兼容 Docker | 无 root 环境 |
| **nerdctl** | P1 | containerd 兼容 CLI、无 Docker daemon | K3s、边缘、containerd 环境 |

### 6.2 后端选择逻辑

- 按配置或 `--backend` 指定优先后端  
- 若未指定，自动检测已安装 CLI，按优先级选用  
- 部分能力可能依赖特定后端（如无 daemon 场景需 Skopeo）

### 6.3 依赖与认证

- 各 CLI 需在本地安装，MCP Server 不打包运行时  
- Registry 认证：复用 `~/.docker/config.json` 或各工具自有配置  
- 网络：需能访问目标 Registry，代理沿用系统/工具配置  

---

## 7. 配置与集成

### 7.1 Cursor 配置示例

在 `.cursor/mcp.json` 或 `~/.cursor/mcp.json` 中添加：

```json
{
  "mcpServers": {
    "container-image": {
      "command": "path/to/container-image-mcp",
      "args": ["serve", "--backend", "skopeo"],
      "env": {
        "DOCKER_CONFIG": "${env:HOME}/.docker"
      }
    }
  }
}
```

### 7.2 环境变量

| 变量 | 说明 | 示例 |
|------|------|------|
| `DOCKER_CONFIG` | Docker 配置目录（认证） | `~/.docker` |
| `BACKEND` | 优先后端 | `skopeo`, `hpn`, `docker`, `podman`, `nerdctl` |

---

## 8. 最佳实践与安全建议

### 8.1 使用建议

1. **明确指定 backend**：在 CI 等无 daemon 环境优先使用 Skopeo  
2. **镜像引用规范化**：尽量使用 digest（`@sha256:...`）而非 tag，避免漂移  
3. **大规模操作**：优先用 Harpoon 等支持批量的后端  
4. **离线包命名**：为 `prepare_offline_bundle` 输出添加版本/日期便于管理  

### 8.2 安全注意事项

- 不在配置中硬编码 Registry 凭据，使用环境变量或已有认证配置  
- 生产环境推送/迁移前，建议先 `check_image_exists` 或 `validate_images_accessible`  
- 配合 Trivy/Grype、cosign 等做漏洞扫描与签名验证（Phase 4 能力）  

---

## 9. 参考资源

- [Model Context Protocol](https://modelcontextprotocol.io/)
- [Cursor MCP 文档](https://cursor.com/docs/context/mcp)
- [Harpoon (hpn)](https://github.com/Ghostwritten/harpoon) — 容器镜像管理 CLI
- [Skopeo](https://github.com/containers/skopeo) — 容器镜像工具
- [nerdctl](https://github.com/containerd/nerdctl) — containerd 的 Docker 兼容 CLI
- [项目路线图](./roadmap.md)

---

*本手册基于项目路线图编写，部分 Phase 3/4 能力可能处于规划或实现中状态，具体以实际发布为准。*
