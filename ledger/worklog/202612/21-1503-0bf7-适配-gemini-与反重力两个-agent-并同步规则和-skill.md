# 20261221-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill: 适配 Gemini 与反重力两个 Agent 并同步规则和 skill

- **Tags**: 适配, Gemini, 反重力, 规则同步, 技能同步
- **Status**: doing · 2026-12-21 15:14:40 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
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
- [x] Gemini：调研规则目录 / skills 目录 / hooks 落点与协议（2026-12-21 完成）
- [ ] Gemini：实现适配器 + canary（待确认：Tier-2 注入 + skills 目录）
- [ ] 决定 Gemini 与反重力是否共用 skills 目录（`.agents/skills` 工作区可共用；全局需处理 union 或各用原生目录）
- [ ] 随实现同步更新 README / docs/design/external / features 等文档

## Next

- 等用户确认最终形态：**两个独立 adapter**——① `antigravity`：Tier-1 目录同步（rules `<ws>/.agents/rules` + `~/.gemini/config/rules`，frontmatter `trigger: always_on`；skills `<ws>/.agents/skills` + `~/.gemini/config/skills`）+ `~/.gemini/config/hooks.json` SessionStart 触发 sync；② `gemini`：Tier-2 注入（Gemini CLI 无 rules 目录，SessionStart hook 注入规则）+ skills 目录；两者 hook 文件/schema 不同，不能共用一个 hook 配置。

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

### Gemini CLI 调研结论（2026-12-21）

来源：Gemini CLI 官方文档 `google-gemini/gemini-cli@main` 的 `docs/cli/gemini-md.md`、`docs/cli/skills.md`、`docs/hooks/index.md`、`docs/hooks/reference.md`（2026-12-21 经 GitHub raw 抓取）+ `geminicli.com/docs/reference/configuration/` + npm `@google/gemini-cli@0.73.0`。注：Gemini CLI 仍在独立维护（npm 有 0.73.0）；Antigravity CLI 是其演化/继任者，首次启动可迁移 Gemini CLI 配置（`antigravity.google/docs/cli/gcli-migration`）。

**Rules（无规则目录，只有单文件 GEMINI.md）**：

| 项 | 结论 |
|---|---|
| 上下文文件 | 默认文件名 `GEMINI.md`；全局 `~/.gemini/GEMINI.md`；工作区及父目录 `GEMINI.md`；工具访问子目录时 JIT 扫描该目录及祖先的 `GEMINI.md`；所有内容拼接后每轮随 prompt 发送 |
| 自定义文件名 | `settings.json` 的 `context.fileName` 可改为文件名列表（如 `["AGENTS.md","CONTEXT.md","GEMINI.md"]`）；**默认不读 `AGENTS.md`**，是文件名列表不是 glob |
| 模块化 | `GEMINI.md` 内支持 `@file.md` import（相对/绝对路径）；`/memory reload` 重新扫描 |
| rules 目录 | ❌ 无 `.gemini/rules` / `.agents/rules` 之类目录机制（官方文档无此能力）→ 按 rulemux 分类是 **Tier-2**（无目录，走注入）；不能把用户 `GEMINI.md` 当投递目标（红线：不碰用户源文件） |

**Skills（有原生目录）**：

| 项 | 结论 |
|---|---|
| 工作区 | `.gemini/skills/<name>/SKILL.md` 或别名 `.agents/skills/<name>/SKILL.md`（同层内 `.agents/skills` 优先于 `.gemini/skills`） |
| 用户级 | `~/.gemini/skills/<name>/SKILL.md` 或别名 `~/.agents/skills/<name>/SKILL.md` |
| 生效时机 | 会话开始扫描发现；`/skills reload` 可刷新；`/skills list` 查看 |

**Hooks（与反重力不同文件、不同 schema）**：

| 项 | 结论 |
|---|---|
| 落点 | 项目 `.gemini/settings.json` > 用户 `~/.gemini/settings.json` > 系统 `/etc/gemini-cli/settings.json` > 扩展；键为 `hooks` |
| schema | 每个事件是「分组」数组：`{"SessionStart":[{"matcher":"","hooks":[{"name":"...","type":"command","command":"...","timeout":60000}]}]}`（与 Claude 嵌套形态相同，但 `timeout` 单位是**毫秒**，默认 60000） |
| 事件 | SessionStart / SessionEnd / BeforeAgent / AfterAgent / BeforeModel / AfterModel / BeforeToolSelection / BeforeTool / AfterTool / PreCompress / Notification |
| SessionStart 输出 | `hookSpecificOutput.additionalContext`（注入上下文）+ `systemMessage`（展示给用户）→ 与现有 `ProtocolSessionStartAdditionalContext` 同协议；stdout 必须严格 JSON，混杂普通文本会解析失败 |
| 输入/环境 | stdin 含 `session_id` / `transcript_path` / `cwd` / `hook_event_name`；环境变量 `GEMINI_PROJECT_DIR` / `GEMINI_CWD` / `GEMINI_SESSION_ID` |
| 注入能力 | ✅ SessionStart 可 `additionalContext` 注入规则正文 → Gemini 的规则适配走现有 Tier-2 `inject` 路线可行 |

