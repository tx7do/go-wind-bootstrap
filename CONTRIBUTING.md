# 贡献指南

感谢关注 GoWind Bootstrap！提交 PR 前请花两分钟读完本页。

## 行为准则

参与本项目即代表你同意遵守[行为准则](./.github/CODE_OF_CONDUCT.md)。请在讨论、Issue 与 PR 中保持友善与专业。

## 仓库结构

根模块 `github.com/tx7do/go-wind-bootstrap` 提供引导器与 Builder 注册机制；`ai/`、`broker/`、`config/`、`database/`、`log/`、`oss/`、`registry/`、`transport/` 等目录下的每个适配器是**独立的 `go.mod` 子模块**，由宿主按需引入。仓库根没有 `go.work`，CI 显式 `GOWORK=off`——不要让一个杂散的 workspace 把模块串起来改变构建语义。Go 版本以 [go.mod](./go.mod) 为准。

## 本地验证

与 CI 同口径：

```bash
env GOWORK=off go build ./... && go vet ./... && go test -count=1 ./...   # 根模块
cd <adapter-dir> && env GOWORK=off go build ./...                          # 改到的适配器
(cd integration && env GOWORK=off go test -count=1 -v ./...)               # 集成测试，需要本机 etcd
```

## 提交前自检

1. **字段映射不要手写**。各适配器里「配置字段 → 上游选项」的机械映射由 [protoc-gen-fieldmap](https://github.com/tx7do/go-wind-toolkit) 依据适配器旁的 `mapping.spec.yaml` 生成到 `mapping.gen.go`。改映射规则后重新生成，并**连同 `mapping.gen.go` 一并提交**——CI 的 fieldmap-drift 作业会重新生成并检查 diff：

   ```bash
   go run github.com/tx7do/go-wind-toolkit/protoc-gen-fieldmap@latest \
     -I conf/proto -spec <adapter>/mapping.spec.yaml -out .
   ```

   需要特殊处理的字段（复合选项、TLS 装载、模式联动）用 `skip: true` 标记并保留在适配器的手工段；完整约定见 [docs/fieldmap-conventions.md](./docs/fieldmap-conventions.md)。服务器类适配器（`transport/http`、`transport/grpc`）与多数日志、MQ 适配器按设计保持手写，不要硬凑映射。
2. **新增适配器**：实现对应类型的 Builder 并用 `bootstrap.MustRegister*` 注册，补 `mapping.spec.yaml`，在 README「支持的组件」登记。
3. **安全默认值**：适配器不得在配置缺失时静默放宽——TLS 校验只能由使用者显式设置 `insecure_skip_verify` 关闭，凭据不得打进日志。
4. **文档**：README 是三语（`README.md` / `README_en.md` / `README_ja.md`），改了功能请三份同步；`_examples/` 只用于演示，不要往里放真实凭据；对使用者可见的变更在 [CHANGELOG.md](./CHANGELOG.md) 的 Unreleased 下加一条。

## 提交规范

采用 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/)：`<type>(<scope>): <subject>`，`scope` 用适配器目录名（如 `fix(broker/kafka): ...`），根模块用 `feat(bootstrap): ...`。标题中英文均可，结尾不加句号。

## 提交 Pull Request

1. 基于最新的 `main` 创建特性分支，不要直接在 `main` 上开发
2. 标题遵循提交规范；新增适配器时确认 CI 的「逐模块编译」与 fieldmap-drift 都通过
3. 一个 PR 只解决一个问题，便于评审与回退

## 报告问题

提 Issue 请附：适配器名与版本（tag 或 commit hash）、Go 版本、最小复现（YAML 配置片段 + 启动序列）。**安全漏洞请按 [SECURITY.md](./SECURITY.md) 私下上报，勿开公开 Issue。**
