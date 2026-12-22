# 20261221-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill: 适配 Gemini 与反重力两个 Agent 并同步规则和 skill

- **Tags**: 适配, Gemini, 反重力, 规则同步, 技能同步
- **Status**: doing · 2026-12-22 08:14:33 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6
- **Created**: 2026-12-21 15:03:21 · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6

<!-- Header lines are maintained by the script, fixed order: Tags → Status → Created → Sealed.
     The `- **Tags**: …` line is inserted at the top by new --tags; omitted when there are no tags
     (category goes to the ledger and history only, never into this document).
     The `- **Sealed**: …` line is appended on close. -->

## Background

- 用户 2026-12-21 原话：「新建一个任务。这个任务是要做两个 Agent 的适配：一个是 Gemini，一个是 反重力。需要把我们的规则和 skill 同步到这两个 Agent 上。你建好任务并接了之后，把需求写进去去做调研，一个一个来。先做反重力吧，看看它的文件都放在哪儿，怎么做比较合理，到底是用 hooks 还是用什么方式。」
- 目标：为 rulemux 增加 **Gemini（Gemini CLI）** 与 **反重力（Google Antigravity）** 两个 agent 适配器，把规则与 skill 同步到这两个 agent，并装上 hook 自动同步/注入。
- 顺序要求：用户明确说「一个一个来」「先做反重力」。后续实现应先做 `antigravity`，再做 `gemini`。
- 当前阶段（2026-12-22）：**完成调研与方案讨论，4 项决策已拍板，范围收窄为只做 antigravity**；尚未改任何代码、尚未写正式文档。
- 用户 2026-12-22 追加决策：「Gemini 这次不用去支持了，我们就去做 anti gravity 就行了」⇒ **gemini 适配器整块从本任务移除**；原「先 antigravity 后 gemini」的双适配器计划作废，只实现 `antigravity`。gemini 的调研结论保留在 Process/Conclusion 供将来参考，但不再写实现、不再做 gemini 的 hook/注入/canary。本机核实：`agy` / `antigravity` 均不在 PATH，只有 `~/.gemini/antigravity/`（hub/language_server 2.42.0）与 `~/.gemini/config/`。
- 术语口径（用户已追问确认）：
  - 「反重力」= Google Antigravity，一套产品含 App（Electron/桌面）、CLI（可执行文件 `agy`）、IDE（独立 IDE 及 IDE 插件）。三者共享一套 customization 体系：工作区 `.agents/` + 全局 `~/.gemini/config/`。
  - 「Gemini」在本任务里指 **Gemini CLI**（终端命令 `gemini`，npm `@google/gemini-cli@0.73.0`）——Google 这边唯一同时具备项目规则、skills、hooks 的本地编程 agent。
  - Gemini 聊天 App（网页/手机/桌面聊天）：不读仓库文件，没有规则/skill/hook 机制，无法适配。
  - Gemini Code Assist（IDE 插件）：只读 `GEMINI.md` 规则，没有 CLI 那套 skills/hooks（本次未深挖；如果用户指的是它，需要另外核实）。
  - Antigravity CLI 基于/继任 Gemini CLI，可迁移 Gemini CLI 的旧配置（`GEMINI.md`、`~/.gemini/GEMINI.md`、`~/.gemini/skills` 等部分路径兼容），但两者仍是独立客户端，目录、hook 文件、hook schema 都不同。
- 用户 2026-12-21 追问并已答复过的重点问题（新会话接手可先看这里）：
  1. 反重力和 Gemini 是否认同一个文件夹？——**只部分重合，不能只照 Gemini 做一份覆盖两边**。
  2. 哪些内容可在两边复用？——**skill 内容源、工作区 `.agents/skills` 可完全复用；规则文件不可复用（投递机制不同）；hooks 不可复用（文件/schema/协议不同）**。
  3. 「用户级 skill 现在支持吗？」——**支持**，见 Process「rulemux 现有能力」。
  4. 「Gemini CLI 不支持规则文件吗？Gemini 的规则文件怎么定义？」——**支持规则文件，但不支持规则目录**：规则只能写在单个 `GEMINI.md`（按目录层级）里；没有 `.agents/rules/*.md` 那种多文件目录机制。
  5. 「重复加载怎么办？」——必须保证每个 agent 的每类内容只走一条投递通道，禁止把同一份规则/skill 同时写进多个该 agent 会读的位置（详见 Process「防重复加载规矩」）。

## To Do

**先决决策（2026-12-22 已全部拍板 / 作废）**

- [x] 决策 1：**用户级 skills 落点 → 方案 B（各用原生目录）**。本任务范围收窄后只剩 antigravity 一家：用户级写 `~/.gemini/config/skills/`（覆盖 App/CLI/IDE 三端），工作区写 `.agents/skills/`。`SharingUserDirs` **不用改**（没有第二家共享用户级目录，并集防互删问题不存在）。两份副本/CLI 看到双份的代价随 gemini 移除而消失。
  - 已否决：方案 A（共用 `~/.agents/skills/`，IDE 读不到 + 要改 `SharingUserDirs`）；方案 C（只做工作区，损失用户级能力）。
- [x] 决策 2：**覆盖反重力 IDE → 是**。方案 B 写的 `~/.gemini/config/skills/` 正是 IDE 唯一认的用户级路径，天然覆盖；本机无 `agy`/`antigravity` 可执行文件，IDE 端只做路径级坐实，真机装载待用户自验。
- [x] 决策 3：**授权写正式外部事实文档 → 已授权**。回写 `docs/design/external/agent-rules-dirs.md` 与 `skill-ecosystem.md`，只写 Antigravity 一节（gemini 已砍，不写它的节），标适用版本 Antigravity language_server 2.42.0；跟实现同一提交。
- [x] 决策 4：Gemini 的组合 hook 命令形态 / `SessionHint` → **作废**（gemini 从本任务移除，无需决定）。

**实现与验证（本任务只做 antigravity；gemini 已移除）**

