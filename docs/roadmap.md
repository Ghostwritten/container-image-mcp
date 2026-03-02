# Container Image MCP — 项目开发路线

通用容器镜像管理 MCP Server，支持多工具（Harpoon、Skopeo、Docker、Podman、nerdctl 等），为 AI 助手提供镜像拉取、推送、提取、查询和工作流能力。

## 项目定位

| 维度 | 说明 |
|------|------|
| **名称** | container-image-mcp |
| **类型** | MCP Server（Model Context Protocol） |
| **受众** | 使用 Cursor、Claude 等 AI 助手的开发者、SRE、DevOps |
| **差异化** | 多工具抽象、镜像引用提取、Registry 查询、工作流自动化 |

---

## Phase 1：核心能力（MVP）

**目标**：实现基础 MCP 工具，支持至少一种容器 CLI 作为后端。

### 1.1 多 CLI 后端支持

| 后端 | 优先级 | 说明 |
|------|--------|------|
| Harpoon (hpn) | P0 | 批量操作、多运行时、CI 友好 |
| Skopeo | P0 | 无 daemon、直接 registry 操作 |
| Docker CLI | P1 | 最常见运行时 |
| Podman CLI | P1 | 无 root、兼容 Docker |
| nerdctl | P1 | containerd 兼容 CLI、无 Docker daemon、K3s/边缘常用 |

**实现要点**：
- 自动检测已安装的 CLI
- 统一工具接口，内部按优先级路由到可用后端
- 支持 `--backend` 或配置指定优先后端

### 1.2 基础 MCP 工具

| 工具 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `pull_images` | image list, path | stdout/stderr | 拉取镜像 |
| `push_images` | image list, registry, opts | stdout/stderr | 推送到 registry |
| `save_images` | image list, output path | stdout/stderr | 保存为 tar |
| `load_images` | path | stdout/stderr | 从 tar 加载 |
| `list_images` | source (runtime / path / file) | JSON | 列出镜像 |
| `inspect_image` | image ref | JSON | 查看 manifest / 元数据 |

### 1.3 交付物

- [ ] MCP Server 可运行（stdio 或 SSE）
- [ ] 至少支持 hpn 或 skopeo 作为后端
- [ ] 6 个基础工具可被 Cursor 调用
- [ ] README、安装说明、Cursor 配置示例

---

## Phase 2：镜像引用提取

**目标**：从各类文件中提取镜像引用，支持安全审计、离线打包、迁移等场景。

### 2.1 提取工具

| 工具 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `extract_from_dockerfile` | Dockerfile path | image refs | FROM、COPY --from= |
| `extract_from_manifests` | K8s YAML path(s) | image refs | image: 字段 |
| `extract_from_compose` | docker-compose path | image refs | services.*.image |
| `extract_from_helm` | Helm chart path | image refs | 模板渲染后提取 |
| `extract_from_directory` | directory path | image refs | 递归扫描上述格式 |

### 2.2 实现要点

- 统一输出格式：`{"images": ["nginx:1.21", "alpine:3.18"], "sources": [...]}`
- 去重、标准化引用（如 `latest` 保留、tag 规范）
- 可选：支持 `.dockerignore` / `.gitignore` 排除

### 2.3 交付物

- [ ] 5 个提取工具实现
- [ ] 支持多种输入格式
- [ ] 文档与示例

---

## Phase 3：Registry 查询与工作流

**目标**：扩展 Registry 查询能力，提供端到端工作流工具。

### 3.1 Registry 查询工具

| 工具 | 输入 | 输出 | 说明 |
|------|------|------|------|
| `list_registry_tags` | registry, repo | tag list | 列出镜像 tag |
| `get_image_manifest` | image ref | manifest JSON | digest、架构、layers |
| `check_image_exists` | image ref, registry | bool + digest | 存在性检查 |
| `compare_local_remote` | local ref, remote ref | diff | digest 对比 |

### 3.2 工作流工具

| 工具 | 输入 | 说明 |
|------|------|------|
| `prepare_offline_bundle` | source (helm/k8s/dir), output path | 提取 → 拉取 → 保存，用于离线部署 |
| `mirror_images` | source registry, target registry, image list | 镜像迁移 |
| `validate_images_accessible` | image list, registry | 验证可访问性，返回失败项 |
| `diff_image_lists` | list A path, list B path | 对比两个镜像清单 |

