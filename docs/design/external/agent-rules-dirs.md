# 各 agent 工作区规则目录（外部事实）

> **类型**：外部事实（上游 agent 侧）
> **适用版本**：见下表「适用版本」列；上游升级后据此复核
> **状态**：🟡 **部分核实** —— Claude Code 经官方文档核实（2026-10-07，见 §三）；CodeBuddy / WorkBuddy 经 canary 实测坐实（2026-10-08，**同日复核并更正**，见 §四）；**Trae 的安装目录（用户级 `~/.trae-cn/hooks.json` + Claude 系 hook 协议 + 顶层 `version`）经 hindsight 实装与本机核实（2026-10-09，见 §二·续），其规则目录 `.trae/rules` 经 2026-10-09 canary 坐实（见 §二·续）**；**Google Antigravity 经官方文档 + 本机 2.42.0 内置文档 + 本机目录源码级核实（2026-12-21，见 §八），2026-12-22 真机实测通过（App/CLI：规则/skills 装载、hook 触发、变化提示；IDE 用户级未单独实测）**；Codex / OpenCode 待补；**Claude 运行时 canary 未落地（open bug，见 §四）**。**除已核实项外不得作为实现依据**
> **来源**：前期调研（原根 `DESIGN.md` §3）+ 本机 CodeBuddy 安装目录源码核查 + Claude Code 官方文档（`code.claude.com/docs/en/hooks`、`/memory`，2026-10-07）+ CodeBuddy 官方规则文档（`www.codebuddy.ai/docs/zh/ide/User-guide/Rules`，2026-10-08）+ Antigravity 官方文档（`antigravity.google/docs/{customization-discovery,rules,skills,hooks,cli/gcli-migration}`，2026-12-21 抓取）与本机内置文档（`~/.gemini/antigravity/builtin/...`，2026-12-21）
> **配套**：[`../features/dir-sync.md`](../features/dir-sync.md)（我方怎么适配）· [`../../progress.json`](../../progress.json)（核实任务）
>
> ⚠️ 本文件只记**上游读取能力**（目录 / 扩展名 / 读不读全部）。
> 「我方据此怎么落文件」是设计，归 [`../features/dir-sync.md`](../features/dir-sync.md)，**不写在这**。

## 一、总表（除 CodeBuddy 外均待核实）

| Agent | 工作区规则目录 | 扩展名 / 结构 | 读目录全部？ | 会话内重读？ | hook stdout 协议 | 适用版本 | 备注 |
|---|---|---|---|---|---|---|---|
| **CodeBuddy** | `.codebuddy/rules/`（canary 坐实，见 §二/§四） | `.md` / `.mdc` 均可 | ⚠️ **只读平铺「非隐藏」`.md`**，且**须带 `alwaysApply:true` frontmatter**；点开头隐藏文件被**跳过** | ❌ **不会**：会话开始即固定规则快照，改动要下一个会话才生效（见 §四） | `hookSpecificOutput{hookEventName:"SessionStart", additionalContext}`（2026-10-09 实证，见下） | 4.12.1（本机） | 「用户级 / 项目级」两类规则；项目级运行时真值 `.codebuddy/rules` 非官方文案 `.rules`；**用户级落盘位置 2026-10-12 坐实 = `~/.codebuddy/rules`**（`userBasePath`，与项目级同一 `DefaultRuleManager`，见 §5.5）；`SessionHint=true` |
| Claude Code | `.claude/rules/` | `.md` | ✅ 全部（官方文档） | 部分：`/compact` 会重读项目 `CLAUDE.md`，但 `.claude/rules/` 子目录**不保证**自动回读 | 同上（`hookSpecificOutput.additionalContext`） | v2.0.64+ | ⚠️ 本工作区 canary 未落地（open bug，见 §四） |
| Trae | `.trae/rules/`（2026-10-09 canary 坐实，见 §二·续） | `.md`（带/不带 frontmatter 均可）；**`.mdc` 不加载** | ✅ 递归（子目录也读） | 🔴 待补（会话内重读未测） | Claude 系 `additionalContext` 协议；hook 载荷带 `cwd`/`workspace_roots`（2026-10-09 实测） | CN `~/.trae-cn`（2026-10-09 本机）；intl `~/.trae` | 安装目录 + 规则目录均已核实（见 §二·续）；`Verified=true` |
| WorkBuddy | **`.codebuddy/rules/`**（与 CodeBuddy **共享**，2026-10-09 三位置对照探针坐实，见 §5.4） | `.md`（带 alwaysApply:true） | ✅ 读平铺非隐藏 `.md` | ❌ 不会（会话开始固定快照） | 同上 | 5.7.6（本机实测） | **用户级**配置/钩子独立：`~/.workbuddy/settings.json`；**工作区级**规则目录与 CodeBuddy 相同 ⇒ 两者共享目录，需走并集同步 |
| Codex | ❌ 无目录 | 单文件 `AGENTS.md`（沿目录树向上合并，每目录最多一个） | ❌ | — | Tier-2：stdout 注入**规则正文** | 待补 | — |
| OpenCode | ⚠️ 非目录扫描 | `AGENTS.md` + `opencode.json` 显式列 instruction 文件 | ❌ | — | Tier-2：stdout 注入**规则正文** | 待补 | — |
| **Google Antigravity**（2026-12-21 新增，见 §八） | `.agents/rules/*.md`（工作区，只扫一层）+ `~/.gemini/config/rules/*.md`（全局 modular） | `.md`，**每个文件须带 `trigger: always_on` frontmatter**，缺失/非法（含 `alwaysOn` camelCase）静默丢弃 | ⚠️ 平铺一层（`rules.json` 可注册更深层） | ❌ 不会：会话开始先读固定快照、后跑 SessionStart hook（2026-12-22 真机实测：首次落盘本会话读不到，第二次会话才有）⇒ `SessionHint=true`，输出协议 `injectSteps` | Tier-1 目录同步；hook 只触发 sync，SessionStart 输出 `injectSteps` JSON（无变化时 stdout 为空） | language_server 2.42.0（本机） | 2026-12-22 App/CLI 真机实测通过（规则/skills 装载、hook 触发、变化提示）；IDE 用户级装载未单独实测；`Verified=true`。App/CLI/IDE 三端；hook 落点 `~/.gemini/config/hooks.json`（顶层命名 map + 扁平 handler，timeout **秒**）；用户级 skills 只写 IDE 认的 `~/.gemini/config/skills` |
| **DeepSeek Harness (dsh)** | ❌ **无**（2026-10-14 起）：rulemux 不再往 dsh 的规则目录写任何东西，规则由子包插件 `dsh-plugin/`（npm `rulemux-dsh`）每会话调 `rulemux inject --agent dsh` 取渲染文本、在 `agent/pre-step` 注入。宿主侧另有全局 `$DSH_HOME/rules`；旧交接目录 `.dsh/rules`（宿主**非原生扫描**）已废弃，rulemux 不再读写 | `.md` | ⚠️ 目录**不**被 dsh 自动扫描，须插件主动读 | ✅ 2026-10-10 真机坐实 | **无 hook binary**（plugin-first）；Claude/Codex hook bridge 为可选翻译层 | ✅ 2026-10-10 真机 canary 坐实（容器 ccaf4e6ccb4a） | plugin-first 宿主：经 `$DSH_HOME/cordis.patch.yml` 加载原生 Cordis 插件，生命周期事件 `agent/session-start` / `agent/pre-step` / `agent/turn-stopping`。rulemux 适配 = 真实拷贝进 `.dsh/rules` + 一个小 Cordis 插件在 pre-step 注入为 recall 消息（照 hindsight `src/dsh.ts`）。来源：`/code/fork/hindsight/.../src/dsh.ts`、`src/installer.ts:1742-1788`、`awesome-dsh-plugin/README.zh.md:1650`（dsh-loulan-rules）。2026-10-10 定稿为「Go 同步进 `.dsh/rules` + 仓库子包 `dsh-plugin/`（npm 名 `rulemux-dsh`）经 `dsh plugin --profile <p> add rulemux-dsh` 安装注入」；registry `dsh` = Tier1 / `Style=external` / `Verified=true`（先行开放）。2026-10-10 子包插件改为**无依赖 + 插件装载（dsh 启动）时自动就绪**：就绪=三步（CLI 可得**且版本合规** / 插件已装载 / 配置存在）全成或抛错，无「成功了一半」的提示；就绪在 `apply()`（dsh 启动装载）即开始，故重启后配置已就位、改完配置开一次会话即注入；同步不参与就绪判定，失败只记日志；2026-10-10 已在真机（容器 ccaf4e6ccb4a）跑通 canary（装载期生成配置、注入一次、token 成本与原生读文件一致且命中提示缓存）。 |

