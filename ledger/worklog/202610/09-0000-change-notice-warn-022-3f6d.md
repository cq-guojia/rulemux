# 20261009-0000-change-notice-warn-022-3f6d: 变化提示改为「先输出警告」（发 `v0.2.2`）

- **Tags**: 建设, change, 提示, 文档, 索引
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
实测坐实：宿主**确实**会把提示注入模型上下文，但文案若只写"请转告用户"，模型忙于回答用户问题时常不转述 ⇒ 用户看不到任何提示。故把注入文案从一句话改成**硬指令**：要求模型在**任何输出之前**（先于其它文字/工具/回答）、以**警告样式**、用**当前与用户沟通的语言**（明确不许照抄英文）先输出警告，再继续用户请求。无变化时仍零输出，协议仍为单行 JSON

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