### 口径澄清（2026-12-21）

- 「Gemini」指 **Gemini CLI**（`gemini`，npm `@google/gemini-cli@0.73.0`），是能读项目规则/技能/跑 hooks 的本地编程 agent；Gemini 聊天 App 不读仓库文件、无 skills/hooks，无法适配；Gemini Code Assist（IDE 插件）只读 `GEMINI.md`，无 CLI 那套 skills/hooks（未深挖，若指的是它需另查）。
- 反重力 = Google Antigravity（App / CLI `agy` / IDE），是另一套 customization 体系（`.agents/` + `~/.gemini/config/`）。

### 规划草案（待用户确认，2026-12-21）

**写入物与复用**：

| 写入物 | Gemini CLI | 反重力 | 复用 |
|---|---|---|---|
| 工作区 skills | `.agents/skills/__rulemux__<name>/` | 同左 | ✅ 一份共用（都不写 `.gemini/skills`） |
| 用户级 skills | `~/.agents/skills/`（App+CLI 也读）或 `~/.gemini/skills/` | App/CLI：`~/.agents/skills/`；IDE：只读 `~/.gemini/config/skills/` | ⚠️ 用 `~/.agents/skills/` 可覆盖 Gemini CLI + 反重力 App/CLI，反重力 IDE 不读；若必须覆盖 IDE，则反重力写 `~/.gemini/config/skills/`，Gemini 写 `~/.gemini/skills/`（两份，但同名按优先级去重） |
| 规则 | ❌ 无 rules 目录，只能 SessionStart hook 注入 `hookSpecificOutput.additionalContext`；不写 `GEMINI.md` | `.agents/rules/*.md`（workspace）+ `~/.gemini/config/rules/*.md`（global），frontmatter `trigger: always_on`；不写 `GEMINI.md`/`AGENTS.md` | ❌ 规则内容源同一份，但投递机制完全不同 |
| Hooks | `~/.gemini/settings.json` → `hooks.SessionStart`（嵌套，ms）；同时负责 skills 同步 + 规则注入（需 JSON additionalContext 包装） | `~/.gemini/config/hooks.json` → 命名 map `"rulemux"` 下 `SessionStart` 扁平数组（秒）；只负责触发 sync，输出 `{}` | ❌ 文件/schema/协议均不复用 |
| 内容源（规则/skill 文本） | 同一份 config 源 | 同一份 config 源 | ✅ 完全复用（Antigravity frontmatter 由 rulemux 生成，不改源） |

**防重复加载规则**：
- 反重力规则只落 `.agents/rules` + `~/.gemini/config/rules`，绝不写 `GEMINI.md` / `AGENTS.md` / `~/.gemini/GEMINI.md`（反重力会把它们和 rules 目录内容累加，会造成双份）。
- Gemini CLI 规则只走 SessionStart 注入，不落 `GEMINI.md`（避免与注入重复）。
- skills 工作区只写 `.agents/skills`；用户级按上面选择只写一个目录，不写第二份镜像（Gemini 同层 `.agents/skills` 优先于 `.gemini/skills`，但两份都放仍会占位/冲突）。
- hooks 各自只装一处，Gemini 不读 `~/.gemini/config/hooks.json`，反重力不读 `~/.gemini/settings.json` 的 hooks，天然不重叠。

**实现拆分**：新增 `antigravity`（Tier-1，frontmatter `trigger: always_on`，新 hook style）与 `gemini`（Tier-2 注入，skills 目录，settings.json hook style，inject 增加 Gemini JSON additionalContext 包装并解决 hook 里取 workspace / 同时 sync skills）；skills 共享需确认 `SharingSkillsDir` / `SharingUserDirs` 的并集逻辑。

### 两者能否合并成一个 adapter（覆盖度对比）