> ⚠️ **2026-10-14 更新（DSH 行）**：dsh 由「Tier-1 目录交接」改为**纯注入交付** —— registry 里 `dsh` 现在是
> **Tier2** / `RulesDir` 空 / `Style=external` / `Verified=true`；`.dsh/rules` 作废（rulemux 既不写也不删，
> 只在 `uninstall --agent dsh` 时报告它还剩多少旧文件），插件改为每个会话调用 `rulemux inject --agent dsh`。
> 上面 DSH 行正文里的旧描述（真实拷贝进 `.dsh/rules` + 插件读回）是**历史原貌**，以本条为准。
> 发布顺序：插件先发、CLI 的 Tier 翻转后发。过程见 `docs/worklog/202610/13-2349-…-11fd.md` 与
> [`../../features/dir-sync.md`](../../features/dir-sync.md) §DSH。
>
> ⚠️ **扩展名 / 结构各家不同** ⇒ 同步器必须**按 agent 分别落格式**，不能一个 `.md` 通吃。
>
> ⚠️ **「会话内重读？」+「hook stdout 协议」这两列是「是否开启变化提示」的判据**（落地为
> `internal/agents/registry.go` 的 `SessionHint` / `HintProtocol` 字段）。结论：**会话内不会重读 ⇒ 需要提示**；
> 会热重载的 agent 应保持 `SessionHint=false`。当前**没有任何 Tier-1 agent 被坐实热重载** ⇒ 现状都开启提示（待逐个核实）。
> `hookSpecificOutput{SessionStart, additionalContext}` 的实证来源：本机 `~/.hindsight/coding-agents/dist/codebuddy-sessionstart-hook.js:2915-2918, 3940-3945`。

## 二、CodeBuddy 已核实事实（本机 4.12.1）

**核查路径**：`/root/.codebuddy-server-cn/bin/stable-757a5b2f…/extensions/genie/`（打包产物）+ `/root/.local/share/CodeBuddyExtension/`。

### 已推翻的旧结论

| 旧结论（前期调研） | 核查结果 |
|---|---|
| 每条规则 = 子文件夹 + **`RULE.mdc`** | ❌ **证伪**：全盘搜索 `RULE.mdc` **0 命中**（`find / -name "RULE.mdc"` 无结果） |

### 已确认

| 项 | 结论 | 出处 |
|---|---|---|
| 规则文件扩展名 | **`.mdc`**（官方 generate-rules 提示词要求）；实测平铺 **`.md`** 同样被加载 | `product.json:753` + 2026-10-08 canary |
| frontmatter 字段 | **`alwaysApply`（bool）+ `description`（string）**；示例 `---\nalwaysApply: true\n---`；**实测：会话开始自动加载须 `alwaysApply: true`** | `product.json:753` + 2026-10-08 canary |
| `globs` 字段 | ❌ 无据（本机 0 处出现，勿当真） | — |
| 总开关 | `enableWorkspaceRules`（自动读取） | `package.json` / `package.nls.json:64` |
| 规则层级 | 存在**用户级** + **项目级**两类（4.0.0 起） | `CHANGELOG.md:441`、`l10n/bundle.l10n.en.json:145-146` |
| 工作区配置根 | `.codebuddy/`（技能落 `.codebuddy/skills/`，与规则目录是两套东西） | `product.json:926-932` |