- [x] `antigravity` 适配器实现（2026-12-22 完成，代码级）：
  - [x] registry 新增 `antigravity` 条目（Aliases `antigravity-cli` / `agy`；`internal/agents/registry.go`）
  - [x] 规则落盘 frontmatter 支持：`trigger: always_on`——`Agent.RuleFrontmatter` 新字段 + `agents.TriggerAlwaysOnFrontmatter` 常量，`engine.Sync` 第三参由 bool 改为 frontmatter 字符串，cmd 侧 `frontmatterFor(a)` 按 agent 选头（CodeBuddy 仍走 `AutoApplyFrontmatter`）
  - [x] skills 目录同步（工作区 `.agents/skills`；用户级 `~/.gemini/config/skills`，决策 1 方案 B）——填 `SkillsDir`/`UserSkillsDirs` 即可，沿用现有四类目录同步
  - [x] hooks 新增 `antigravity` style：`~/.gemini/config/hooks.json` 顶层命名 hook `"rulemux": {"SessionStart": [{type,command,timeout:30}]}`（顶层是「hook 名 → 事件配置」map，timeout 秒；初版误写成顶层 `SessionStart` 数组，真机日志证实解析失败后已修正）；install/refresh/inspect/uninstall 全实现，保留文件里其它命名 hook（如 Hindsight），并清理旧版误写的顶层 `SessionStart` 数组；同值幂等、自愈只改自家、卸载只删自家
  - [x] `hookWorkspace` 增加 `workspacePaths`（camelCase）兜底；确认 hook 进程 cwd 是 `~/.gemini/config` 不是工作区
  - [x] 并集逻辑：`SharingUserDirs` 不用改（gemini 移除后无第二家共享用户级目录，决策 1）——未动
  - [x] `SessionHint=false`、`HintProtocol=""`（规则每轮热重读，不需要提示）
  - [ ] **真机 canary（待用户在有 `agy` 的机器上实测）**：`.agents/rules/*.md` 带 `trigger: always_on` 是否被加载；skills 是否发现；全局 SessionStart hook 是否触发；重复加载检查；IDE 用户级 `~/.gemini/config/skills` 装载；无变化输出 `{}` 是否被接受；未知 frontmatter 字段是否忽略。**2026-12-22 用户拍板内部自用先行放行：`Verified=true`，安装/同步已可用；上述装载行为未坐实项仍在外部文档标 🔴**（`Supported()` / `parseAgents` 放行 `Verified=true`）。
- [x] 收尾检查与提交：`go build` / `go vet` / `go test` 全绿、`scripts/smoke.sh` ALL PASSED；`go fmt` 已跑；koc-codelint 只剩 golangci-lint v2 无配置文件的既存工具环境报错（非本次代码问题）；Antigravity 外部事实已回写 `docs/design/external/agent-rules-dirs.md` §八、`skill-ecosystem.md` §六（标 2.42.0 / 装载项 🔴 待实测）。`README.md` / `README.zh-CN.md` 已补 antigravity 状态行（放行、装载 🔴 待实测）；`agent-onboarding.md` 未改（通用清单，无逐 agent 行）。新增单测：engine 自定义 frontmatter、hooks antigravity 安装/保留/自愈/卸载、cmd workspacePaths + frontmatterFor、registry 字段。
- [x] ~~`gemini` 适配器实现~~ —— **2026-12-22 用户决定本任务不做 gemini，整块作废**（调研结论保留，不再写代码/hook/注入/canary）。
- [x] 放行后收尾（2026-12-22）：删除实测后门 `RULEMUX_EXPERIMENTAL_AGENTS` / `agents.CanaryAllowed`，init/sync/inject 门禁恢复只看 `Verified`，`antigravity.Verified=true`；`go build ./...` / `go vet ./...` / `go test ./...` / `scripts/smoke.sh` 全绿；CLI 按 v0.5.6 打 tag 发流水线。未改 CLI 获取/版本判定逻辑，故不发 dsh 插件版本。

**建议 registry 字段（调研结论，非最终定稿）**

| Agent | Tier | RulesDir | UserRulesDirs | SkillsDir | UserSkillsDirs | HookFile / Style | 其他 |
|---|---|---|---|---|---|---|---|
| `antigravity`（本任务实现） | Tier1 | `.agents/rules` | `~/.gemini/config/rules` | `.agents/skills` | `~/.gemini/config/skills`（决策 1 = B） | `~/.gemini/config/hooks.json`，`HookAbs=true`，新 `Style="antigravity"` | frontmatter 需 `trigger: always_on`（不能只用现有 bool 头）；`SessionHint=false`；`Verified=true`（2026-12-22 放行，装载 canary 待用户实测） |
| ~~`gemini`~~ | — | — | — | — | — | — | 2026-12-22 决定本任务不做，整块作废；原调研结论见 Process/Conclusion |

## Next

1. **先读源码与文档再动手**（项目硬约束，且新会话需要恢复上下文）：
   - 读本 worklog 全文（重点：Process 的调研结论、复用矩阵、防重复加载规矩、实现注意点）。
   - 读 [`docs/design/external/agent-rules-dirs.md`](docs/design/external/agent-rules-dirs.md)、[`docs/design/external/skill-ecosystem.md`](docs/design/external/skill-ecosystem.md)、[`docs/design/features/agent-onboarding.md`](docs/design/features/agent-onboarding.md)、[`docs/design/features/verification.md`](docs/design/features/verification.md)。
   - 读源码：
     - `internal/agents/registry.go`：Agent 字段、现有 agent 条目、`SharingSkillsDir` / `SharingUserDirs` 并集规则。
     - `internal/engine/sync.go`：`AutoApplyFrontmatter`（当前只有 `alwaysApply: true` 一种头）、`Sync` 签名（bool `autoApplyFrontmatter`）——Antigravity 需要按 agent 选择不同 frontmatter，不能只加布尔头。
     - `internal/cmd/sync.go`：四类目录同步（工作区/用户级 × rules/skills）、用户级目录全局去重、并集计算（`unionUserIDs` 等）。
     - `internal/cmd/inject.go`：当前只输出纯文本，不读 hook stdin；Gemini 需要 JSON 包装 + hook 载荷/环境变量取工作区。
     - `internal/cmd/flags.go`：`hookWorkspace` 已读载荷 `cwd`（约 L75-L102），可补 `workspacePaths`。
     - `internal/hooks/install.go`：现有 style（claude / trae / json / codex / external）的安装、检查、刷新、卸载逻辑；新增 `antigravity` style 与 Gemini 的 settings.json 嵌套 hook 形态。
