# Container Image MCP

通用容器镜像管理 MCP Server，支持多 CLI 后端（Harpoon、Skopeo、Docker、Podman、nerdctl），为 Cursor、Claude 等 AI 助手提供镜像拉取、推送、提取、查询及工作流能力。

## 安装

### 前置要求

- Go 1.21+
- 至少安装以下 CLI 之一：**skopeo**、**docker**、**podman**、**nerdctl**、**hpn**

### 方式一：预编译二进制（推荐）

在 [Releases](https://github.com/Ghostwritten/container-image-mcp/releases) 下载对应平台的二进制，解压后放入 PATH 或指定路径，在 Cursor 的 `mcp.json` 中配置 `command` 指向该可执行文件。

### 方式二：go install

```bash
go install github.com/Ghostwritten/container-image-mcp/cmd/container-image-mcp@latest
```

安装后 `command` 可配置为 `container-image-mcp`（需在 PATH 中）。

### 方式三：本地构建

```bash
git clone https://github.com/Ghostwritten/container-image-mcp.git
cd container-image-mcp
go build -o bin/container-image-mcp ./cmd/container-image-mcp
# 或
make build
```

## Cursor 配置

在 `.cursor/mcp.json` 或 `~/.cursor/mcp.json` 中添加：

```json
{
  "mcpServers": {
    "container-image": {
      "command": "/path/to/container-image-mcp",
      "args": ["serve"],
      "env": {
        "DOCKER_CONFIG": "${env:HOME}/.docker"
      }
    }
  }
}
```

可选：指定后端

```json
{
  "mcpServers": {
    "container-image": {
      "command": "/path/to/container-image-mcp",
      "args": ["serve", "--backend", "skopeo"]
    }
  }
}
```

## 支持的后端

| 后端    | 说明                                   |
|---------|----------------------------------------|
| skopeo  | 无 daemon、直接 Registry 操作，CI 友好 |
| docker  | 最常见运行时                           |
| podman  | 无 root、兼容 Docker                   |
| nerdctl | containerd 兼容、K3s/边缘常用          |
| hpn     | Harpoon，批量操作                      |

## 工具列表

### 基础镜像操作

- `pull_images` - 拉取镜像
- `push_images` - 推送到 Registry
- `save_images` - 保存为 tar
- `load_images` - 从 tar 加载
- `list_images` - 列出镜像
- `inspect_image` - 查看 manifest

### 镜像引用提取

- `extract_from_dockerfile` - 从 Dockerfile 提取
- `extract_from_manifests` - 从 K8s YAML 提取
- `extract_from_compose` - 从 docker-compose 提取
- `extract_from_helm` - 从 Helm chart 提取
- `extract_from_directory` - 递归扫描目录

### Registry 查询与工作流

- `list_registry_tags` - 列出镜像 tag
- `get_image_manifest` - 获取 manifest
- `check_image_exists` - 检查镜像存在性
- `compare_local_remote` - 对比本地与远程
- `prepare_offline_bundle` - 离线打包
- `mirror_images` - 镜像迁移
- `validate_images_accessible` - 可访问性校验
- `diff_image_lists` - 镜像清单对比

### 差异化能力

- `check_project_policies` - 策略合规检查（禁止 latest、digest、Registry 白名单）
- `scan_project_vulnerabilities` - 项目级漏洞汇总（依赖 Trivy）
- `image_drift_report` - 镜像漂移报告与升级建议
- `recommend_base_image_updates` - 基础镜像升级推荐
- `aggregate_project_sbom` - 项目 SBOM 聚合（依赖 Trivy）

## Resources

- `container-image://local` - 本地镜像列表
- `container-image://tar-files?path=./images` - tar 文件列表
- `registry://{registry}/{repo}/tags` - tag 列表

## 安全扩展（可选）

后续可集成 Trivy/Grype 漏洞扫描、cosign 签名验证等，详见 [docs/roadmap.md](docs/roadmap.md)。

## 文档

- [使用文档](docs/USAGE.md)
- [设计文档](docs/DESIGN.md)
- [开发路线图](docs/roadmap.md)
- [MCP 与 Agent 能力对比](docs/MCP_VS_AGENT.md)

## License

MIT License. See [LICENSE](LICENSE).