### hook 执行语义（2026-10-08 实测坐实）

| 项 | 结论 | 出处 |
|---|---|---|
| hook 命令取哪个字段 | **只执行 `command` 字段（整串命令行），完全丢弃 `args` 字段** | 本机日志 `~/.local/share/CodeBuddyExtension/Logs/CodeBuddyIDE/2026-10-08/rulemux__*.log:93968`：`[HookExecutor] Executing hook command: rulemux`（配置为 `command:"rulemux"` + `args:["sync","--agent","codebuddy"]`，实际只跑了裸 `rulemux`） |
| 对照（正常样例） | Hindsight 的钩子把参数写进 command 整串（`node "<abs>.js"`），被执行原样 | 同目录 Hindsight 日志行 / `hindsight.md` §2.2 |
| 适用版本 | CodeBuddy 4.12.1、WorkBuddy 5.7.6（均本机；两者的钩子均只执行 `command` 整串、丢弃 `args`，执行语义一致，但**配置目录各自独立**——见 §五） | — |

> **硬约定**：钩子的 `command` 必须写成**完整命令行字符串**（参数全部写在里面），**不得依赖 `args` 字段** —— 否则会被执行成裸程序名（无参数、只打印帮助），同步从不发生。我们的适配器（`internal/hooks/install.go`）据此把 `rulemux <subcmd> --agent <id>` 写进 `command` 整串。

### 仍未确定

1. ~~**目录名冲突**~~ → **已解**：运行时真值是 **`.codebuddy/rules`**（canary 坐实，非官方文案 `.rules`）。
2. 是否递归扫描子目录、有无层数 / 大小 / 数量上限（实测平铺有效，子目录 `RULE.mdc` 加载不稳定，不依赖）。
3. 加载时机（打开工作区 / 重载窗口 / 每轮）与改动后是否热更新。
4. ~~缺 frontmatter 时的降级行为~~ → **已解**：无 `alwaysApply:true` 的规则**不会**在会话开始自动加载（见 §四）。
5. ~~用户级规则的落盘位置~~ → **已解（2026-10-12，bundle 代码级）**：`~/.codebuddy/rules`（`userBasePath = join(homePath, USER_DATA_DIR_NAME, "rules")`，是 `DefaultRuleManager(project, user, hidden)` 三路径之一、带文件监听、`RuleScope.USER` 有权限检查）；「合并 or 覆盖」预期为**合并加载**（项目级 + 用户级 + hidden 三路径共同进 RuleManager），待 canary 实证，见 §5.5。

> 官方文档称「每条规则 = 一个含 `RULE.mdc` 的子目录」（`www.codebuddy.ai/docs/zh/ide/User-guide/Rules`，2026-10-08 抓取），但**本机实测与该文案不符**：平铺 `RULE.mdc` 子目录的加载**不稳定**，平铺非隐藏 `.md`（带 `alwaysApply:true`）才是稳定生效的形态。**以实测为准。**

### 一条容易误判的线索

`.codebuddy/rules/tcb/rules/<规则名>/rule.md` —— 这是 **CloudBase（tcb）技能自己的私有约定**（写在它的提示词里让模型去读），**不是 CodeBuddy 的通用规则机制**。别拿它当规范。

---

## 二·续、Trae 已核实事实（2026-10-09，取自 hindsight 实装 + 本机安装）

> **来源**：hindsight 仓库 `hindsight-integrations/coding-agents/src/installer.ts:2017-2192`（TraeCode 安装器，已坐实）+ 本机 `~/.trae-cn/hooks.json` 实测（该文件当前已由 hindsight 写入并生效）。
> **适用版本**：Trae CN（本机，目录 `~/.trae-cn`）；国际版 `~/.trae`（按存在探测，本期未单独校准）
> **状态**：✅ 安装目录 + 规则目录均经 2026-10-09 canary 坐实（`Verified=true`）