2. **决策已全部拍板（2026-12-22）**，无需再问：决策 1=B（用户级 `~/.gemini/config/skills/`）、决策 2=覆盖 IDE、决策 3=授权写 `docs/design/external/`、决策 4=作废（gemini 移除）。
3. ~~实现 `antigravity`~~ —— **2026-12-22 已完成代码级实现**（registry / frontmatter / skills / hooks style / workspacePaths / 单测 / 外部文档回写全绿，见 To Do 已勾项）。
4. ~~实现 `gemini`~~ —— 已从本任务移除，不做。
5. **收尾检查（代码级已做）**：核对每类内容只有一条投递通道；未写任何 `GEMINI.md` / `AGENTS.md` / `~/.gemini/GEMINI.md`；hooks 只装一处。
6. **下一步（已正式放行，待用户真机实测）**：2026-12-22 用户拍板「不搞后门，直接放行，我去实测」⇒ 已删除 `RULEMUX_EXPERIMENTAL_AGENTS` / `agents.CanaryAllowed`，`antigravity.Verified=true`，init/sync/inject 恢复只看 `Verified`。2026-12-22 临时 HOME 落盘链路已坐实：`init --agent antigravity` 写出顶层 `SessionStart` 扁平数组（timeout 30）；`sync --hook --agent antigravity` 写出 `.agents/rules/__rulemux__README.md` 且头部 `trigger: always_on`。
   - **真机 canary 步骤（在有 Antigravity App/CLI/IDE 的机器上）**：① `rulemux init --agent antigravity`（装 hook）；② 配一条 `[[source]] agents=["antigravity"]`，跑 `rulemux sync --hook --agent antigravity`；③ 开全新会话按 `docs/design/features/verification.md` 验证 7 项：规则 `trigger: always_on` 装载、暗号进上下文、skills 发现（含 IDE 用户级 `~/.gemini/config/skills`）、SessionStart hook 触发、无变化输出 `{}` 被接受、未知 frontmatter 字段忽略、重复加载检查；④ 有问题回写本 worklog 并修；坐实后把 §八 / §六 的 🔴 销掉。

## Process

### 一、口径澄清与用户已问问题（2026-12-21/22）

**1）Gemini 不是一个 App，还是只有 CLI？**
Google 这边有几个不同东西，不能混为一谈：

| 名字 | 是什么 | 是否有项目规则/skill/hook |
|---|---|---|
| Gemini App（网页/手机/桌面聊天） | 面向普通用户的聊天助手 | 不读仓库文件；没有规则/skill/hook，无法适配 |
| Gemini CLI（`gemini`） | 终端编程 agent，npm `@google/gemini-cli` | ✅ `GEMINI.md` 规则、skills、hooks 全都有 |
| Gemini Code Assist | IDE 插件（VS Code/JetBrains/Android Studio 等） | 只读 `GEMINI.md` 规则；没有 CLI 那套 skills/hooks（本次未深挖，若有需要另查） |
| 反重力 Antigravity | 独立的 App / CLI（`agy`）/ IDE 产品线 | ✅ `.agents/` + `~/.gemini/config/` 全套 |

本任务说的「Gemini」适配对象 = **Gemini CLI**；「反重力」= **Google Antigravity**。Antigravity CLI 虽然基于 Gemini CLI、能兼容部分旧配置，但它不是 Gemini CLI 本身，hook 文件和配置结构都已不同。

**2）Gemini CLI 不支持规则文件吗？它怎么定义规则？**
- 它**支持规则文件**，但形式是**单个 `GEMINI.md` 上下文文件**（按目录层级），不是反重力那种「一个规则一个文件」的 `rules/*.md` 目录。
- 定义方式：
  - 默认文件名 `GEMINI.md`；全局 `~/.gemini/GEMINI.md`；工作区及其父目录下的 `GEMINI.md`；工具访问某个子目录时 JIT 扫描该目录及祖先的 `GEMINI.md`。
  - 所有找到的 `GEMINI.md` 内容拼接，每轮随 prompt 发给模型。
  - 可在 `settings.json` 里把 `context.fileName` 改成文件名列表（例如 `["AGENTS.md", "CONTEXT.md", "GEMINI.md"]`）；**默认不读 `AGENTS.md`**，而且它是文件名列表，不是通配符。
  - `GEMINI.md` 内可用 `@file.md` 语法 import 其他 Markdown；`/memory reload` 可重新扫描。
- 所以不能说「Gemini CLI 不支持规则」；准确说法是：**支持 `GEMINI.md` 单文件式规则，不支持多文件 rules 目录**。
- 对 rulemux 的影响：rulemux 的规则源是多文件，若把内容合并写进用户的 `GEMINI.md`，既会碰用户自己的文件（红线），又容易与注入重复；所以 Gemini 适配采用 **SessionStart hook 注入**（Tier-2），不在磁盘落规则文件。

**3）用户级 skill 现在支持吗？**
支持，现有代码已经具备，不是这次才要新造：
- `internal/agents/registry.go` 的 `Agent` 有 `UserSkillsDirs []string`（约 L64-L67）和 `UserRulesDirs []string`（约 L59-L63）。
- `internal/cmd/sync.go` 每个 agent 同步四类目录：工作区 rules / 工作区 skills / 用户级 rules / 用户级 skills（约 L212-L289）；用户级目录与工作区无关，跨工作区只同步一次（`syncRun.doneUser`）。
- 配置里 source 的 `scope = "user"` 表示用户级（`internal/config/config.go` 的 `ScopeUser`；`init.go` 注释 L95-L104 也说明了用户级落点）。
- 现有用户级 skills 使用者：codebuddy/workbuddy（双写 `~/.codebuddy/skills` + `~/.workbuddy/skills`）、trae（CN `~/.trae-cn/skills`）、dsh（`~/.dsh/skills`）。新增 Gemini / Antigravity 只需填 `UserSkillsDirs`。

**4）`.agents/skills` 是什么？**
它是 Agent Skills 的跨工具公共目录，不属于 Trae / CodeBuddy 这种带产品名的专属文件夹，但 Gemini CLI 和 Antigravity 都原生读它：
- 工作区级：Gemini CLI 支持 `.gemini/skills/` 与别名 `.agents/skills/`（同层 `.agents/skills` 优先）；Antigravity 工作区就认 `.agents/skills/`（旧的 `.gemini/skills` 已不读，官方迁移文档要求搬到 `.agents/skills/`）。
- 用户级：Gemini CLI 支持 `~/.gemini/skills/` 与别名 `~/.agents/skills/`；Antigravity App/CLI 读 `~/.gemini/config/skills/`（优先）和 `~/.agents/skills/`；**Antigravity IDE 只读 `.agents/skills`（工作区）和 `~/.gemini/config/skills`（全局），不读 `~/.agents/skills`**；Antigravity CLI 还额外读 `~/.gemini/skills/`（App/IDE 不读）。
- rulemux 只写 `__rulemux__<name>/` 前缀目录，不碰用户在公共目录里的其他内容。两个 agent 都声明 `SkillsDir=".agents/skills"` 时，现有 `SharingSkillsDir`（registry.go L397-L411）会按共享目录做并集，不会互删。
- 注意：dsh 也扫描 `.agents/skills`（rank 200，低于 `.dsh/skills` 的 100；见 registry.go 关于 dsh 的注释），所以写进 `.agents/skills` 的技能也会被 dsh 看到（低优先级）；目前 dsh 不写该目录，不会与 rulemux 托管文件冲突。这是公共目录的已知副作用。

