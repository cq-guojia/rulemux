# 20261010-0000-project-readme-positioning-4x9v: 项目介绍重写：痛点 + 四层结构图（README 中英两版 + dsh 插件简介）

- **Tags**: 文档, project, readme, dsh, 插件, 结构
- **Status**: done · 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Sealed**: 2026-10-10 00:00:00 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

<!-- Header lines are maintained by the script, fixed order: Tags → Status → Created → Sealed.
     The `- **Tags**: …` line is inserted at the top by new --tags; omitted when there are no tags
     (category goes to the ledger and history only, never into this document).
     The `- **Sealed**: …` line is appended on close. -->

## Background
用户指出原项目介绍把重点放在「同步到当前工作区、不用软链」等实现细节，对读者没价值，要求转到「痛点 + 四层结构图」口径。

## To Do
（已结案）README 图在 GitHub / dsh 插件市场的渲染效果、插件列表那一句显示长度，只有用户侧能确认。

## Next
（已结案）

## Process
按用户原话重写两版 README §1：1.1 痛点（每家 agent 规则目录不同 / 每个工作区规则各一份 / 通用规则抽不出也管不动）→ 1.2 做法（四层结构图：统一规则 → 开发类·非开发类 → 小程序·后台·C 端·日常 → 单工作区，配 `file_group.use` 继承示例）→ 1.3 不变规矩；顶部 tagline 改为「一套规则，一个真源：一处修改，同步到所有 agent 的所有工作区」。`dsh-plugin/locale/{zh,en}.json` 的 `meta.description` 按同一口径浓缩（唯一真源 + 层级下放复用 + 一处修改全量同步）。

## Conclusion
项目介绍重写为「痛点 + 四层结构图」口径，并确立写介绍的统一口径：痛点三句 / 四层结构 / 核心卖点（唯一真源 + 层级下放复用 + 一处修改同步所有 agent 与所有工作区）/ 不写软链·不累积·注入时机等实现细节。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