| 项 | 结论 | 出处 |
|---|---|---|
| 全局 hook 配置落点 | **用户级 `~/.trae-cn/hooks.json`**（CN）；国际版 `~/.trae/hooks.json` | installer.ts:2092-2127；本机实测 |
| hook 协议 | **Claude Code 的 hook 协议**：事件挂在顶层 `hooks` 键下（`hooks.SessionStart` / `hooks.UserPromptSubmit` / `hooks.Stop`），并要求顶层 `version` 字段（缺失时 installer 补 1） | installer.ts:2096-2099 |
| 全局 hook 能否触发 | ✅ 能：本机已有 hindsight 的 SessionStart / UserPromptSubmit / Stop 三条在运行；2026-10-09 另装 rulemux 探针条目亦正常触发、且未破坏既有条目 | 本机 `~/.trae-cn/hooks.json` 实测 |
| 配置目录有无环境变量覆盖 | ❌ 无（不像 CodeBuddy 的 `CODEBUDDY_CONFIG_DIR`）；目录按存在探测，`~/.trae-cn` 优先、否则 `~/.trae` | skill-dirs.ts:62-73 / installer.ts:2019-2023 |
| 用户级 MCP 的坑（参考，非 hook） | Trae 以 **Electron 进程的 cwd（= HOME）** 启动用户级 MCP server ⇒ 用户级 MCP 的 cwd 是 HOME 而非仓库，故 MCP 必须走每仓库 `.trae/mcp.json`、不能用用户级。但 **hook 事件本身会回传 `cwd`/`workspace_roots`**（见下），与 MCP 的 cwd 行为不同 | installer.ts:2106-2112 |
| **规则目录（canary 2026-10-09）** | **`.trae/rules/` 会被读取**，且**递归**（子目录文件也会加载）；扩展名只认 **`.md`**（带/不带 frontmatter 都能加载），**`.mdc` 不被当作规则加载**（直接读文件才看得到，不在会话上下文） | 在 `/workspace/Temp/.trae/rules/` 放 4 份对照探针（平铺无 fm / 平铺带 fm / `.mdc` / 子目录），开新会话问暗号：前 3 类中 01/02/子目录被加载，`03-rule.mdc` 的暗号未出现在上下文 |
| **hook 载荷回传工作区（canary 2026-10-09）** | ✅ SessionStart 载荷（stdin）含 `"cwd":"/workspace/Temp"` 与 `"workspace_roots":["/workspace/Temp"]`，`PWD` 亦为该工作区。⇒ `rulemux sync --hook` 可直接用载荷定位工作区，不必依赖 `os.Getwd()`（已落地 `cmd/flags.go::hookWorkspace`） | `/tmp/trae-hook-probe.log` 实测 |
| 对 rulemux 的影响 | 钩子文件 = 用户级 `~/.trae-cn/hooks.json`（`HookFile` 已改为此、`HookAbs=true`、无 `HookDirEnv`）；`writeHookJSON` 对 `trae` 风格在缺 `version` 时补 `1`；规则目录 `.trae/rules` 经 canary 坐实 ⇒ `Verified=true`；`sync --hook` 优先读载荷 `cwd`/`workspace_roots` | registry.go / install.go / cmd/flags.go |
| **skills 目录（2026-10-15 接入 rulemux）** | **用户级 `~/.trae-cn/skills/` 已坐实**（本机 `/root/.trae-cn/skills/hindsight-coding-agent/` 真实装载，与 hindsight 同源）；**工作区级 `.trae/skills/` 🔴 未本机 canary**（社区文档一致，gotocx/trae-skills 等，2026-03），待真机开 Trae 会话验收。rulemux `registry.go` 已填 `SkillsDir=".trae/skills"` + `UserSkillsDirs=["~/.trae-cn/skills"]`，sync 主循环自动双域投递；`verify` 也会在工作区 skills 目录种一颗技能探针验收装载 | registry.go:195 / external/skill-ecosystem.md §三 Trae 行 / 本机 ~/.trae-cn/skills 实测 |

---

## 三、Claude Code 已核实事实（官方文档 2026-10-07）

> **来源**：Claude Code 官方文档 `https://code.claude.com/docs/en/hooks` 与 `https://code.claude.com/docs/en/memory`（抓取于 2026-10-07）
> **适用版本**：文档未标注具体版本号；按文档当前内容记录，上游升级后复核

### 3.1 hook 能执行我们的二进制（命门 a，已解）

- SessionStart 等会话级事件支持 `type: "command"`，即「run a shell command」。
- 两种写法：
  - Shell 形式：`"command": "rulemux sync"` → 交给 `sh -c`（mac/linux）执行。
  - **Exec 形式**：`"command": "rulemux", "args": ["sync"]` → `rulemux` 在 PATH 上解析为可执行文件，**不经 shell 直接 spawn**。
- ⇒ 编译型单二进制（Go/Rust 的 `rulemux`）完全可被 hook 调起，无需 Node/VM。
- ⚠️ Windows：exec 形式要求 `command` 是真实可执行文件（`.exe`）；npm 的 `.cmd`/`.bat` 垫片不行，须走 shell 形式或直接给 `.exe`。我们发 `rulemux.exe` 即可。
- 相关事件齐全：`SessionStart` / `PreCompact` / `PostCompact` / `InstructionsLoaded` / `FileChanged` / `ConfigChange` 等 30+ 种。

### 3.2 规则加载时机（命门 b，已解 + 已知边界）

- `.claude/rules/` 中**无 `paths` frontmatter** 的规则，在**会话开始**一次性读入上下文（优先级同 `.claude/CLAUDE.md`）；项目根 `CLAUDE.md`、用户级 `~/.claude/CLAUDE.md` 同理。
- 每个会话从全新上下文开始；读入后留在上下文，**不会每轮重读磁盘**；发生 `/compact` 时项目根 `CLAUDE.md` **会重新从磁盘读取并注入**，子目录/路径规则之后按需重载。
- **对 rulemux 的含义**：
  - 文件**持久化**在原生规则目录 ⇒ 每个新会话（及每次 `/compact` 后）必然加载 ⇒ 满足 Tier-1 / A1–A3（不淡出、不累积、token 恒定）。
  - SessionStart hook 当轮写入「会话开始即加载」位置时，**通常下个会话才生效**（加载已先发生于 hook 之前，时序官方未文档化）→ 但文件已落盘，下轮必读，无功能缺失。
  - 同会话即时新鲜度（改了中央规则想本轮就见）非保证；以 `PreCompact` 再 copy 一次兜底，或重开会话即可。
- **验证手段**：官方提供 `InstructionsLoaded` hook（可观察哪些规则被加载）与 `/context`（查看已加载 Memory）。→ 这正好是我们 `features/verification.md` 的 canary 实测法要落地的对象，**不当场猜，实测为准**。

---

## 四、canary 验收清单与结果

> 见 [`../implementation.md`](../implementation.md) #7 / #13。

### 已坐实（2026-10-08，CodeBuddy 对照 canary 实测）

在 `/code/open-lab/rulemux` 工作区同时放入三个对照探针，各开一个新会话询问水印，得到明确对照：

| 探针（位于 `.codebuddy/rules/`） | 结构 | 被加载？ |
|---|---|---|
| `rulemux__canary_flat.md` | 平铺、**非隐藏**、带 `alwaysApply:true` | ✅ **两次均加载** |
| `.rulemux__canary_hidden.md` | 平铺、**点开头隐藏**、带 `alwaysApply:true` | ❌ **未加载** |
| `rulemux__canary_dir/RULE.mdc` | 子目录 + `RULE.mdc` | ⚠️ 一次加载、一次未加载（**不稳定，不依赖**） |

由此坐实（并**更正**本节旧结论）：