### 二、反重力（Google Antigravity）调研结论（2026-12-21）

来源：官方文档 `antigravity.google/docs/{customization-discovery,rules,skills,hooks,cli/gcli-migration}.md`（2026-12-21 抓取）+ 本机已安装 2.42.0 的内置文档（`~/.gemini/antigravity/builtin/skills/agy-customizations/docs/{rules,hooks,skills,json_configs}.md`、`~/.gemini/antigravity/builtin/skills/antigravity_guide/references/{app,cli,ide}.md`）+ 本机目录实测（`~/.gemini/config/`、`~/.gemini/antigravity/`）。

**产品面**：Antigravity 分 App / CLI（`agy`）/ IDE，共享 customization 根：工作区 `.agents/`、全局 `~/.gemini/config/`。本机有 `~/.gemini/config/` 与 `~/.gemini/antigravity/`（app_data_dir），language_server 2.42.0 在跑；`agy` 不在 PATH（本机无法直接跑 CLI 会话 canary，需另找入口）。

**Rules（原生目录，Tier-1 可行）**：

| 项 | 结论 |
|---|---|
| 工作区规则 | `<ws>/.agents/rules/*.md`（只扫一层；更深的子目录需 `.agents/rules.json` 注册）；另有 `<dir>/AGENTS.md`、`<dir>/GEMINI.md`、`<dir>/.agents/AGENTS.md|GEMINI.md`；legacy `.agent/rules` 也认 |
| 全局规则 | `~/.gemini/config/rules/*.md`（modular）；`~/.gemini/config/AGENTS.md|GEMINI.md`、`~/.gemini/AGENTS.md|GEMINI.md`（无需 frontmatter，始终生效） |
| frontmatter | `rules/*.md` 每个文件**必须**有 YAML frontmatter 且 `trigger` 为 `always_on` / `model_decision` / `glob` / `manual`；缺失或非法（含 camelCase `alwaysOn`）会**静默丢弃**；推荐填 `description` → 不能复用 rulemux 现有 `alwaysApply: true` 头，需前置 `trigger: always_on`（全局 `~/.gemini/config/rules` 的 modular 规则同样要求） |
| 热重载 | 规则每轮对话前重读，新/改文件下一条消息生效（App/CLI）→ `SessionHint=false`，不需要「请开新会话」提示 |
| 限制 | 单文件 24,000 字节截断；global + always_on 规则共享 20,000 token 预算，超出降级为路径指针 |
| 重复加载 | 反重力把 rules 目录、`GEMINI.md`、`AGENTS.md`、全局 `~/.gemini/GEMINI.md` 等**累加**进上下文 → 绝不能同一份规则同时写两种渠道 |

**Skills**：

| 项 | 结论 |
|---|---|
| 工作区 | `<ws>/.agents/skills/<name>/SKILL.md`（只扫一层，沿父目录到 repo root 也读；旧 `.agent/skills` 兼容）；旧工作区 `.gemini/skills` 不读，迁移要求放 `.agents/skills` |
| 全局（App / CLI） | `~/.gemini/config/skills/<name>/SKILL.md`（优先）+ `~/.agents/skills/<name>/SKILL.md`（低优先） |
| 全局（IDE） | 只有 `~/.gemini/config/skills/<name>/SKILL.md`（+ legacy `~/.gemini/antigravity/skills/`）；**不读 `~/.agents/skills/`** |
| CLI 额外 | `~/.gemini/antigravity-cli/skills/` 与 `~/.gemini/skills/`（仅 CLI，最高优先级，App 不读） |
| frontmatter | `description` 必填；`name` 可选（缺省取目录名，推荐小写连字符）；`disable-slash-command` 可选；未知字段预期忽略（待 canary） |
| 目录前缀 | `__rulemux__<skill-name>/` 直接落顶层，符合一层扫描；`name` 取自 frontmatter，目录名前缀预期不影响发现（待 canary） |
| 生效时机 | App 每轮重读；CLI 新增/改动 skills 需 `/skills reload` 或新会话 |

**Hooks（只作同步触发器，不作规则投递通道）**：

| 项 | 结论 |
|---|---|
| 落点 | 全局 `~/.gemini/config/hooks.json`；工作区 `.agents/hooks.json`（Restricted Mode 未信任工作区时被 block，不选）；插件自带 `hooks.json`。注意：`~/.gemini/antigravity-cli/settings.json` 里的 hooks 不加载 |
| schema | 顶层是「hook 名 → 事件配置」map（不是 Claude 的 `hooks` 嵌套）；`SessionStart` / `PreInvocation` / `PostInvocation` / `Stop` 为扁平 handler 数组 `{type:"command", command, timeout}`；只有 `PreToolUse`/`PostToolUse` 用 `{matcher, hooks:[...]}` 分组 |
| 输入 | stdin camelCase，含 `cwd`、`workspacePaths`、`conversationId`、`transcriptPath`、`hookEventName`；**hook 进程 cwd = hooks.json 所在目录**，必须用载荷 `cwd` / `workspacePaths` 定位工作区（`internal/cmd/flags.go` 的 `hookWorkspace` 已读 `cwd`，可补 `workspacePaths` 兜底） |
| 输出 | `SessionStart` 输出 `{"injectSteps":[{"systemMessage":{"systemMessage":"..."}}]}`；未知顶层键（如 `hookSpecificOutput`/`additionalContext`）会 protojson 解析失败并 fail open；无变化时建议输出 `{}`（空 stdout 是否算无效 JSON 待 canary） |
| 执行 | `command` 经 `sh -c`（Windows `cmd /c`）；默认 timeout 30 秒；失败 fail open |
| 注入事件 | `PreInvocation` 每次模型调用前可注入；但原生 rules 目录已满足，**不需要**用 hook 注入规则 |

### 三、Gemini CLI 调研结论（2026-12-21）

