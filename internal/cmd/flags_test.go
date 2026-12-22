package cmd

import (
	"os"
	"testing"

	"github.com/cq-guojia/rulemux/internal/agents"
)

// TestParseAgentsRejectsUnverified 校验安装开关：未验证的 agent 被拒绝。
func TestParseAgentsRejectsUnverified(t *testing.T) {
	for _, arg := range []string{"codex", "claude", "opencode", "claude,codex"} {
		if _, err := parseAgents(arg); err == nil {
			t.Fatalf("未验证的 agent %q 应被拒绝", arg)
		}
	}
}

// TestParseAgentsAcceptsVerified 校验已验证的 agent 可正常解析（含多个）。
func TestParseAgentsAcceptsVerified(t *testing.T) {
	got, err := parseAgents("codebuddy")
	if err != nil {
		t.Fatalf("codebuddy 应可装: %v", err)
	}
	if len(got) != 1 || got[0].ID != "codebuddy" {
		t.Fatalf("解析结果错误: %+v", got)
	}

	// codebuddy 与 workbuddy 已是两条独立 agent（各有自己的目录与钩子文件），
	// 并列时解析为两个不同条目，不再去重合并。
	got, err = parseAgents("codebuddy,workbuddy")
	if err != nil {
		t.Fatalf("codebuddy,workbuddy 应可装: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("两个独立 agent 不应被合并: %+v", got)
	}
	ids := map[string]bool{}
	for _, a := range got {
		ids[a.ID] = true
	}
	if !ids["codebuddy"] || !ids["workbuddy"] {
		t.Fatalf("codebuddy 与 workbuddy 都应出现: %+v", got)
	}

	// 单独写 workbuddy 解析为独立的 workbuddy 条目（不再是 codebuddy 别名）。
	got, err = parseAgents("workbuddy")
	if err != nil {
		t.Fatalf("workbuddy 应可装: %v", err)
	}
	if len(got) != 1 || got[0].ID != "workbuddy" {
		t.Fatalf("workbuddy 应解析为独立 ID workbuddy: %+v", got)
	}

	// trae 经 2026-10-09 canary 坐实，现已可装（安装目录 + .trae/rules 规则目录均实测通过）。
	got, err = parseAgents("trae")
	if err != nil {
		t.Fatalf("trae 应可装（2026-10-09 canary 已坐实）: %v", err)
	}
	if len(got) != 1 || got[0].ID != "trae" {
		t.Fatalf("trae 应解析为独立 ID trae: %+v", got)
	}
}

// TestParseAgentsUnknown 校验未知 agent 仍报错。
func TestParseAgentsUnknown(t *testing.T) {
	if _, err := parseAgents("nope"); err == nil {
		t.Fatal("未知 agent 应报错")
	}
}

// TestHookWorkspaceWorkspacePaths 校验 Antigravity camelCase workspacePaths 兜底。
func TestHookWorkspaceWorkspacePaths(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	payload := `{"workspacePaths":["/workspace/anti"],"hookEventName":"SessionStart"}`
	if _, err := w.WriteString(payload); err != nil {
		t.Fatal(err)
	}
	w.Close()
	old := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = old }()
	ws, ok := hookWorkspace()
	if !ok || ws != "/workspace/anti" {
		t.Fatalf("hookWorkspace = %q,%v want /workspace/anti,true", ws, ok)
	}
}

// TestFrontmatterFor 校验按 agent 选 frontmatter 头。
func TestFrontmatterFor(t *testing.T) {
	a, _ := agents.Get("antigravity")
	if got := frontmatterFor(a); got != agents.TriggerAlwaysOnFrontmatter {
		t.Errorf("antigravity frontmatter = %q, want trigger: always_on", got)
	}
	cb, _ := agents.Get("codebuddy")
	if got := frontmatterFor(cb); got == "" {
		t.Error("codebuddy should get a frontmatter header")
	}
	tr, _ := agents.Get("trae")
	if got := frontmatterFor(tr); got != "" {
		t.Errorf("trae frontmatter should be empty, got %q", got)
	}
}