1. **点文件被跳过** ❌ —— CodeBuddy **不读** `.rulemux__` 点开头的隐藏文件 ⇒ 落盘前缀必须改为**非隐藏**的 `__rulemux__`。
2. **须带 frontmatter** ✅ —— 平铺非隐藏 `.md` 只有带 `alwaysApply:true` 才会在会话开始**自动加载**（与 §二 frontmatter 字段一致）。
3. **目录结构** —— 运行时真值是 `.codebuddy/rules`（非官方文案 `.rules`）；平铺即可，**无需** `RULE.mdc` 子目录（其加载不稳定）。
4. ~~**钩子先于读规则**~~ ❌ **已推翻（2026-10-08 首证，2026-10-09 对照实测复证）** —— 实际是**读规则先于钩子写入**：宿主在会话开始瞬间固定规则快照，SessionStart 的写入发生在其后 ⇒ **本次会话读不到刚投递 / 刚变更的规则，要下一个会话才生效**。
   实证（本机 CodeBuddy 4.12.1，工作区 `/code/open-lab/rulemux`）：先删掉 `.codebuddy/rules/__rulemux__*.md`，再**开一个全新会话**，在该会话内问两个问题（明确禁止调用工具、只凭上下文回答）→ 结果 **「上下文里有没有该规则内容」= 无；「有没有收到『规则有变化，请开新会话』提示」= 有**。钩子确实跑过并把文件重新投递（否则不会检测到「新增」而输出提示），但该会话读不到 ⇒ **差一拍成立**，且「变化提示」（`SessionHint`）是此机制下唯一正确的兜底。
   预期：**再下一个会话**应为「能抄出规则标题 + 无提示」（无变更即不提示）。
5. **WorkBuddy** ✅ —— 见 §5.4：本机 2026-10-09 实测其**用户级**配置为独立目录 `~/.workbuddy`（非 `~/.codebuddy`），故已拆为独立 registry adapter；但**工作区级**规则目录三位置对照探针坐实为 `.codebuddy/rules`（与 CodeBuddy 共享），`.workbuddy/rules` 不被读。**「用户级独立」不等于「工作区级也独立」——曾据此误推落点，导致规则落进 WorkBuddy 从不读的目录。**

> **更正说明**：本节此前的旧结论（"点文件会被读 ⇒ 保留 `.rulemux__`"，据称 2026-10-08 canary 念出 `RULEMUX-CANARY-43371345`）属**假阳性**——当时只验证了「文件被 copy 进目录」，**未用对照探针区分「隐藏 vs 非隐藏」**，把 copy 成功误当成加载成功。2026-10-08 用三探针对照后更正。**教训：canary 必须用对照探针，且以「内容是否进入本会话上下文」为判据，而非「文件是否落盘」。**

### 仍待实测

- **Trae**：✅ 已全部坐实（2026-10-09 见 §二·续）——安装目录、规则目录读取、hook 载荷回传 cwd 均实测通过，`Verified=true`。仅「会话内是否重读规则」一项未专门测（标注 🔴 待补，不影响适配）。
- **Claude Code**：目录已核实，但本工作区那次会话里 `.claude/` 只有 `settings.json`、没有 `rules/` 目录，需开一次 Claude Code 会话确认同步真的发生。
- **Codex / OpenCode**：Tier-2 注入落点与 schema（`~/.codex/config.toml` 的 `[features] codex_hooks` + `[[hooks.SessionStart]]`）。

> ⚠️ 未坐实的项仍**不得作为实现依据**（代码里 `Verified=false`，`rulemux doctor` 会标 ⚠）。

### 历史坑（2026-10-08 已通过改落点解决）

> ⚠️ 本节记录的是**旧行为**，2026-10-08 起钩子改落到 **user 级 host 配置** `~/.codebuddy/settings.json`，已不再按工作区安装（见 [`../architecture.md`](../architecture.md) §五 与 [`hindsight.md`](hindsight.md)）。保留此节以备对照：

旧规则：`rulemux init` 只给**当前工作区**装钩子。另一个工作区若从没跑过 init，会话启动时根本不会触发 sync ⇒ 读不到任何规则
（曾出现「A 工作区能读到暗号、B 工作区读不到」的现象，原因就是 B 没装钩子，不是配置或重装问题）。

**现况：钩子装在 user 级一次即全局生效，无需在每个工作区跑 init。**

---

## 五、配置目录解析（路径怎么定位）

> **来源**：本机 CodeBuddy **4.12.1** 安装产物直接取证（2026-10-09）。
> 取证文件：`/root/.codebuddy-server-cn/bin/stable-757a5b2fd56bc7e1fcabb38b58d2ac1694f78f6d/extensions/genie/out/extension/index.js`（打包为压缩单行 JS，下面只做格式化摘录）。
> **适用版本**：CodeBuddy 4.12.1（本机）；WorkBuddy 5.7.6（本机，独立适配，见 §5.4）。

### 5.1 已坐实：用户级配置目录可由环境变量覆盖

产物中该段可逐字读出：

```js
CODEBUDDY_CONFIG_DIR_ENV = "CODEBUDDY_CONFIG_DIR";
function getCodeBuddyHomeDir() {
  const ir = process.env[CODEBUDDY_CONFIG_DIR_ENV];
  return ir && "" !== ir.trim() ? ir : path.join(os.homedir(), USER_DATA_DIR_NAME);
}
function getCodeBuddyProjectsDir() { return path.join(getCodeBuddyHomeDir(), "projects"); }
// USER_DATA_DIR_NAME = ".codebuddy"
```

