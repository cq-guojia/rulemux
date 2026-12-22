# 20261009-0000-upgrade-refresh-hook-021-6b3c: 升级即刷新钩子 + CodeBuddy 配置目录核实（发 `v0.2.1`）

- **Tags**: 运维, upgrade, codebuddy, hook, 升级, 钩子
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
`hooks.Inspect`/`Refresh`：只重写 rulemux 自己装过的钩子条目（含 `--workbuddy` 别名旧格式）、**不创建文件或目录**、已是最新不写盘；新增 `rulemux init --refresh`（无 `--agent` 时遍历全部注册 agent 只刷已装者）；npm `postinstall`（仅全局安装、非 CI、非 sudo、任何异常 exit 0）实现「全局升级即自动刷新」；`doctor` 钩子检测改三态（最新/已装但格式过期/未装）并给修复命令；核实 CodeBuddy 4.12.1 的 `CODEBUDDY_CONFIG_DIR`（`getCodeBuddyHomeDir()`）并落地为「环境变量优先、缺失回退 `~`」

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