来源：Gemini CLI 官方文档 `google-gemini/gemini-cli@main` 的 `docs/cli/gemini-md.md`、`docs/cli/skills.md`、`docs/hooks/index.md`、`docs/hooks/reference.md`、`docs/cli/tutorials/skills-getting-started.md`（2026-12-21 经 GitHub raw 抓取）+ `geminicli.com/docs/reference/configuration/` + npm `@google/gemini-cli@0.73.0`。注：Gemini CLI 仍在独立维护（npm 有 0.73.0）；Antigravity CLI 是其演化/继任者，首次启动可迁移 Gemini CLI 配置（`antigravity.google/docs/cli/gcli-migration`）。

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
| 名称规则 | 技能名称取自 `SKILL.md` frontmatter 的 `name:`，不看父目录名（官方 skills 入门文档明确说明）→ rulemux 的 `__rulemux__<name>/` 目录前缀安全（待 canary 复核） |
| 生效时机 | 会话开始扫描发现；`/skills reload` 可刷新；`/skills list` 查看 |

**Hooks（与反重力不同文件、不同 schema）**：

| 项 | 结论 |
|---|---|
| 落点 | 项目 `.gemini/settings.json` > 用户 `~/.gemini/settings.json` > 系统 `/etc/gemini-cli/settings.json` > 扩展；键为 `hooks`（项目级 hooks 有指纹信任机制） |
| schema | 每个事件是「分组」数组：`{"SessionStart":[{"matcher":"","hooks":[{"name":"...","type":"command","command":"...","timeout":60000}]}]}`（与 Claude 嵌套形态相同，但 `timeout` 单位是**毫秒**，默认 60000；`"*"` 或空 matcher 匹配全部） |
| 事件 | SessionStart / SessionEnd / BeforeAgent / AfterAgent / BeforeModel / AfterModel / BeforeToolSelection / BeforeTool / AfterTool / PreCompress / Notification |
| SessionStart 输出 | `hookSpecificOutput.additionalContext`（注入上下文）+ `systemMessage`（展示给用户）→ 与现有 `ProtocolSessionStartAdditionalContext` 同协议；stdout 必须严格 JSON，混杂普通文本会解析失败（解析失败时 CLI 默认 Allow 并把整段输出当 `systemMessage`） |
| 输入/环境 | stdin 含 `session_id` / `transcript_path` / `cwd` / `hook_event_name`；环境变量 `GEMINI_PROJECT_DIR` / `GEMINI_CWD` / `GEMINI_SESSION_ID` |
| 退出码 | 0 成功；2 系统阻断（stderr 当拒绝原因）；其他为警告但继续 |
| 注入能力 | ✅ SessionStart 可 `additionalContext` 注入规则正文 → Gemini 的规则适配走现有 Tier-2 `inject` 路线可行（但 `inject` 目前输出纯文本，需要包 JSON 协议） |

### 四、两者复用与不能复用（覆盖度对比）

| 维度 | Gemini CLI | 反重力 Antigravity | 是否共享 |
|---|---|---|---|
| 内容源（规则 / skill 文本） | 同一份 config 源 | 同一份 config 源 | ✅ 完全复用；Antigravity 的 frontmatter 由 rulemux 生成，不改源文件 |
| 工作区规则 | `GEMINI.md` 单文件（可按父目录层级）；无 `rules/` 目录 | `.agents/rules/*.md`（需 `trigger: always_on` frontmatter）**+** `GEMINI.md` / `AGENTS.md` | ❌ 仅 `GEMINI.md` 重合；反重力的规则目录 Gemini 不读，且 rulemux 不能接管用户的 `GEMINI.md` |
| 全局规则 | `~/.gemini/GEMINI.md` | `~/.gemini/GEMINI.md`、`~/.gemini/config/GEMINI.md`、`~/.gemini/config/rules/*.md` | ❌ 反重力多一套 `config/`，Gemini 完全不读 `~/.gemini/config/` |
| 工作区 skills | `.gemini/skills/` 或 `.agents/skills/`（别名，`.agents` 优先） | `.agents/skills/`（旧 `.gemini/skills` 不再读） | ✅ **可共用 `.agents/skills/`，一份落盘两边都读** |
| 用户级 skills | `~/.gemini/skills/` 或 `~/.agents/skills/` | App/CLI：`~/.gemini/config/skills/`（优先）+ `~/.agents/skills/`；IDE：只读 `~/.gemini/config/skills/`；CLI 另读 `~/.gemini/skills/` | ⚠️ 部分共享：`~/.agents/skills/` 覆盖 Gemini CLI + 反重力 App/CLI（不覆盖 IDE）；`~/.gemini/config/skills` 覆盖反重力全表面但 Gemini 不读；`~/.gemini/skills` 覆盖 Gemini CLI + 反重力 CLI（App/IDE 不读） |
| Hooks 文件 | `~/.gemini/settings.json`（`hooks` 键） | `~/.gemini/config/hooks.json`（顶层命名 map） | ❌ 不同文件、不同 schema、timeout 单位不同、输出协议不同（`additionalContext` vs `injectSteps`） |
| 规则投递方式 | 无目录 ⇒ Tier-2 注入 | 原生目录 ⇒ Tier-1 实时文件（每轮重读） | ❌ 架构路径不同 |
| Hook 触发 | Gemini 不读 `~/.gemini/config/hooks.json` | 反重力不读 `~/.gemini/settings.json` 的 hooks | 天然不重叠，各自只装一处 |

**结论：不能合并成一个 adapter**，建议做两个独立注册项：

1. `antigravity`：Tier-1（rules/skills 目录同步；frontmatter 改为 `trigger: always_on`；hook 装 `~/.gemini/config/hooks.json`，新增 `antigravity` style）。
2. `gemini`：Tier-2（无 rules 目录；SessionStart hook 装 `~/.gemini/settings.json` 注入规则，复用 SessionStart additionalContext 协议；skills 走真实目录拷贝）。注意 Tier-2 + skills 的现有模式（dsh）依赖插件另行 `sync`；Gemini 需要在 SessionStart 钩子中同时完成 skills 同步与规则注入（或一条组合命令），待实现时定。

### 五、防重复加载硬规矩