| 项 | 结论 |
|---|---|
| 用户级配置目录 | `$CODEBUDDY_CONFIG_DIR`（去空白后非空时）**否则** `os.homedir()/.codebuddy` |
| 我们的钩子文件 | 上述目录 + `/settings.json`（canary 已坐实 `~/.codebuddy/settings.json` 生效，见 §四） |
| 是否走 XDG | ❌ **无** XDG 分支：产物是「`.codebuddy` 字面量 + `homedir()`」拼接，未见 `XDG_CONFIG_HOME` |
| Windows / macOS 差异 | **未发现**配置目录层面的平台分支；Windows 由 `os.homedir()`（`%USERPROFILE%`）覆盖 |
| 与安装目录的关系 | `~/.codebuddy` = **用户级配置/数据**（`settings.json`、`mcp.json`、`plugins/`、`skills/`…）；`~/.codebuddy-server-cn` = **程序主体**（VS Code 远程 server，`product.json` 的 `serverApplicationName`/`serverDataFolderName`，内含 `bin/`、`extensions/`、`data/`）。rulemux **从不写安装目录** |

### 5.2 未坐实，故**不采用**：`WORKBUDDY_CONFIG_DIR`

同名变量在产物里出现于 `extensions/genie/out/vendor/shim/node-safe-delete-shim.cjs:286-290`，
但它与 `CODEBUDDY_CONFIG_DIR` 并列，仅用于拼 **npm 缓存日志**白名单
（`<configDir>/binaries/node/cli-connector-cache/_logs`）。
**没有任何证据表明它决定 `settings.json` 的位置** ⇒ rulemux **不采用**，留待 WorkBuddy 侧的
canary 或官方文档坐实（记在 `progress.json` 待办里）。

### 5.3 rulemux 据此怎么落地

- `internal/agents/registry.go` 的 `codebuddy` 条目声明
  `HookDirEnv: "CODEBUDDY_CONFIG_DIR"` + `HookFileBase: "settings.json"`；
  `HookFileAbsWithSource()` 的顺序是 **环境变量（非空）> `~` 展开的字面量**。
- `doctor` 与 `init --refresh` 在环境变量生效时都会标出 `[dir from $CODEBUDDY_CONFIG_DIR]`，
  用户能一眼看出钩子写到了哪。若该变量出现过、但用户并不真的使用它，可按它给出的路径去核对。
- **只填「已核实」的变量**：未核实的 agent（claude / trae / codex / opencode）该字段留空，
  一律按 `~` 或工作区字面量走 —— 这一层**绝不猜**。

### 5.4 WorkBuddy：用户级独立，工作区级与 CodeBuddy 共享（2026-10-09 本机实测，已核实）

> **来源**：本机实测两轮 —— ① 读取 `~/.workbuddy/settings.json`（WorkBuddy 的用户级钩子配置，
> 内含 `officeFileAssociationsRepairMarker` 标着 `5.7.6` 与 `/Applications/WorkBuddy.app`）；
> ② **三位置对照探针**：把带 `---\nalwaysApply: true\n---` 的探针各放一份进
> `.workbuddy/rules/`、`\.codebuddy/rules/`、`.workbuddy/memory/`，开新会话后
> **只有 `.codebuddy/rules/probe_b.md` 进入上下文**，WorkBuddy 自报路径即为该文件。
> **适用版本**：WorkBuddy 5.7.6（本机）；**状态**：✅ 已核实。
> **配套**：[`../features/dir-sync.md`](../features/dir-sync.md)「共享规则目录」一节。

| 项 | 结论 |
|---|---|
| **用户级**配置目录 | `~/.workbuddy`（**不是** `~/.codebuddy`） |
| **用户级**钩子文件 | `~/.workbuddy/settings.json`（与 CodeBuddy 那份**互相独立**，WorkBuddy 不读 CodeBuddy 的） |
| **工作区级** rules 目录 | **`.codebuddy/rules`（与 CodeBuddy 共享）**；`.workbuddy/rules` **不被读** |
| `WORKBUDDY_CONFIG_DIR` | 见 §5.2：仅在 safe-delete 日志白名单出现，未坐实为配置目录 ⇒ **不采用**；registry 中 `HookDirEnv` 留空 |

**⚠ 两层是两回事，别互相推断**：曾因「用户级配置目录独立」误推成「工作区级规则目录也独立」，
把 `RulesDir` 写成 `.workbuddy/rules`，结果规则落进 WorkBuddy 从不读的目录，**canary 连续数个会话都读不到**。
教训：用户级与工作区级必须**分别**实测，不能用一层的结论推另一层。

**对 rulemux 的影响**：

- `workbuddy` 是 registry 中的**独立条目**（`HookFile: "~/.workbuddy/settings.json"`、`HookAbs: true`），
  不再是 `codebuddy` 的别名（别名方案会把钩子写进 WorkBuddy 不读的 `~/.codebuddy/settings.json`）。
- 但 `RulesDir` 是 `.codebuddy/rules`，与 `codebuddy` **共享** ⇒ 同步走并集、卸载走收敛
  （`agents.SharingRulesDir` / `config.SourcesForAny`），否则两个 agent 会互删对方文件。
- 历史遗留：曾按 `.workbuddy/rules` 落过盘的工作区，那个目录是孤儿（WorkBuddy 不读），需手动删除。

### 5.5 CodeBuddy ↔ WorkBuddy 同源：品牌决定用户级目录，工作区级目录两家共享（2026-10-12 bundle 代码级坐实）

> **来源**：本机 CodeBuddy CN 安装产物 `~/.codebuddy-server-cn/bin/stable-757a5b2f…/extensions/genie/out/extension/index.js`（21 MB，构建于 2026-09-20）逐段核查；与 2026-10-09 WorkBuddy 本机实测（§5.4）互相印证。
> **适用版本**：CodeBuddy CN 4.12.1（本机）；WorkBuddy 5.7.6（§5.4 实测）。
> **状态**：✅ 代码级坐实（用户级 skills 合并方向另有活证：本机 `~/.codebuddy/skills/hindsight-coding-agent` 在本会话装载可用）；WorkBuddy 侧两级目录的**装载**仍待 Mac 实测。
> **配套**：[`skill-ecosystem.md`](skill-ecosystem.md) §三·续（skills 双目录同源模型）。

