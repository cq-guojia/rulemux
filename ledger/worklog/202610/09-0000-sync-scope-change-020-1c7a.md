# 20261009-0000-sync-scope-change-020-1c7a: 同步范围改造 + 变化提示（发 `v0.2.0`）

- **Tags**: 建设, sync, 同步范围, 同步, 提示, 文档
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
修掉「在非配置工作区跑同步会把已投放文件清空」的安全事故（不匹配则整体跳过）；新增 `sync --all`（只走账本、不读 cwd、目录不存在跳过 + 仅 `ENOENT` 才 GC 账本条目）；账本升级 v2（工作区 × Agent，旧格式自动迁移不丢条目）；Tier-1 钩子加 `--hook` 门禁，确有变化时输出一条「规则有变化，请新开会话」协议 JSON（无变化 stdout 字节级为空，人类日志改走 stderr）；顺手同步该工作区历史上用过的其它写目录 agent（只写已存在目录）；目录创建/同步两条硬原则；workbuddy 并入 codebuddy 别名

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
