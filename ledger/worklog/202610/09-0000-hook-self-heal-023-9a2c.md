# 20261009-0000-hook-self-heal-023-9a2c: 钩子刷新改为「二进制自愈」，去掉 npm postinstall（发 `v0.2.3`）

- **Tags**: 建设, hook, npm, 钩子, 文档, 索引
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
npm 11 起安装脚本要 `allow-scripts` 白名单放行（实测已被警告提示，将来会默认拦）⇒ 不把「升级即刷新钩子」押在别人的脚本策略上：**删掉 `postinstall` 与 `bin/postinstall.js`**，改由二进制自愈 —— 任一次 `sync`（含「旧格式钩子调起、不带 `--hook`」那种）都会把「我们自己那条旧钩子」就地升级（复用 `Inspect`/`Refresh`：只改自己那条、不创建、已是最新不写盘、失败只警告、诊断走 stderr）；任何安装方式都自动生效。冒烟改为验证自愈（新增：旧钩子被就地升级且别家条目与其它键原样保留；未装过绝不创建）；并按用户实测反馈改进变化提示文案 —— **点名对象**（「rulemux 注入到本工作区的规则文件已更新」），避免原先「规则已变更」没有主语、用户不知道是哪套规则

## Conclusion
已完成。成果即上方过程所述，亦见历史索引摘要。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id <id> --note "...". -->
