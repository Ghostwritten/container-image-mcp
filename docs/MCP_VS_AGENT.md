# Container Image MCP 与纯 Agent 的能力对比

**版本**：1.0  
**最后更新**：2025-03  
**目的**：说明使用 Container Image MCP 与仅依赖 AI Agent（运行终端、读写文件、写脚本）完成容器镜像相关任务时的差异。

---

## 1. 理论前提

AI Agent 在原理上具备以下能力：

- 执行终端命令（`skopeo`、`docker`、`trivy` 等）
- 读写项目文件（Dockerfile、compose、K8s manifest 等）
- 解析命令输出（JSON、纯文本）
- 编写并执行脚本（bash、Python 等）串联多步流程

因此，**Container Image MCP 提供的绝大多数功能，理论上都可以由 Agent 自行实现**。真正拉开差距的是：**环境依赖、实现复杂度、可靠性、结构化输出**。

---

## 2. 能力对比总览

| 维度 | 纯 Agent | Container Image MCP |
|------|----------|---------------------|
| **实现方式** | 动态生成命令/脚本，逐条执行 | 预定义工具，一次调用完成 |
| **输出格式** | 依赖解析 CLI 文本，易变 | 结构化 JSON，固定 schema |
| **多步流程** | 需多轮调用、中间解析、易漏步骤 | 单次调用完成端到端流程 |
| **后端抽象** | 需显式判断 skopeo/docker/podman | 自动检测并路由，统一接口 |
| **Token 消耗** | 长 CLI 输出占用上下文 | 紧凑 JSON，减少 token |
| **一致性** | 每次可能用不同方式实现 | 同一工具输出格式恒定 |
| **环境要求** | 用户需安装并说明可用 CLI | MCP 统一处理，未安装时明确报错 |

---

## 3. 按能力类别对比

### 3.1 基础操作（pull、push、inspect、save、load、list）

| 能力 | Agent 实现 | MCP 实现 | 差异说明 |
|------|------------|----------|----------|
| **pull_images** | 构造 `skopeo copy` 或 `docker pull`，解析 stdout/stderr | 调用工具，返回 `{stdout, stderr, backend, image_count}` | Agent 需根据环境选择 CLI，MCP 自动路由 |
| **inspect_image** | `skopeo inspect` 或 `docker inspect`，解析 JSON | 返回统一 `ImageInfo` 结构 | Agent 解析可能漏字段，MCP 输出固定 |
| **list_images** | `docker images` / `skopeo` 等，格式各异 | 统一 `ListImagesOutput` | Agent 难以处理多后端差异 |

**结论**：基础操作 Agent 可做，但 MCP 提供统一接口与稳定输出，减少重复劳动和出错概率。

---

### 3.2 镜像引用提取（extract_from_*）

| 能力 | Agent 实现 | MCP 实现 | 差异说明 |
|------|------------|----------|----------|
| **extract_from_dockerfile** | 正则匹配 `FROM`、`COPY --from=` | 解析并去重，输出 `ImageRefList` | Agent 易漏边缘格式，需手写正则 |
| **extract_from_compose** | 解析 YAML，遍历 `services.*.image` | 支持多种 compose 变体，统一输出 | Agent 需处理多种 YAML 结构 |
| **extract_from_manifests** | 解析 K8s YAML，处理多文档 | 支持多文档、嵌套结构 | 实现繁琐，易漏嵌套 image |
| **extract_from_directory** | 递归扫描 + 多次解析 | 一次调用完成，聚合去重 | Agent 需多次调用 + 聚合，易漏文件类型 |

**结论**：提取逻辑 Agent 能写，但需处理多种文件格式与边缘情况，MCP 已封装并测试。

---

### 3.3 Registry 查询与工作流