| 维度 | Gemini CLI | 反重力 Antigravity | 是否共享 |
|---|---|---|---|
| 工作区规则 | `GEMINI.md` 单文件（可按父目录层级）；无 `rules/` 目录 | `.agents/rules/*.md`（需 `trigger: always_on` frontmatter）**+** `GEMINI.md` / `AGENTS.md` | ❌ 仅 `GEMINI.md` 重合；反重力的规则目录 Gemini 不读 |
| 全局规则 | `~/.gemini/GEMINI.md` | `~/.gemini/GEMINI.md`、`~/.gemini/config/GEMINI.md`、`~/.gemini/config/rules/*.md` | ❌ 反重力多一套 `config/`，Gemini 完全不读 `~/.gemini/config/` |
| 工作区 skills | `.gemini/skills/` 或 `.agents/skills/`（别名，`.agents` 优先） | `.agents/skills/`（旧 `.gemini/skills` 不再读，要求迁到 `.agents/skills`） | ✅ **可共用 `.agents/skills/`** |
| 用户级 skills | `~/.gemini/skills/` 或 `~/.agents/skills/` | `~/.gemini/config/skills/`（App+CLI+IDE，优先）、`~/.agents/skills/`（App+CLI）、CLI 另读 `~/.gemini/skills/`（App 不读） | ✅ 可共用 `~/.agents/skills/`（但低于 config/skills 优先级）；`~/.gemini/skills` 只有 CLI 共享 |
| Hooks 文件 | `~/.gemini/settings.json`（`hooks` 键） | `~/.gemini/config/hooks.json`（顶层命名 map） | ❌ 不同文件、不同 schema、timeout 单位不同、输出协议不同（`additionalContext` vs `injectSteps`） |
| 规则投递方式 | 无目录 ⇒ Tier-2 注入 | 原生目录 ⇒ Tier-1 实时文件（每轮重读） | ❌ 架构路径不同 |

**结论**：**不能合并成一个 adapter**，建议做两个独立注册项：

1. `antigravity`：Tier-1（rules/skills 目录同步；frontmatter 改为 `trigger: always_on`；hook 装 `~/.gemini/config/hooks.json`，新增 `antigravity` style）。
2. `gemini`：Tier-2（无 rules 目录；SessionStart hook 装 `~/.gemini/settings.json` 注入规则，复用 SessionStart additionalContext 协议；skills 走真实目录拷贝）。注意 Tier-2 + skills 的现有模式（dsh）依赖插件另行 `sync`；Gemini 需要在 SessionStart 钩子中同时完成 skills 同步与规则注入（或一条组合命令），待实现时定。
3. skills 可共享工作区 `.agents/skills`（`SharingSkillsDir` 已支持同值并集）；用户级若共用 `~/.agents/skills`，`SharingUserDirs` 只比较 rules+skills 两个数组完全相等，而两者 UserRulesDirs 不同 ⇒ 要么调整 union 判定，要么各自用原生用户目录（反重力 `~/.gemini/config/skills`、Gemini `~/.gemini/skills`，其中后者也被反重力 CLI 读、App 不读）。推荐先按「工作区共享 `.agents/skills`、用户级各用原生目录」或实现前再定。

## Conclusion

- 反重力与 Gemini 调研均完成：反重力规则/skills 有原生目录（Tier-1，`trigger: always_on` frontmatter，每轮重读），Gemini CLI 无规则目录（Tier-2 注入，skills 有目录）；两者只有 `GEMINI.md` 与 skills 目录部分重合，hooks 文件/协议完全不同，**不能合成一个 adapter**，应保持两个注册项；skills 工作区可共用 `.agents/skills`。尚未改代码、尚未写正式文档。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id 20261221-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill --note "...". -->
- 2026-12-21 15:03:21 · new · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · created and claimed
- 2026-12-21 15:05:57 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 反重力调研完成：规则走 .agents/rules + ~/.gemini/config/rules（须 frontmatter trigger: always_on），skills 走 .agents/skills + ~/.gemini/config/skills，hook 仅用 ~/.gemini/config/hooks.json SessionStart 触发 sync（Tier-1，非注入）；结论已写入过程文档，待确认方案
- 2026-12-21 15:10:32 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · Gemini CLI 调研完成：无 rules 目录（只有 GEMINI.md，Tier-2 注入），skills 支持 .gemini/skills 与 .agents/skills、~/.gemini/skills 与 ~/.agents/skills，hooks 在 ~/.gemini/settings.json（嵌套 schema、timeout 毫秒、additionalContext），与反重力 hooks 文件/协议不同；结论：不能合并成一个 adapter，两个独立注册项，工作区 skills 可共用 .agents/skills
- 2026-12-21 15:14:40 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 补齐口径与规划：Gemini 指 Gemini CLI（App 无规则/技能/hook 机制）；规划拆成 antigravity(Tier-1 rules/skills) + gemini(Tier-2 注入+skills)，skills 工作区共用 .agents/skills，用户级 ~/.agents/skills 可共用但反重力 IDE 不读需取舍，规则/hooks 不可复用且明确避免写 GEMINI.md 造成双份加载
