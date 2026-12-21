# 20261221-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill: 适配 Gemini 与反重力两个 Agent 并同步规则和 skill

- **Tags**: 适配, Gemini, 反重力, 规则同步, 技能同步
- **Status**: doing · 2026-12-21 15:05:57 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-12-21 15:03:21 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

<!-- Header lines are maintained by the script, fixed order: Tags → Status → Created → Sealed.
     The `- **Tags**: …` line is inserted at the top by new --tags; omitted when there are no tags
     (category goes to the ledger and history only, never into this document).
     The `- **Sealed**: …` line is appended on close. -->

## Background

- 用户 2026-12-21 原话：「新建一个任务。这个任务是要做两个 Agent 的适配：一个是 Gemini，一个是 反重力。需要把我们的规则和 skill 同步到这两个 Agent 上。你建好任务并接了之后，把需求写进去去做调研，一个一个来。先做反重力吧，看看它的文件都放在哪儿，怎么做比较合理，到底是用 hooks 还是用什么方式。」
- 目标：为 rulemux 增加 **Gemini** 与 **反重力（Google Antigravity）** 两个 agent 适配器，把规则与 skill 同步到这两个 agent。
- 顺序：先调研并做反重力，再做 Gemini。本轮只做调研与结论汇报，未获代码/正式文档写入授权。

## To Do

- [ ] 反重力：确认方案后回写 `docs/design/external/`（待确认文档落点）并实现适配器（registry / frontmatter / hooks style / skills）
- [ ] 反重力：真机 canary（`.agents/rules/*.md` 带 `trigger: always_on` 是否被加载、skills 是否加载、全局 SessionStart hook 是否触发）
- [ ] Gemini：调研规则目录 / skills 目录 / hooks 落点与协议
- [ ] Gemini：实现适配器 + canary
- [ ] 随实现同步更新 README / docs/design/external / features 等文档

## Next

- 等用户确认反重力方案：**Tier-1 目录同步**（rules：`<ws>/.agents/rules` + `~/.gemini/config/rules`；skills：`<ws>/.agents/skills` + `~/.gemini/config/skills`）+ 全局 SessionStart hook（`~/.gemini/config/hooks.json`，新增 `antigravity` style，独立命名空间 `rulemux`）；确认后落 `internal/agents/registry.go`、`internal/hooks/install.go`、`internal/engine/sync.go`、`internal/cmd/flags.go`。

## Process

### 反重力（Google Antigravity）调研结论（2026-12-21）

来源：官方文档 `antigravity.google/docs/{customization-discovery,rules,skills,hooks,cli/gcli-migration}.md`（2026-12-21 抓取）+ 本机已安装 2.42.0 的内置文档 `~/.gemini/antigravity/builtin/skills/agy-customizations/docs/*.md` + 本机目录实测（`~/.gemini/config/`、`~/.gemini/antigravity/`）。

**产品面**：Antigravity 分 App / CLI（`agy`）/ IDE，共享同一套 customization 根：工作区 `.agents/`、全局 `~/.gemini/config/`。本机有 `~/.gemini/config/` 与 `~/.gemini/antigravity/`（app_data_dir），language_server 2.42.0 在跑；`agy` 不在 PATH。

**Rules（原生目录，Tier-1 可行）**：

| 项 | 结论 |
|---|---|
| 工作区规则 | `<ws>/.agents/rules/*.md`（只扫一层；子目录需 `rules.json` 注册）；另有 `<dir>/AGENTS.md`、`<dir>/GEMINI.md`、`<dir>/.agents/AGENTS.md|GEMINI.md`；legacy `.agent/rules` 也认 |
| 全局规则 | `~/.gemini/config/rules/*.md`（modular）；`~/.gemini/config/AGENTS.md|GEMINI.md`、`~/.gemini/AGENTS.md|GEMINI.md`（无需 frontmatter） |
| frontmatter | `rules/*.md` 每个文件**必须**有 YAML frontmatter 且 `trigger` 为 `always_on` / `model_decision` / `glob` / `manual`；缺失或非法（含 camelCase `alwaysOn`）**静默丢弃** → 不能复用 rulemux 现有 `alwaysApply: true` 头，需前置 `trigger: always_on`（`description` 推荐） |
| 热重载 | 规则每轮前重读，新/改文件下一条消息生效 → `SessionHint=false`（与 CodeBuddy 差一拍不同） |
| 限制 | 单文件 24,000 字节截断；global + always_on 规则共享 20,000 token 预算，超出降级为路径指针 |

**Skills**：