| 能力 | Agent 实现 | MCP 实现 | 差异说明 |
|------|------------|----------|----------|
| **list_registry_tags** | `skopeo list-tags`，解析 JSON | 直接返回 tag 列表 | 需处理 skopeo 输出格式 |
| **check_image_exists** | 拉取 manifest 或调用 registry API | 统一返回 `{exists, digest}` | Agent 难以处理私有 registry 认证 |
| **prepare_offline_bundle** | extract → pull → save 三步串联 | 一次调用完成 | Agent 易漏步骤、失败处理不完善 |
| **mirror_images** | 循环 `skopeo copy` | 批量处理，统一错误返回 | Agent 需处理重试、部分失败 |

**结论**：工作流类任务 Agent 需多轮调用与状态维护，MCP 将流程原子化，可靠性更高。

---

### 3.4 差异化能力（Phase 5）

| 能力 | Agent 实现 | MCP 实现 | 差异说明 |
|------|------------|----------|----------|
| **check_project_policies** | 需手写规则引擎，解析多格式文件 | 内置 no_latest、digest、白名单等规则 | Agent 难以表达「组合策略 + 定位到文件/行」 |
| **scan_project_vulnerabilities** | extract + 循环 trivy + 聚合 JSON | 一次调用，按严重性汇总 | Agent 需解析 Trivy JSON 并按 CVE 去重 |
| **image_drift_report** | diff + 语义版本比较 + 推荐逻辑 | 内置版本解析与 recommendation | Agent 需实现语义版本比较、生成建议 |
| **recommend_base_image_updates** | list-tags + 版本排序 + CVE 关联 | 一次调用完成 | Agent 需拉取 tag 列表并做语义排序 |
| **aggregate_project_sbom** | 多镜像 SBOM 合并 + 去重 | 合并 CycloneDX，按 purl 去重 | Agent 难以正确处理 SBOM 合并逻辑 |

**结论**：这些能力用单一 CLI 难以完成，Agent 需组合多工具并编写复杂逻辑，MCP 封装后一次调用即可。

---

## 4. Agent 难以或不便实现的场景

| 场景 | 原因 |
|------|------|
| **外部 API 调用** | Docker Hub 搜索、私有 Registry Catalog API 等需 HTTP + 鉴权，Agent 难以直接完成 |
| **多步骤原子性** | 如 build → tag → push，失败需回滚或重试，Agent 难以维护状态 |
| **跨环境一致性** | 同一逻辑在 Mac / Linux / CI 中行为一致，Agent 每次可能生成不同脚本 |
| **大规模输出解析** | Trivy 扫描、SBOM 等输出巨大，Agent 解析易漏、耗 token |
| **语义与规则引擎** | 版本比较、策略组合、推荐动作，Agent 需反复推理，MCP 已内置 |

---

## 5. 何时用 MCP、何时用 Agent

### 5.1 优先使用 MCP 的情况

- 需要**结构化、可编程**的输出（如 JSON 供下游使用）
- 涉及**多步串联**的流程（离线打包、镜像迁移、部署前检查）
- 需要**跨后端**抽象（skopeo / docker / podman 自动选择）
- 使用**差异化能力**（策略检查、漏洞汇总、漂移报告、SBOM 聚合等）
- 希望**减少 token 消耗**（紧凑 JSON 替代长 CLI 输出）

### 5.2 Agent 单独可胜任的情况

- 简单单次命令（如「帮我拉取 nginx:latest」）
- 一次性、无需复用的脚本编写
- 环境明确、只需一种 CLI 的场景
- 探索性操作，不追求输出格式稳定

---

## 6. 总结

| 对比项 | 纯 Agent | Container Image MCP |
|--------|----------|---------------------|
| **能力覆盖** | 理论上可覆盖 | 预定义工具集，覆盖常见场景 |
| **实现成本** | 每次需生成命令/脚本 | 一次配置，长期复用 |
| **可靠性** | 依赖模型输出与解析 | 固定实现，输出可预期 |
| **维护性** | 无统一接口 | 工具版本可控，升级集中 |
| **适用人群** | 轻量、临时任务 | DevOps、SRE、平台工程师的日常工作流 |

**核心结论**：Container Image MCP 的价值不在于「能做 Agent 做不了的事」，而在于**降低实现成本、提升可靠性与一致性**，让 AI 助手在容器镜像场景下更稳定、高效地完成任务。