### 3.3 交付物

- [ ] Registry 查询工具（依赖 skopeo/crane 或 registry API）
- [ ] 4 个工作流工具
- [ ] 端到端示例（如离线部署、迁移）

---

## Phase 4：Resources 与安全扩展

**目标**：增加 MCP Resources、安全扫描与策略检查。

### 4.1 MCP Resources

| Resource URI | 说明 |
|--------------|------|
| `container-image://local` | 本地 runtime 镜像列表 |
| `container-image://tar-files?path=./images` | 指定目录下 tar 文件列表 |
| `registry://{registry}/{repo}/tags` | 某镜像的 tag 列表 |

### 4.2 安全与合规（可选）

| 能力 | 依赖 | 说明 |
|------|------|------|
| 漏洞扫描 | Trivy / Grype | 扫描镜像 CVE，返回摘要 |
| 签名验证 | cosign / notary | 验证镜像签名 |
| 策略检查 | 内置规则 | 如禁止 `latest`、必须带 digest |

### 4.3 交付物

- [ ] 3 个 Resources 实现
- [ ] 安全能力（至少 1 项）或明确标注为可选
- [ ] 配置示例与最佳实践

---

## Phase 5：差异化能力

**目标**：提供「难以用原始 CLI 轻松实现」的能力，使工程师有非用不可的理由。

### 5.1 能力概览

| 能力 | 工具 | 用 CLI 难以实现的原因 |
|------|------|------------------------|
| 项目级漏洞汇总 | `scan_project_vulnerabilities` | 需批量 Trivy + 跨文件聚合 + 按严重性统计 |
| 策略合规检查 | `check_project_policies` | 需手写规则引擎 + 多策略组合 |
| 镜像漂移报告与建议 | `image_drift_report` | 需版本解析 + CVE 关联 + 推荐逻辑 |
| 项目 SBOM 聚合 | `aggregate_project_sbom` | 需多镜像 SBOM 合并 + 依赖去重 |
| 基础镜像 Freshness 推荐 | `recommend_base_image_updates` | 需 Registry tag 列表 + 语义版本比较 + CVE 关联 |

### 5.2 实现优先级

- **Phase 5a**：`check_project_policies`、`scan_project_vulnerabilities`（安全与合规刚需）
- **Phase 5b**：`image_drift_report`、`recommend_base_image_updates`（运维与升级决策）
- **Phase 5c**：`aggregate_project_sbom`（供应链与 SBOM 需求）

### 5.3 依赖

- `check_project_policies`：extract，内置规则引擎
- `scan_project_vulnerabilities`：extract，Trivy CLI
- `image_drift_report`：diff_image_lists，版本解析
- `recommend_base_image_updates`：extract，list_registry_tags，版本解析
- `aggregate_project_sbom`：extract，Trivy/syft

---

## 技术选型建议

| 维度 | 建议 | 备选 |
|------|------|------|
| **语言** | Go | 与 hpn 一致，易调用 CLI；Node.js 生态 MCP 示例多 |
| **MCP SDK** | 官方 Go SDK | modelcontextprotocol/go-sdk |
| **调用方式** | 子进程调用各 CLI | 保持简单，无 daemon 依赖 |
| **配置** | 环境变量 + 可选 config 文件 | JSON/YAML |

---

## 里程碑与时间预估

| 阶段 | 预估 | 关键产出 |
|------|------|----------|
| Phase 1 | 2–3 周 | MVP 可用，支持 hpn/skopeo |
| Phase 2 | 2 周 | 提取工具集 |
| Phase 3 | 2–3 周 | Registry 查询 + 工作流 |
| Phase 4 | 1–2 周 | Resources + 安全扩展 |

---

## 依赖与约束

- 各后端 CLI 需用户本地安装，MCP Server 不打包运行时
- Registry 认证：复用本地 `~/.docker/config.json` 或各工具自有配置
- 网络：需能访问目标 registry，代理配置沿用系统/工具配置

---

## 参考

- [Model Context Protocol](https://modelcontextprotocol.io/)
- [Cursor MCP 文档](https://cursor.com/docs/context/mcp)
- [Harpoon (hpn)](https://github.com/Ghostwritten/harpoon) — 容器镜像管理 CLI
- [nerdctl](https://github.com/containerd/nerdctl) — containerd 的 Docker 兼容 CLI
