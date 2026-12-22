# 20261009-0000-init-refresh-024-5e8b: `init --refresh` 遍历范围收窄为「已核实 agent」（发 `v0.2.4`）

- **Tags**: 建设, init, agent, 文档, 索引
- **Status**: done · 2026-10-09 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-10-09 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Sealed**: 2026-10-09 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

<!-- Header lines are maintained by the script, fixed order: Tags → Status → Created → Sealed.
     The `- **Tags**: …` line is inserted at the top by new --tags; omitted when there are no tags
     (category goes to the ledger and history only, never into this document).
     The `- **Sealed**: …` line is appended on close. -->

## Background
本工作包背景见历史索引摘要（原过程文档未单列背景）。

## To Do
（已结案，原过程文档未单列待办项）

## Next
（已结案，无后续动作）

## Process
无 `--agent` 时由 `agents.All()`（注册表全部 5 行）改为 `agents.Supported()`（只含已核实者），与 `sync` / 安装的取值口径拉齐：未核实的 agent 连配置文件都不去读，输出不再出现"登记了但没实现"的噪音行；`init --help` 与接入清单同步措辞。**注**：`v0.2.3` 在 npm 上是 staged（未上线）状态、无法覆盖发布，故直接发 0.2.4

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
