# 20261010-0000-project-readme-layering-take2-8y5z: 层级垫层：还原四层原文 + 只在下面加 `…`（README 中英两版）

- **Tags**: 文档, project, readme, 层级
- **Status**: done · 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Sealed**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

<!-- Header lines are maintained by the script, fixed order: Tags → Status → Created → Sealed.
     The `- **Tags**: …` line is inserted at the top by new --tags; omitted when there are no tags
     (category goes to the ledger and history only, never into this document).
     The `- **Sealed**: …` line is appended on close. -->

## Background
用户要求保留已点头过的四层原文与例子，不要改写，只在下面加「点点点」垫层。

## To Do
（已结案）

## Next
（已结案）

## Process
基线 = 加垫层之前那版 `b49ac8a`；判据：`git diff b49ac8a` **只有 `+` 行、零 `-` 行**（原版一字未动），实测已确认。
改动全部是「加」：第 3 层四个分支（小程序 / 后台 / C 端 / 工作区日常）下各加一个 `└─ …` 垫层；§1.2 / §5.2 要点末尾新增「层数不限 / No depth limit」。**原样保留**四层原文与例子（第 1 层统一规则、第 2 层开发类 / 非开发类、第 3 层小程序·后台·C 端·工作区日常、**第 4 层 · 某个工作区自己的规则**）、三条原要点、`base → dev → miniapp → proj-x` 的 toml 示例。

## Conclusion
垫层完成且**零删改**（相对基线只增不改）；教训：用户认可的例子 / 原文只增不改，要加信息就在下面垫一层，改完用 `git diff <基线>` 自查应只有 `+` 行。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