| 项 | 结论 |
|---|---|
| 工作区 | `<ws>/.agents/skills/<name>/SKILL.md`（只扫一层，沿父目录到 repo root 也读） |
| 全局 | `~/.gemini/config/skills/<name>/SKILL.md`（App / CLI / IDE 共享，优先级高于 `~/.agents/skills`）；CLI 额外读 `~/.gemini/antigravity-cli/skills` 与 `~/.gemini/skills`（CLI-only，最高优先级，App 不读）；IDE legacy `~/.gemini/antigravity/skills` |
| frontmatter | `description` 必填；`name` 可选（缺省取目录名，推荐小写连字符）；`disable-slash-command` 可选；未知字段预期忽略（待 canary） |
| 目录前缀 | `__rulemux__<skill-name>/` 直接落顶层，符合一层扫描；`name` 取自 frontmatter，目录名前缀预期不影响发现（待 canary） |
| 生效时机 | App 每轮重读；CLI 新增/改动 skills 需 `/skills reload` 或新会话（现有 skill 变化不触发 hint 的设计不变） |

**Hooks（只作同步触发器，不作规则投递通道）**：

| 项 | 结论 |
|---|---|
| 落点 | 全局 `~/.gemini/config/hooks.json`；工作区 `.agents/hooks.json`（Restricted Mode 未信任时被 block，不选）；插件自带 `hooks.json` |
| schema | 顶层是「hook 名 → 事件配置」map（不是 Claude 的 `hooks` 嵌套）；`SessionStart` / `PreInvocation` / `PostInvocation` / `Stop` 为扁平 handler 数组 `{type:"command", command, timeout}`；只有 `PreToolUse`/`PostToolUse` 用 `{matcher, hooks:[...]}` 分组 |
| 输入 | stdin camelCase，含 `cwd`、`workspacePaths`、`conversationId`、`transcriptPath`、`hookEventName`；**hook 进程 cwd = hooks.json 所在目录**，必须用载荷 `cwd` / `workspacePaths` 定位工作区（`internal/cmd/flags.go:75` 的 `hookWorkspace` 已读 `cwd`，可补 `workspacePaths` 兜底） |
| 输出 | `SessionStart` 输出 `{"injectSteps":[{"systemMessage":{"systemMessage":"..."}}]}`；未知顶层键（如 `hookSpecificOutput`/`additionalContext`）会 protojson 解析失败并 fail open；无变化时建议输出 `{}`（空 stdout 是否算无效 JSON 待 canary） |
| 执行 | `command` 经 `sh -c`（Windows `cmd /c`），默认 timeout 30s，失败 fail open |
| 注入事件 | `PreInvocation` 每次模型调用前可注入，但原生 rules 目录已满足，**不需要**用 hook 注入规则 |

**建议方案**：走 **Tier-1 目录同步，不走 hook 注入**；hook 仅沿用现有模式装在 `~/.gemini/config/hooks.json`（独立命名空间 `rulemux`，`SessionStart` 调 `rulemux sync --hook --agent antigravity`）。需要的改动点：registry 新增 `antigravity` 条目（Aliases 可含 `antigravity-cli` / `agy`；`RulesDir=".agents/rules"`；`UserRulesDirs=["~/.gemini/config/rules"]`；`SkillsDir=".agents/skills"`；`UserSkillsDirs=["~/.gemini/config/skills"]`；`HookFile="~/.gemini/config/hooks.json"`；`HookAbs=true`；`Style="antigravity"`；`SessionHint=false`；`Verified` 待 canary）；`engine.Sync` 支持按 agent 前置 `trigger: always_on` frontmatter（不能复用 `AutoApplyFrontmatter`）；`hooks` 增加 `antigravity` style 的安装/检查/刷新/卸载；`sync --hook` 对 Antigravity 无变化时输出 `{}`；`hookWorkspace` 补 `workspacePaths`。

**与 Gemini CLI 的关系**：Antigravity CLI 基于 Gemini CLI，兼容 `GEMINI.md` / `~/.gemini/GEMINI.md` / `~/.gemini/skills` 等旧路径（`docs/cli/gcli-migration`），但两者是独立适配对象，Gemini 待单独调研。

## Conclusion

- 反重力调研完成（官方文档 + 本机 2.42.0 内置文档 + 目录实测）；结论：规则/skills 走原生目录同步（Tier-1），不使用 hook 注入，仅用全局 SessionStart hook 触发 sync。尚未改代码、尚未写正式文档；Gemini 未开始。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id 20261221-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill --note "...". -->
- 2026-12-21 15:03:21 · new · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · created and claimed
- 2026-12-21 15:05:57 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 反重力调研完成：规则走 .agents/rules + ~/.gemini/config/rules（须 frontmatter trigger: always_on），skills 走 .agents/skills + ~/.gemini/config/skills，hook 仅用 ~/.gemini/config/hooks.json SessionStart 触发 sync（Tier-1，非注入）；结论已写入过程文档，待确认方案