1. **反重力规则只走一条通道**：只写 `.agents/rules/`（工作区）+ `~/.gemini/config/rules/`（全局）。**绝不写** `GEMINI.md`、`AGENTS.md`、`.agents/AGENTS.md`、`.agents/GEMINI.md`、`~/.gemini/GEMINI.md`、`~/.gemini/config/GEMINI.md` —— 反重力会把它们和 rules 目录内容一起累加，等于同一份规则加载两遍。
2. **Gemini 规则只走注入**：不写任何 `GEMINI.md`（工作区/全局都不写），否则 Gemini 自己读一遍 + SessionStart hook 再注入一遍。也不通过修改用户 `settings.json` 的 `context.fileName` 去指向托管文件（会把配置变复杂且仍要碰用户文件）。
3. **Skills 每层只放一份**：工作区只写 `.agents/skills/`，不写 `.gemini/skills/`；用户级按决策 1 选定一个落点，不同时在 `~/.agents/skills/`、`~/.gemini/skills/`、`~/.gemini/config/skills/` 放镜像。不要依赖宿主「同名按优先级去重」来兜底，物理上也不要重复放。
4. **Hooks 各装一处**：Gemini 只装 `~/.gemini/settings.json`；反重力只装 `~/.gemini/config/hooks.json`。每个 agent 只保留一条 rulemux SessionStart hook（安装逻辑幂等，卸载只删自己的命名空间/条目，保留 Hindsight 等其他工具配置）。
5. **源文件去重已有保障**：`engine.BuildPlan` 对同一源路径去重，避免同一源命中多条策略生成两个目标名（见 `internal/engine/sync.go` L46-L80）。
6. **不要同时用目录与注入服务同一个 agent**：Antigravity 不走 `PreInvocation` 注入；Gemini 不走 `GEMINI.md` 文件。

### 六、rulemux 现有能力与实现注意点（给新会话接手）

**现有能力**
- **用户级 skills 已支持**：`Agent.UserSkillsDirs`（registry.go 约 L64-L67）；同步入口 `internal/cmd/sync.go` 四类目录（约 L212-L289）；用户级跨工作区只同步一次（`syncRun.doneUser`）；配置 `scope = "user"`（config.go）。
- **共享目录并集已有两套**：
  - `SharingSkillsDir(a)`（registry.go 约 L397-L411）：只要两家 `SkillsDir` 字符串相同就视为共享；Gemini 与 Antigravity 都填 `.agents/skills` 可直接复用。
  - `SharingRulesDir(a)`（约 L444-L458）：只比 `RulesDir`，且只收 Tier-1；当前只有 codebuddy/workbuddy 共享 `.codebuddy/rules`。
  - `SharingUserDirs(a)`（约 L416-L431）：要求两家 `UserSkillsDirsAbs()` **且** `UserRulesDirsAbs()` 都完全相同才算共享；Gemini 无用户级 rules、Antigravity 有 `~/.gemini/config/rules`，所以若用户级共用 `~/.agents/skills`，现有判定不会把它们算成共享 → 需要按域拆分判定（或选方案 B 各用原生目录）。这是实现前必须处理的点，否则两家 hook 轮流触发会把对方文件当残留删掉。
- **规则 frontmatter 目前只有一种**：`engine.AutoApplyFrontmatter = "---\nalwaysApply: true\n---\n"`，`Sync(dir, srcs, autoApplyFrontmatter bool, create bool)` 只有 bool 开关（engine/sync.go L28、L120）。Antigravity 需要 `---\ntrigger: always_on\n---\n`（可带 description），不能复用现有头；要么把参数改成按 agent 的 header 选择，要么加新字段/枚举，并确认用户级 rules 与工作区 rules 都带该头（Antigravity 全局 modular 规则也要求合法 frontmatter）。
- **`inject` 目前是纯文本**：`internal/cmd/inject.go` L19-L59 只把 `engine.RenderInject` 输出直接 `fmt.Print`，不读 stdin、不输出 JSON 协议、不自己定位 hook 工作区。Gemini 需要：输出 `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"…"}}`；从 hook 环境变量（`GEMINI_PROJECT_DIR`/`GEMINI_CWD`）或 stdin 载荷（`cwd`）取工作区；并且 SessionStart 还要同步 skills（`sync --hook --agent gemini`）。注意 Gemini 对 stdout 严格 JSON，任何调试/报告文本必须写入 stderr。
- **hooks 现有 style**：见 `internal/hooks/install.go`，当前支持 `claude` / `trae` / `json` / `codex` / `external`。反重力的 hooks.json 是「顶层命名 map + 扁平 handler 数组 + timeout 秒」，必须新增 style；Gemini 的 `hooks.SessionStart` 嵌套形态与 Claude 类似（target `~/.gemini/settings.json`），但要确认安装/清理不会破坏 settings.json 里的其他用户配置，且不需要 Trae 那种顶层 `version` 字段。
- **hook 工作区解析**：`internal/cmd/flags.go` 的 `hookWorkspace`（约 L75-L102）已支持载荷 `cwd`，需补 Antigravity 的 `workspacePaths` 兜底；Gemini hook 进程 cwd 也可能不是工作区（`~/.gemini/settings.json` 触发），需用载荷或环境变量。
- **已核实门槛**：`registry.go` 中 `Verified` 决定 `Supported()` / `inject` 是否放行（`inject.go` 会拒绝未 Verified 的 agent）；按项目规则，未核实的 agent 不得标 `Verified=true`，需按 `docs/design/features/verification.md` 的 canary 流程实测后再开。
- **Antigravity hook 输出**：`SessionHint=false` 时 `sync --hook` 可能没有 stdout 输出；Antigravity 的 hook 输出按文档应是 JSON 对象，无变化时建议显式输出 `{}`（空 stdout 是否被接受待 canary）。Gemini 同理注意严格 JSON。

### 七、待确认问题与风险

- **用户级 skills 落点**（决策 1）没定；如果选共用 `~/.agents/skills/`，要改 `SharingUserDirs` 的并集判定，否则同步残留清理会互删。如果选各用原生目录，需要明确 Gemini 用 `~/.gemini/skills/`、反重力用 `~/.gemini/config/skills/`，接受磁盘两份；反重力 CLI 会同时读到两份同名技能（按优先级取一，但不是物理单份）。
- **Antigravity IDE 是否要覆盖**：不读 `~/.agents/skills/`，也不读 `~/.gemini/skills/`；如果用户在 IDE 里也用，用户级 skills 就得落 `~/.gemini/config/skills/`。
- **Antigravity 真机 canary 难度**：本机 `agy` 不在 PATH、只有 language_server 2.42.0 进程；需要找可用的 Antigravity App/CLI/IDE 会话入口验证（或安装/启动后再验证），同时核实 `__rulemux__` 目录前缀、frontmatter `trigger: always_on`、SessionStart hook 输出协议、空输出容错。
- **Gemini CLI 本机未安装**：调研来自官方文档与 npm 元数据（0.73.0），尚无本机真机 canary；需要安装或找可用环境验证 SessionStart 注入 JSON、skills 发现、hooks 信任/指纹机制。
- **Antigravity 规则总量限制**：单文件 24KB、always_on 规则总预算 20k tokens，超出会降级为路径指针；现有规则源的体积需在 canary 时检查。
- **不要写 `GEMINI.md`**：既会碰用户文件，也会在 Antigravity / Gemini 两条线制造重复加载；这是本任务最需要守住的边界。
- **`docs/design/external/` 还没回写**：按 AGENTS.md 的硬约束，外部事实结论必须回写 `docs/design/external/`（并标适用版本）；本次调研已超出一轮对话，待授权后要把上述 Antigravity 2.42.0 / Gemini CLI 0.73.0 事实正式落文档，过程另记 worklog（本文件）。