**两者是同一套代码库的两个品牌**：bundle 内 38 处 `workbuddy` 引用；用户级目录名由 product 配置决定——`getBrandUserDataDirName()` 读 `getCurrentConfiguration().dataFolderName`，兜底 `.codebuddy`。本机 CN 安装的 `product.json` 为 `dataFolderName:".codebuddycn"` / `applicationName:"buddycn"`，但**实际生效目录仍是 `~/.codebuddy`**（活证：钩子 `settings.json`、skills、rules 注入均落在此且被读取）⇒ `getBrandUserDataDirName()` 与静态常量 `USER_DATA_DIR_NAME=".codebuddy"` 两套路径并存，**以静态常量路径为生效口径**（市场安装器 `userSkillsDir=join(homedir(),".codebuddy","skills")` 即此路径）。

| 谁读什么 | 用户级 | 工作区级 |
|---|---|---|
| CodeBuddy | `~/.codebuddy/rules`（✅ 坐实）、`~/.codebuddy/skills`（✅ 坐实）**+ `~/.workbuddy/skills` 合并**（✅ 代码级 + 活证） | `.codebuddy/rules`（canary 坐实）、`.codebuddy/skills`（✅ 代码级 + 本仓库实例在装） |
| WorkBuddy | `~/.workbuddy/rules`（🟡 同源模型推断，未实测）、`~/.workbuddy/skills`（🟡 同上）；`~/.workbuddy/settings.json` 已实测（§5.4） | `.codebuddy/rules`（✅ §5.4 实测坐实）、`.codebuddy/skills`（🟡 同源推断，未实测） |

- **skills 用户级合并是单向的**：`resolveUserSkillsDirs()` 仅当品牌目录名为 `.codebuddy` 时把 `.workbuddy` 加入合并集合 ⇒ CodeBuddy 读两家的用户级 skills，**WorkBuddy 只读自己的**（重名时「skipped in favor of earlier」）。
- **工作区级两家共享**：`getProjectSkillsDir()` / `projectBasePath` 均用静态常量 `WORKSPACE_DATA_DIR_NAME=".codebuddy"`（bundle 内仅此一个值）⇒ 与 rules 侧 §5.4 实测（WorkBuddy 读 `.codebuddy/rules`）同规律。
- rules 侧无 `.workbuddy` 并列逻辑（`userBasePath` 单目录）⇒ 用户级 rules **不合并**，两品牌各读各的。

**对 rulemux 的影响**：

- 用户级注入要覆盖两家 ⇒ rules 与 skills 都需写**两个**目录（`~/.codebuddy/…` + `~/.workbuddy/…`）；只写一个必然漏一家。
- 工作区级维持现状（`.codebuddy/rules` / `.codebuddy/skills` 一家写、两家读）。
- 用户级双写有受控重叠：rulemux 给两家写同名 skill，CodeBuddy 合并读两目录时重名去重（跳过后者），无害；清理时两个目录都要登记。
- WorkBuddy 用户级 skills/rules 目录仍待 Mac 实测（§5.4 只坐实了它的 settings.json 与工作区 rules）。

---

## 八、Google Antigravity（2026-12-21 源码级核实，2026-12-22 真机实测通过）

> **类型**：外部事实（上游 agent 侧）
> **适用版本**：language_server **2.42.0**（本机 `~/.gemini/antigravity/`）；App/CLI `agy`/IDE 三端共享同一套 customization 根
> **状态**：✅ **App/CLI 真机实测通过** —— 2026-12-22 在 language_server 2.42.0（SSH 远端 App）实测：工作区 `.agents/rules`（`trigger: always_on`）与 `.agents/skills`、用户级 `~/.gemini/config/skills` 均被会话加载，SessionStart hook 确实触发并写入（宿主日志 `command_hook_executor.go:168`），变化提示（`injectSteps`）按预期让模型先警示用户开新会话；同时实测 **会话开始先读规则快照、后跑 hook**，首次建目录当会话读不到、第二次会话才生效 ⇒ `SessionHint=true`。仍 🔴 未单独实测：IDE 用户级装载；registry `Verified=true`。
> **来源**：官方文档 `antigravity.google/docs/{customization-discovery,rules,skills,hooks,cli/gcli-migration}.md`（2026-12-21 抓取）+ 本机内置文档 `~/.gemini/antigravity/builtin/skills/agy-customizations/docs/{rules,hooks,skills,json_configs}.md`、`.../antigravity_guide/references/{app,cli,ide}.md`（2026-12-21）+ 本机 `~/.gemini/config/`、`~/.gemini/antigravity/` 目录实测 + 本机宿主日志 `/root/.antigravity-hub-server/data/ls-2.42.0.log`（2026-12-22 真机首测：hooks.json schema 解析错误，已修正）。
> **配套**：[`skill-ecosystem.md`](skill-ecosystem.md) §七（skills 目录，同批新增）· [`../../../ledger/worklog/202612/21-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill.md`](../../../ledger/worklog/202612/21-1503-0bf7-适配-gemini-与反重力两个-agent-并同步规则和-skill.md)

**产品面**：Antigravity 含 App（桌面）/ CLI（`agy`）/ IDE 三种壳，共享 customization 根：工作区 `.agents/`、全局 `~/.gemini/config/`。CLI 基于/继任 Gemini CLI，能迁移其旧配置，但**不是** Gemini CLI——hook 文件与 schema 都不同，不能合并成一个 adapter。

### 8.1 Rules（原生目录，Tier-1）

