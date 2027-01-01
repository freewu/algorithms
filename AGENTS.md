# AGENTS.md

本文件约定本仓库（算法题解集：`leetcode/`、`lintcode/`、`codeforces/`、`problems/`）的协作与发布规则。

## 发布里程碑（Release Milestone）

当收到发布里程碑指令：

```
git tag <里程碑版本号>
```

即视为触发一次发布（例如 `git tag v1.0.0`），等价行为约定为：

1. 推送里程碑标签（`git push origin <里程碑版本号>`）触发 GitHub Actions 的 `release` 工作流。
2. `release` 工作流会把仓库内容打包成 `.zip` 文件，并作为发布资产（release asset）上传。
3. 工作流会汇总该里程碑对应的变更内容（本次里程碑相对上一个里程碑的题解/文件变更），写入 GitHub Release 的正文（release notes / body）。

### 定时发布

- `.github/workflows/release.yml` 配置了 `cron: "0 15 31 12 *"`（UTC 15:00 = 北京时间 23:00）：
  每年 12-31 23:00 自动创建并推送 `v{year}` 标签（如 `v2027`），并生成对应的 GitHub Release（zip 资产 + release notes）。
- 定时任务仅在默认分支 `master` 上生效；若目标标签或 Release 已存在则跳过，保持幂等。

### 代理（Agent）执行要点

- 用户给出 `git tag <里程碑版本号>` 形式的指令时，按上述发布流程处理：创建标签并推送以触发 `release` 工作流。
- 里程碑版本号沿用用户给出的字面值（如 `v1.0.0`），不要自行改写或追加前缀。
- 标签一旦推送即触发发布，属不可逆操作；执行前需确认工作区干净且提交已推送。