## Conclusion

- 调研完成（2026-12-21，2026-12-22 补充口径与规划），结论如下：
  1. 反重力 = Google Antigravity（App / CLI `agy` / IDE）；Gemini 在本任务中 = Gemini CLI（`@google/gemini-cli@0.73.0`）；Gemini 聊天 App 无规则/skill/hook，无法适配；Gemini Code Assist 未深挖。
  2. 反重力：规则有原生目录 `.agents/rules/*.md`（工作区）+ `~/.gemini/config/rules/*.md`（全局），每文件必须带 `trigger: always_on` 等 frontmatter，每轮热重读；skills 工作区 `.agents/skills/`，全局 App/CLI `~/.gemini/config/skills/` + `~/.agents/skills/`、IDE 只读 `~/.gemini/config/skills/`；hooks 在 `~/.gemini/config/hooks.json`（命名 map + 扁平 SessionStart，timeout 秒，输出 `injectSteps`）。走 **Tier-1 目录同步**，hook 只触发 sync。
  3. Gemini CLI：规则只有单文件 `GEMINI.md`（全局 `~/.gemini/GEMINI.md`、工作区/父目录/JIT），**没有 rules 目录**；skills 工作区 `.gemini/skills/` 或 `.agents/skills/`、用户级 `~/.gemini/skills/` 或 `~/.agents/skills/`；hooks 在 `~/.gemini/settings.json`（嵌套 schema、timeout 毫秒、SessionStart 输出 `hookSpecificOutput.additionalContext`）。走 **Tier-2 规则注入** + skills 目录同步。
  4. 能复用：同一份规则/skill 内容源、工作区 skills `.agents/skills/`（两边都读）；用户级 skills 只能有条件共用（`~/.agents/skills/` 覆盖 Gemini CLI + 反重力 App/CLI，不覆盖反重力 IDE）；规则文件投递与 hooks 配置**不能复用**，且**不能合并成一个 adapter**。
  5. 防重复加载：反重力只写 `.agents/rules` + `~/.gemini/config/rules`，不写任何 `GEMINI.md`/`AGENTS.md`；Gemini 只走 SessionStart 注入，不写 `GEMINI.md`；skills 每层只放一份；hooks 各装各的文件。
  6. rulemux 现有能力：用户级 skills **已支持**（`UserSkillsDirs` + `scope="user"` + `syncRun` 四类目录）；`SharingSkillsDir` 支持工作区同值共享；`SharingUserDirs` 需调整才能支持用户级按域共享；`engine.Sync` 的 frontmatter 目前只有 `alwaysApply: true` 一种；`inject` 目前输出纯文本、不读 hook 载荷。
- 2026-12-22 范围收窄（用户原话「Gemini 这次不用去支持了，我们就去做 anti gravity 就行了」）：**本任务只实现 `antigravity`，gemini 整块移除**（第 4 项决策作废、实现清单勾掉、registry 表标注作废）。4 项决策结论：①用户级 skills 方案 B → `~/.gemini/config/skills/`（IDE 三端覆盖），`SharingUserDirs` 不用改；②覆盖 IDE；③授权回写 `docs/design/external/`（只写 Antigravity 节，标 2.42.0）；④作废。
- 2026-12-22 实现完成（代码级）：`antigravity` 适配器已落地（registry 条目 + `trigger: always_on` frontmatter 机制 + skills 双域 + `antigravity` hook style + `workspacePaths` 兜底 + 4 组单测 + 外部事实文档 §八/§六回写）；build/vet/test/smoke 全绿，koc-codelint 仅剩 golangci-lint v2 无配置文件的既存工具环境报错。
- 2026-12-22 正式放行：用户原话「不用搞这么复杂。本来这个东西就我自己内部在用，你直接把这个发完，我去实测」⇒ 删除 `RULEMUX_EXPERIMENTAL_AGENTS` 后门与 `agents.CanaryAllowed`，门禁恢复只看 `Verified`，`antigravity.Verified=true`，CLI 按 v0.5.6 发版供用户真机实测。未改 CLI 获取/版本判定逻辑 ⇒ 按项目 AGENTS.md 第 5 条不需同步发 dsh 插件。
- 2026-12-22 真机首测排障：Antigravity（SSH 远端 App，language_server 2.42.0）会话加载了工作区 `AGENTS.md`，但 rulemux 规则/skills 均未出现。排查：`~/.gemini/config/hooks.json` 存在且命令正确，但宿主日志 `/root/.antigravity-hub-server/data/ls-2.42.0.log` 反复报 `hooks.go:394 Failed to parse hooks file … json: cannot unmarshal array into Go struct field .SessionStart of type hookspec.Spec` ⇒ **根因是 hooks.json schema 写错**：Antigravity 顶层是「hook 名 → 事件配置」map，初版把 `SessionStart` 数组直接挂顶层，导致整份配置解析失败、hook 从未触发（非 `create=false` 设计问题；模拟 `sync --hook --agent antigravity` 可正常落盘）。修复：`internal/hooks/install.go` 改用命名 hook `"rulemux": {"SessionStart": [...]}`，`Inspect`/`Refresh`/`uninstall` 同步适配并清理旧版顶层 `SessionStart`；测试与外部文档 §八同步更正。仍需用户升级后跑 `rulemux init --agent antigravity` 并开新会话复核真机装载与 hook 触发。
- 2026-12-22 Antigravity 变化提示补齐：真机实测（`mp-taro-kit`，hook 在该会话写入规则）确认 Antigravity 与 CodeBuddy 同样是「会话开始先读规则快照、后跑 hook」，首次落盘/更新当会话读不到、第二次才有 ⇒ 原文档「每轮重读」不成立。按 CodeBuddy/WorkBuddy 原逻辑给 Antigravity 开 `SessionHint: true`，新增协议 `ProtocolAntigravityInjectSteps`（输出 `{"injectSteps":[{"systemMessage":{"systemMessage":"…"}}]}`）；`emitChangeNotice` 支持双协议；补 registry/cmd 测试；外部文档 §八与 sync-all-and-change-notice 更正。仍待实测：模型是否按 `injectSteps` 提示先给用户「请开新会话」警告。
- 2026-12-22 真机验收通过：用户确认 `v0.5.8` 下 Antigravity（SSH 远端 App）规则/skills 装载、SessionStart hook 触发、变化提示（`injectSteps` 让模型先警示开新会话）均正常，无问题。同步更新 README.md / README.zh-CN.md 状态表与 `docs/design/external/agent-rules-dirs.md`、`skill-ecosystem.md`、`docs/design/features/sync-all-and-change-notice.md` 口径：Antigravity 改为 App/CLI 真机实测通过（IDE 用户级装载未单独实测，仍标 🔴）。
- 未完成：**IDE 端用户级装载未单独实测**（本次真机是 SSH 远端 App/CLI）；其余 canary 项已通过，外部文档相应 🔴 已销。