| 项 | 结论 |
|---|---|
| 工作区 | `<ws>/.agents/rules/*.md`，只扫一层（更深层需 `.agents/rules.json` 注册）；另有 `<dir>/AGENTS.md`、`<dir>/GEMINI.md`、`<dir>/.agents/AGENTS.md\|GEMINI.md`；legacy `.agent/rules` 也认 |
| 全局 | `~/.gemini/config/rules/*.md`（modular）；`~/.gemini/config/AGENTS.md\|GEMINI.md`、`~/.gemini/AGENTS.md\|GEMINI.md`（无需 frontmatter，始终生效） |
| frontmatter | `rules/*.md` **每个文件必须**有 YAML frontmatter 且 `trigger` ∈ `always_on`/`model_decision`/`glob`/`manual`；缺失或非法（含 camelCase `alwaysOn`）**静默丢弃**；推荐填 `description`。⇒ rulemux 不能复用 CodeBuddy 的 `alwaysApply:true` 头，必须前置 `trigger: always_on`（`internal/agents/registry.go` 的 `TriggerAlwaysOnFrontmatter`） |
| 热重载 | ❌ 不会：会话开始即读规则快照，早于 SessionStart hook（2026-12-22 真机实测 `mp-taro-kit`：hook 在同一会话写入 `.agents/rules`，该会话读不到，第二次会话才读到）⇒ `SessionHint=true`，`HintProtocol=antigravity-inject-steps`（输出 `injectSteps` 让模型提示用户开新会话） |
| 限制 | 单文件 24,000 字节截断；global + always_on 规则共享 20,000 token 预算，超出降级为路径指针 |
| 防重复加载 | 宿主把 rules 目录、`GEMINI.md`、`AGENTS.md`、全局 `~/.gemini/GEMINI.md` 等**累加**进上下文 ⇒ 同一份规则绝不能同时写进两种渠道；rulemux 只写 `.agents/rules` + `~/.gemini/config/rules`，**不写任何 GEMINI.md/AGENTS.md** |

### 8.2 Skills（工作区 + 用户级，双域）

| 面 | 结论 |
|---|---|
| 工作区 | `<ws>/.agents/skills/<name>/SKILL.md`，只扫一层、沿父目录到 repo root 也读；旧 `.agent/skills` 兼容；旧工作区 `.gemini/skills` **不再读**（迁移要求搬 `.agents/skills`） |
| 全局 App/CLI | `~/.gemini/config/skills/<name>/SKILL.md`（优先）+ `~/.agents/skills/<name>/SKILL.md`（低优先） |
| 全局 IDE | **只有** `~/.gemini/config/skills/<name>/SKILL.md`（+ legacy `~/.gemini/antigravity/skills/`）；**IDE 不读 `~/.agents/skills/` / `~/.gemini/skills/`** ⇒ 用户级只写 `~/.gemini/config/skills` 才能覆盖 IDE（本任务决策 2） |
| CLI 额外 | `~/.gemini/antigravity-cli/skills/`、`~/.gemini/skills/`（仅 CLI 最高优先级，App/IDE 不读） |
| frontmatter | `description` 必填，`name` 可选（缺省取目录名，推荐小写连字符），`disable-slash-command` 可选；未知字段预期忽略（🔴 待 canary） |
| 目录前缀 | `__rulemux__<name>/` 直接落顶层符合一层扫描；发现名取自 frontmatter（🔴 前缀不影响发现的待 canary 复核） |
| 生效时机 | 会话开始加载（早于 SessionStart hook）；hook 在会话开始后新落盘的 skills 当会话读不到的问题未单独实测（🔴）；CLI 新增/改动 skills 需 `/skills reload` 或新会话 |

### 8.3 Hooks（只作 sync 触发器，不是规则投递通道）

| 项 | 结论 |
|---|---|
| 落点 | 全局 `~/.gemini/config/hooks.json`；工作区 `.agents/hooks.json` 在 Restricted Mode 未信任工作区会被 block ⇒ 不选；插件自带 `hooks.json`。`~/.gemini/antigravity-cli/settings.json` 里的 hooks **不加载** |
| schema | **顶层是「hook 名 → 事件配置」map**，不是 Claude 的 `hooks` 嵌套；`SessionStart`/`PreInvocation`/`PostInvocation`/`Stop` 为**扁平 handler 数组** `{type:"command",command,timeout}`；只有 `PreToolUse`/`PostToolUse` 用 `{matcher,hooks:[...]}` 分组 ⇒ rulemux 的 `Style="antigravity"` 写命名 hook `"rulemux": {"SessionStart": [...]}`，保留文件里其它 hook 名（如 Hindsight）。**2026-12-22 真机实证**：缺这层 hook 名、把 `SessionStart` 直接挂顶层时，宿主日志报 `hooks.go:394 Failed to parse hooks file … json: cannot unmarshal array into Go struct field .SessionStart of type hookspec.Spec`，整份配置被丢弃、hook 从未触发（已修复，见 `internal/hooks/install.go` 的 `antigravityHookName`） |
| 输入 | stdin camelCase：`cwd`、`workspacePaths`、`conversationId`、`transcriptPath`、`hookEventName`；**hook 进程 cwd = hooks.json 所在目录**（`~/.gemini/config`），必须用载荷 `cwd`/`workspacePaths` 定位工作区（`internal/cmd/flags.go` 的 `hookWorkspace`） |
| 输出 | `SessionStart` 输出 `{"injectSteps":[{"systemMessage":{"systemMessage":"..."}}]}`；未知顶层键（如 `hookSpecificOutput`/`additionalContext`）会 protojson 解析失败并 fail open；无变化时 stdout 为空（2026-12-22 真机 hook 正常执行、无解析报错） |
| 执行 | `command` 经 `sh -c`（Windows `cmd /c`）；默认 timeout 30 秒（rulemux 写入 `timeout:30`）；失败 fail open |
| 注入事件 | `PreInvocation` 可注入，但原生 rules 目录已满足 ⇒ **不需要**用 hook 注入规则 |

### 8.4 与 Gemini CLI 的关系

Antigravity 与 Gemini CLI 是**两个独立客户端**：名字、hook 文件（`~/.gemini/config/hooks.json` vs `~/.gemini/settings.json`）、hook schema（顶层扁平 vs `hooks` 嵌套）、规则投递（Tier-1 目录 vs Tier-2 注入）都不同。唯一可复用的是 skills 内容源与工作区 `.agents/skills/`（两边都读）。**本任务（2026-12-22 收窄）只做 Antigravity，Gemini CLI 已移除**；本节事实保留供将来。
