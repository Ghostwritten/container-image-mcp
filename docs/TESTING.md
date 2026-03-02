# Container Image MCP 测试说明

## 单元测试

运行所有单元测试：

```bash
go test ./...
```

或仅测试核心模块：

```bash
go test ./internal/extract/... ./internal/policy/... ./internal/version/... -v
```

### 覆盖的能力

| 模块 | 测试内容 |
|------|----------|
| extract | FromDockerfile、FromCompose、FromDirectory |
| policy | Check（no_latest、registry_whitelist） |
| version | ParseImageRef、Compare 语义版本比较 |

## 构建

```bash
make build
# 或
go build -o bin/container-image-mcp ./cmd/container-image-mcp
```

如遇 `GOROOT` 错误，可先执行：

```bash
unset GOROOT
```

如网络受限，可使用国内代理：

```bash
GOPROXY=https://goproxy.cn,direct go build -o bin/container-image-mcp ./cmd/container-image-mcp
```

## 集成测试（需本地 CLI）

以下能力依赖本地安装的 CLI，需在对应环境下手动验证：

| 工具 | 依赖 | 验证方式 |
|------|------|----------|
| pull_images, push_images, inspect_image | skopeo 或 docker | 在 Cursor 中调用 |
| extract_from_* | 无 | 单元测试已覆盖 |
| check_project_policies | 无 | 单元测试已覆盖 |
| scan_project_vulnerabilities | Trivy | 需安装 Trivy |
| image_drift_report | 无 | 需提供两个 JSON 清单路径 |
| recommend_base_image_updates | skopeo | 需安装 skopeo |
| aggregate_project_sbom | Trivy | 需安装 Trivy |

## 在 Cursor 中手动测试

1. 配置 `mcp.json`，指向 `bin/container-image-mcp serve`
2. 打开包含 `docker-compose.yml` 或 `Dockerfile` 的项目
3. 在 Cursor Chat 中尝试：
   - 「从当前项目的 docker-compose.yml 中提取所有镜像」
   - 「检查当前项目的镜像引用是否符合策略」
   - 「递归扫描项目目录提取所有镜像引用」

详见 [CURSOR_TEST_SAMPLE.md](./CURSOR_TEST_SAMPLE.md)。