## Execution Log

<!-- Maintained by the script: appended by new / claim / set / release / log / close. Do not edit.
     Backfill with: progress log --id 20261221-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill --note "...". -->
- 2026-12-21 15:03:21 · new · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · created and claimed
- 2026-12-21 15:05:57 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 反重力调研完成：规则走 .agents/rules + ~/.gemini/config/rules（须 frontmatter trigger: always_on），skills 走 .agents/skills + ~/.gemini/config/skills，hook 仅用 ~/.gemini/config/hooks.json SessionStart 触发 sync（Tier-1，非注入）；结论已写入过程文档，待确认方案
- 2026-12-21 15:10:32 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · Gemini CLI 调研完成：无 rules 目录（只有 GEMINI.md，Tier-2 注入），skills 支持 .gemini/skills 与 .agents/skills、~/.gemini/skills 与 ~/.agents/skills，hooks 在 ~/.gemini/settings.json（嵌套 schema、timeout 毫秒、additionalContext），与反重力 hooks 文件/协议不同；结论：不能合并成一个 adapter，两个独立注册项，工作区 skills 可共用 .agents/skills
- 2026-12-21 15:14:40 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 补齐口径与规划：Gemini 指 Gemini CLI（App 无规则/技能/hook 机制）；规划拆成 antigravity(Tier-1 rules/skills) + gemini(Tier-2 注入+skills)，skills 工作区共用 .agents/skills，用户级 ~/.agents/skills 可共用但反重力 IDE 不读需取舍，规则/hooks 不可复用且明确避免写 GEMINI.md 造成双份加载
- 2026-12-22 02:55:28 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 按用户要求把全部调研结论、口径澄清、复用矩阵、防重复加载规矩、rulemux 现有能力/代码改动点、4 个待决策项和实现顺序详细写入过程文档，供新会话接手；未改代码/正式文档
- 2026-12-22 06:14:08 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 用户拍板 4 项决策并把范围收窄为只做 antigravity：决策1=B(用户级 ~/.gemini/config/skills，SharingUserDirs 不用改)、决策2=覆盖 IDE、决策3=授权回写 docs/design/external(只写 Antigravity 节)、决策4=作废(移除 gemini)；已更新 worklog 前五节(Background/To Do/Next/Conclusion)，未改代码/正式文档
- 2026-12-22 06:32:20 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · antigravity 适配器代码级实现完成：registry 新条目(Verified=false 待 canary)、Agent.RuleFrontmatter + engine.Sync 改字符串头(trigger: always_on)、skills 双域、hooks antigravity style(顶层 SessionStart 扁平 handler)、hookWorkspace 补 workspacePaths；4 组单测 + 外部文档 agent-rules-dirs.md §八 / skill-ecosystem.md §六 回写；build/vet/test/smoke 全绿，koc-codelint 仅剩 golangci-lint v2 无配置既存工具报错；真机 canary 7 项未做(本机无 agy)，Verified 保持 false
- 2026-12-22 06:39:04 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 新增真机实测后门 RULEMUX_EXPERIMENTAL_AGENTS=antigravity：agents.CanaryAllowed 集中判断(默认=Verified，显式环境变量才放行，不改 Verified/doctor 仍标 ⚠)，改 init/sync/inject 共 5 处门禁；临时 HOME 实测：无后门被拒、带后门 init 装顶层 SessionStart hook、sync 落盘 __rulemux__README.md 带 trigger: always_on；build/vet/test/smoke 全绿，新增 CanaryAllowed 单测；worklog Next 第6步写实测步骤
- 2026-12-22 06:44:04 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 用户拍板不搞后门直接放行：删除 RULEMUX_EXPERIMENTAL_AGENTS/agents.CanaryAllowed，init/sync/inject 门禁恢复只看 Verified，antigravity.Verified=true；worklog 改为正式放行待真机实测；CLI 按 v0.5.6 发版，未改 CLI 获取/版本判定故不发 dsh 插件
- 2026-12-22 06:46:31 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · README.md/README.zh-CN.md 补 antigravity 状态行与放行例外口径；worklog 更正 README 未改的旧描述；全套 build/vet/test/smoke 通过，koc-codelint 仍仅 golangci-lint v2 配置缺失的既存报错
- 2026-12-22 07:37:55 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · Antigravity 真机首测根因定位并修复 hooks.json schema：顶层必须是「hook 名→事件配置」map，初版顶层 SessionStart 数组被宿主报 cannot unmarshal array into hookspec.Spec 整份丢弃；改为命名 hook "rulemux": {"SessionStart": [...]}，inspect/refresh/uninstall 适配并清理旧版顶层键；外部文档 §八与测试同步更正
- 2026-12-22 07:55:02 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · 按 CodeBuddy 原逻辑为 Antigravity 开启 SessionHint：真机实测确认会话先读快照后跑 hook（首会话读不到、第二次才有），新增 injectSteps 输出协议 ProtocolAntigravityInjectSteps 并在 emitChangeNotice 支持；补 registry/sync 测试，更正外部文档与设计文档
- 2026-12-22 08:14:33 · log · @GuoJia-Agent · 8d557c6d-7c93-43ac-8c73-5d623e82e1c6 · Antigravity 真机验收通过（v0.5.8：规则/skills 装载、hook 触发、injectSteps 变化提示均正常）；更新 README.md / README.zh-CN.md 与外部/设计文档口径为 App/CLI 实测通过，IDE 用户级装载仍标 🔴
