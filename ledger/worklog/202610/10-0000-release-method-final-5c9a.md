# 20261010-0000-release-method-final-5c9a: 发布方式定稿：GitHub Release 走 CI，npm **手动**发，不配 `NPM_TOKEN`

- **Tags**: 运维, release, github, git, npm, 发布
- **Status**: done · 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Sealed**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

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
用户原话「那个不配，以后还是手动的」⇒ 推 tag 只触发交叉编译 + GitHub Release；npm 永远是已登录 shell 里手动 `npm publish`。两个包：`rulemux`（主包，含 5 平台二进制）、`rulemux-dsh`（`dsh-plugin/`，独立包、改了要单独发）。本轮实际发出：`rulemux@0.3.2`、`rulemux-dsh@0.3.5`（首发）。步骤写进根 README §9（中英）

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
