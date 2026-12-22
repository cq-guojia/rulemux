# 20261008-0000-release-pipeline-012-6d4f: 发版流水线实测通过 + `rulemux@0.1.2` 上线

- **Tags**: 运维, release, rulemux, 文档, 索引
- **Status**: done · 2026-10-08 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-10-08 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Sealed**: 2026-10-08 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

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
打 tag 触发 release 流水线：5 平台交叉编译 + GitHub Release 自动挂产物全绿（修复 release job 缺 checkout 的 bug）；npm 的 0.1.2 因仓库未配 `NPM_TOKEN` 由手动 `npm publish` 补发，现为 `latest`

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
