# 20261009-0000-config-tilde-expand-026-2d8a: 配置路径支持 `~` 展开（发 `v0.2.6`）

- **Tags**: 建设, config, 文档, 索引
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
配置里的 `path` / `workspace` 支持 `~` / `~/` 开头，由 `agents.ExpandHome` 统一展开（全项目单一真源，复用于钩子路径与配置路径），同一份 `config.toml` 可跨机器、跨用户复用；展开在组引用合并之前完成，含 glob 的值先展开再匹配、语义不变；`init` 示例配置与设计文档同步

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
