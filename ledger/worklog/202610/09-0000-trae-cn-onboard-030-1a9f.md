# 20261009-0000-trae-cn-onboard-030-1a9f: Trae CN 接入封板（发 `v0.3.0`）

- **Tags**: 运维, trae, 封板, 接入, 文档, 索引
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
坐实 trae 规则目录 `.trae/rules`（递归读、`.md` 加载含可选 frontmatter、`.mdc` 不加载）、用户级 hook 落点 `~/.trae-cn/hooks.json`（CN）/ `~/.trae`（intl）；`Verified=true`，`init --agent trae` 可用。**per-agent 变化提示决策落定**：trae 在会话开始即读取规则（首会话即得）⇒ `SessionHint` 保持 `false`（不设 `HintProtocol`），无需"请新开会话"提示；CodeBuddy/WorkBuddy 因"会话开始固定快照、不热重载"保持 `SessionHint:true`。统一原则＝仅对「会话内不重读规则目录」的 agent 开 `SessionHint`。`v0.3.0` 已推 origin + 发 npm `latest`，作为封板版本，**无后续代码改动**

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
