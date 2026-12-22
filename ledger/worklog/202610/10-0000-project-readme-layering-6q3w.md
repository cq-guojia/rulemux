# 20261010-0000-project-readme-layering-6q3w: 层级改为「无限下放」：第 N 层（README 中英两版 + dsh 插件简介）

- **Tags**: 文档, project, readme, dsh, 插件, 层级
- **Status**: done · 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Sealed**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

<!-- Header lines are maintained by the script, fixed order: Tags → Status → Created → Sealed.
     The `- **Tags**: …` line is inserted at the top by new --tags; omitted when there are no tags
     (category goes to the ledger and history only, never into this document).
     The `- **Sealed**: …` line is appended on close. -->

## Background
用户认可四层结构，但指出只画到第 3 层会让人以为层数有上限，问「第 N 层是不是能无限支撑下去」。

## To Do
（已结案）

## Next
（已结案）

## Process
先核实代码事实（不猜）：`use` 是**递归展开、无深度上限**（`internal/config/config.go:503-543` 的 `expandFG`/`expandWG` 递归自身、无层数计数）；唯一约束是**成环**（A 引 B、B 又引 A ⇒ 加载即报错，回归用例 `TestGroupCycleError`）；引用未定义组 / 组重名 ⇒ 报错；文件组与工作区分组**都**支持 `use` 嵌套。
据此改两版 README §1.2 结构图：第 3 层每个分支下补「└─ 第 4 层 · … · 第 N 层」，「第 4 层 · 单个工作区」改称**最底层（第 N 层）**；§1.2 与 §5.2 补「层数不限 / 工作区分组同样支持嵌套 / 成环报错」；`dsh-plugin/locale` 简介分层链改为「… → 单个工作区，层数不限」。

## Conclusion
层级改为「无限下放」口径坐实：图上第 3 层只是常用切法、非上限，硬约束只有不成环；介绍口径补充「想套多少层就套多少层」。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
