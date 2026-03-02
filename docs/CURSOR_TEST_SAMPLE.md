# Container Image MCP — Cursor 使用测试样例

**版本**：1.0  
**最后更新**：2025-03  
**测试项目**：[dockersamples/example-voting-app](https://github.com/dockersamples/example-voting-app)

---

## 1. 样例项目说明

### 1.1 项目简介

**example-voting-app** 是 Docker 官方示例项目，典型云原生微服务架构，包含：

| 组件 | 说明 | 镜像来源 |
|------|------|----------|
| vote | 投票前端（Python） | build 本地构建 |
| result | 结果展示（Node.js） | build 本地构建 |
| worker | 后台 Worker（.NET） | build 本地构建 |
| redis | 缓存 | `redis:alpine` |
| db | 数据库 | `postgres:15-alpine` |
| seed | 数据种子 | build 本地构建 |

项目包含 `docker-compose.yml`、`docker-stack.yml`、`k8s-specifications/`，适合验证 Container Image MCP 的提取、拉取、离线打包等能力。

### 1.2 前置准备

1. **克隆样例项目**：
   ```bash
   git clone https://github.com/dockersamples/example-voting-app.git
   cd example-voting-app
   ```

2. **安装 Container Image MCP**：按 [README](../README.md) 构建并配置 Cursor `mcp.json`

3. **安装后端 CLI**：至少安装 `skopeo` 或 `docker`（无 daemon 环境用 skopeo）

---

## 2. 在 Cursor 中的测试样例

以下为在 Cursor Chat 中可直接向 AI 发出的自然语言指令，AI 会调用 Container Image MCP 的相应工具完成操作。

### 2.1 镜像引用提取

#### 样例 1：从 docker-compose 提取镜像列表

**用户输入**：
> 帮我从当前项目的 `docker-compose.yml` 中提取所有镜像引用

**AI 调用**：`extract_from_compose`  
**预期输出**：
```json
{
  "images": ["redis:alpine", "postgres:15-alpine"],
  "sources": [
    {
      "file": "docker-compose.yml",
      "refs": ["redis:alpine", "postgres:15-alpine"]
    }
  ]
}
```

**说明**：该项目的 vote、result、worker、seed 使用 `build:` 本地构建，仅 redis、db 使用 `image:` 字段。

---

#### 样例 2：递归扫描整个项目提取镜像

**用户输入**：
> 递归扫描 `example-voting-app` 目录，提取所有 Dockerfile、Compose、K8s 中的镜像引用

**AI 调用**：`extract_from_directory`  
**预期输出**：包含 `docker-compose.yml`、`k8s-specifications/` 下 manifest、各服务 `Dockerfile` 中的 FROM 等镜像引用。

---

#### 样例 3：从 K8s manifest 提取镜像

**用户输入**：
> 从 `k8s-specifications/` 目录下的 YAML 文件中提取所有 image 字段

**AI 调用**：`extract_from_manifests`（paths 为 k8s-specifications 下的文件列表）  
**预期输出**：K8s deployment、pod 等中的镜像引用列表。

---

### 2.2 镜像拉取与保存

#### 样例 4：根据 docker-compose 拉取依赖镜像

**用户输入**：
> 根据 `docker-compose.yml` 拉取所有需要的镜像到本地

**AI 调用**：
1. `extract_from_compose` 得到 `["redis:alpine", "postgres:15-alpine"]`
2. `pull_images`（images 为上述列表）

**说明**：若后端为 Skopeo，拉取到默认 `./images` 目录；若为 Docker，拉取到本地 daemon。

---

#### 样例 5：拉取镜像并保存为离线 tar 包

**用户输入**：
> 把 `redis:alpine` 和 `postgres:15-alpine` 拉取后保存到 `./offline-images.tar`

**AI 调用**：
1. `pull_images`（images, path）或
2. `save_images`（若已拉取到本地）

**说明**：Skopeo 可直接 `copy` 到 `docker-archive:./offline-images.tar`；Docker 需先 `pull` 再 `save`。

---

### 2.3 Registry 查询与校验

#### 样例 6：检查镜像是否存在于 Registry

**用户输入**：
> 检查 `redis:alpine` 在 Docker Hub 是否可访问

**AI 调用**：`check_image_exists`  
**预期输出**：`{"exists": true, "digest": "sha256:..."}` 或 `{"exists": false}`

---

#### 样例 7：列出镜像的 tag 列表

**用户输入**：
> 列出 Docker Hub 上 `library/redis` 的 tag 列表

**AI 调用**：`list_registry_tags`（registry=docker.io, repo=library/redis）

---

#### 样例 8：验证项目镜像可访问性

**用户输入**：
> 验证 `docker-compose.yml` 中所有镜像在 Docker Hub 是否都可访问，返回失败的列表

**AI 调用**：
1. `extract_from_compose` 得到镜像列表
2. `validate_images_accessible` 批量校验

**预期输出**：`{"failed": [], "backend": "skopeo"}`（全部可访问时 failed 为空）

---

### 2.4 离线打包工作流

#### 样例 9：为项目准备离线部署包

**用户输入**：
> 帮我把 example-voting-app 用到的所有镜像打成离线包，输出到 `./offline-bundle.tar`，用于内网部署

**AI 调用**：`prepare_offline_bundle`（source=当前项目根目录，output=./offline-bundle.tar）

**流程**：提取 → 拉取 → 保存为 tar。适合无外网环境。

---

### 2.5 镜像清单对比

#### 样例 10：对比两个环境的镜像版本

**用户输入**：
> 我有 staging 和 production 两套 K8s manifest，分别在 `k8s-specifications/staging/` 和 `k8s-specifications/production/`，帮我对比两边用的镜像有哪些不同

**AI 调用**：
1. `extract_from_manifests` 分别对两个目录
2. 将结果保存为 JSON
3. `diff_image_lists`（list_a_path, list_b_path）

**预期输出**：`{"only_in_a": [...], "only_in_b": [...], "common": [...]}`

---

### 2.6 Phase 5 差异化能力

#### 样例 11：策略合规检查

**用户输入**：
> 检查当前项目中的镜像引用是否符合策略：禁止 latest、必须使用 digest、只允许 docker.io 白名单

**AI 调用**：`check_project_policies`（path=项目根路径，可选 no_latest、must_use_digest、registry_whitelist）

**预期输出**：`{"passed": true/false, "violations": [...]}`，违规项含 rule、file、image、line

---

#### 样例 12：项目级漏洞汇总

**用户输入**：
> 扫描项目内所有镜像的漏洞，按严重性汇总并给出修复建议

**AI 调用**：`scan_project_vulnerabilities`（path=项目根路径）  
**依赖**：Trivy CLI 需已安装

**预期输出**：summary（critical/high/medium 数量）、by_image（每镜像 CVE 及 fix 建议）、by_source

---

#### 样例 13：镜像漂移报告与建议

**用户输入**：
> 对比 staging 和 production 的镜像清单，给出哪些需要同步、升级或回退

**AI 调用**：
1. 分别 extract 得到两个清单，保存为 JSON
2. `image_drift_report`（list_a_path, list_b_path）

**预期输出**：only_in_a、only_in_b、version_drift（含 recommendation、reason）

---

#### 样例 14：基础镜像升级推荐

**用户输入**：
> 项目里用的 alpine、nginx 等基础镜像，推荐升级到哪些版本更安全

**AI 调用**：`recommend_base_image_updates`（path=项目根路径）

**预期输出**：recommendations（current、recommended、reason）

---

#### 样例 15：项目 SBOM 聚合

**用户输入**：
> 聚合项目内所有镜像的 SBOM，做依赖去重和许可证汇总

**AI 调用**：`aggregate_project_sbom`（path=项目根路径）  
**依赖**：Trivy CLI 需已安装

**预期输出**：合并后的 CycloneDX SBOM、参与聚合的镜像列表

---

### 2.7 Resources 读取

#### 样例 16：读取本地镜像列表

**用户输入**：
> 列出我本机 Docker/containerd 中已有的镜像

**AI 调用**：读取 Resource `container-image://local`  
**说明**：需后端支持 List（Docker/Podman/nerdctl），Skopeo 不支持。

---

#### 样例 17：读取 Registry 某镜像的 tag 列表

**用户输入**：
> 读取 registry 上 nginx 镜像的 tag 列表

**AI 调用**：读取 Resource `registry://docker.io/library/nginx/tags`

---

## 3. 测试检查清单

| 序号 | 能力 | 用户指令示例 | 预期工具/Resource |
|------|------|--------------|-------------------|
| 1 | 提取 compose | 从 docker-compose.yml 提取镜像 | extract_from_compose |
| 2 | 提取目录 | 递归扫描目录提取镜像 | extract_from_directory |
| 3 | 提取 manifests | 从 K8s YAML 提取 | extract_from_manifests |
| 4 | 拉取镜像 | 拉取 redis:alpine | pull_images |
| 5 | 保存镜像 | 保存为 tar | save_images |
| 6 | 检查存在 | 检查镜像是否可访问 | check_image_exists |
| 7 | 列出 tag | 列出 registry tag | list_registry_tags |
| 8 | 验证可访问 | 批量验证镜像 | validate_images_accessible |
| 9 | 离线打包 | 准备离线包 | prepare_offline_bundle |
| 10 | 清单对比 | 对比两个镜像清单 | diff_image_lists |
| 11 | 策略合规 | 检查项目镜像策略 | check_project_policies |
| 12 | 漏洞汇总 | 项目级 Trivy 扫描 | scan_project_vulnerabilities |
| 13 | 镜像漂移 | 对比清单并推荐动作 | image_drift_report |
| 14 | 基础镜像推荐 | 推荐基础镜像升级 | recommend_base_image_updates |
| 15 | SBOM 聚合 | 聚合项目 SBOM | aggregate_project_sbom |
| 16 | 本地镜像 | 读取本地镜像列表 | container-image://local |
| 17 | Registry tag | 读取 tag 列表 | registry://.../tags |

---

## 4. 其他可选测试项目

若需测试 Helm Chart 提取，可选用：

| 项目 | 说明 |
|------|------|
| [bitnami/charts](https://github.com/bitnami/charts) | 含大量 Helm Chart，values.yaml 中有 image 配置 |
| [kubernetes/examples](https://github.com/kubernetes/examples) | 官方 K8s 示例，含 deployment、service 等 |
| [nginx](https://github.com/nginxinc/kubernetes-ingress) | NGINX Ingress Controller，含 Helm 与 K8s manifest |

---

## 5. 故障排查

| 现象 | 可能原因 | 处理 |
|------|----------|------|
| 工具调用失败 | 后端未安装 | 安装 skopeo/docker 并确认 `which skopeo` 或 `which docker` |
| extract 无结果 | 路径错误 | 确认相对路径基于 Cursor 工作区根目录 |
| pull/save 超时 | 网络或 Registry | 检查代理、Registry 可达性 |
| List 报错 | 后端不支持 | Skopeo 不支持 List，改用 Docker/Podman/nerdctl |

---

*本文档基于 dockersamples/example-voting-app 编写，可作为 Cursor 中使用 Container Image MCP 的实操参考。*
