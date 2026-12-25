package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestResolveBaseDirs(t *testing.T) {
	home := filepath.FromSlash("/home/alice")
	def := filepath.Join(home, ".claude")
	second := filepath.Join(home, ".claude-2")

	tests := []struct {
		name       string
		flagDir    string
		configured []string
		want       []string
	}{
		{"default", "", nil, []string{def}},
		{"config expands home", "", []string{"~/.claude", "~/.claude-2"}, []string{def, second}},
		{"flag replaces config", second, []string{"~/.claude", "~/.claude-2"}, []string{second}},
		{"same dir listed twice", "", []string{"~/.claude", "~/.claude/", def}, []string{def}},
		{"empty entries fall back to default", "", []string{""}, []string{def}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveBaseDirs(tt.flagDir, tt.configured, home); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseLogs_MultipleBaseDirs(t *testing.T) {
	model := "claude-opus-4-6"
	shared := makeRecordWithSpeed("req_shared", model, ts(0, 0), 100, 10, "")
	a := setupProject(t, "app", []string{shared, makeRecordWithSpeed("req_a", model, ts(0, 0), 100, 10, "")})
	b := setupProject(t, "app", []string{shared, makeRecordWithSpeed("req_b", model, ts(0, 0), 100, 10, "")})
	missing := filepath.Join(t.TempDir(), "gone")

	data, err := parseLogs([]string{a, missing, b}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	assertInt(t, "TotalFiles", data.TotalFiles, 2)
	assertInt(t, "TotalRecords", data.TotalRecords, 3)
	assertInt(t, "projects", len(data.ProjectUsage), 1)
	assertInt(t, "app requests", data.ProjectUsage["app"][model].Requests, 3)
}

func TestParseLogs_ProjectFilterPicksOneProjectAcrossBaseDirs(t *testing.T) {
	model := "claude-opus-4-6"
	a := setupProject(t, "app-backend", []string{makeRecordWithSpeed("req_a", model, ts(0, 0), 100, 10, "")})
	b := setupProject(t, "app", []string{makeRecordWithSpeed("req_b", model, ts(0, 0), 100, 10, "")})

	data, err := parseLogs([]string{a, b}, 0, "app")
	if err != nil {
		t.Fatal(err)
	}
	assertInt(t, "TotalRecords", data.TotalRecords, 1)
	if data.ProjectUsage["app"] == nil {
		t.Errorf("expected only project app, got %v", data.ProjectUsage)
	}
}

func TestParseTools_MultipleBaseDirs(t *testing.T) {
	line := func(id string) string {
		return `{"type":"assistant","timestamp":"` + ts(0, 0) + `","message":{"role":"assistant","content":[{"type":"tool_use","id":"` + id + `","name":"Read","input":{}}]}}`
	}
	a := setupProject(t, "app", []string{line("toolu_shared"), line("toolu_a")})
	b := setupProject(t, "app", []string{line("toolu_shared"), line("toolu_b")})

	result, err := parseTools([]string{a, b}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	assertInt(t, "Read", result.ToolCounts["Read"], 3)
}

func TestParseTools_CopiedSessionCountsOnce(t *testing.T) {
	lines := []string{
		`{"type":"assistant","timestamp":"2026-02-15T10:00:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"toolu_1","name":"Agent","input":{"subagent_type":"Explore"}}]}}`,
		`{"type":"user","timestamp":"2026-02-15T10:01:00Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","is_error":true}]}}`,
	}
	a := setupProject(t, "app", lines)
	b := setupProject(t, "app", lines)

	result, err := parseTools([]string{a, b}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	assertInt(t, "invocations", result.ToolCounts["Agent"], 1)
	assertInt(t, "errors", result.ToolErrors["Agent"], 1)
	if got := result.AgentTotalTime["Explore"]; got != time.Minute {
		t.Errorf("agent time = %v, want 1m", got)
	}
}

func TestParseLogs_SymlinkedProjectsDir(t *testing.T) {
	model := "claude-opus-4-6"
	a := setupProject(t, "app", []string{makeRecordWithSpeed("req_a", model, ts(0, 0), 100, 10, "")})
	b := setupProject(t, "app", []string{makeRecordWithSpeed("req_b", model, ts(0, 0), 100, 10, "")})
	linked := t.TempDir()
	if err := os.Symlink(filepath.Join(b, "projects"), filepath.Join(linked, "projects")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	for _, dirs := range [][]string{{a, linked}, {a, linked, b}} {
		data, err := parseLogs(dirs, 0, "")
		if err != nil {
			t.Fatal(err)
		}
		assertInt(t, "TotalRecords", data.TotalRecords, 2)
		assertInt(t, "TotalFiles", data.TotalFiles, 2)
	}
}

func TestComputeCosts_TodaySumsBaseDirs(t *testing.T) {
	applyTestPricing(t, fixturePricingJSON)
	model := "claude-opus-4-6"
	a := setupProject(t, "app", []string{makeRecordWithSpeed("req_a", model, ts(0, 0), 100_000, 0, "")})
	b := setupProject(t, "app", []string{makeRecordWithSpeed("req_b", model, ts(0, 0), 100_000, 0, "")})

	s := computeCosts(&StatuslineInput{}, []string{"today_cost"}, []string{a, b})
	if s.TodayCost < 1.99 || s.TodayCost > 2.01 {
		t.Errorf("TodayCost = %f, want 2", s.TodayCost)
	}
}

func TestSaveCurrencyConfigKeepsBaseDirs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goccc.json")
	want := []string{"~/.claude", "~/.claude-2"}
	saveCurrencyConfig(path, CurrencyConfig{Currency: "EUR", BaseDirs: want})
	if got := loadCurrencyConfig(path).BaseDirs; !slices.Equal(got, want) {
		t.Errorf("BaseDirs = %v, want %v", got, want)
	}
}

func TestSessionClaudeDir(t *testing.T) {
	second := filepath.Join("home", ".claude-2")
	if got := sessionClaudeDir(filepath.Join(second, "projects", "-app", "s.jsonl"), "fallback"); got != second {
		t.Errorf("got %q, want %q", got, second)
	}
	if got := sessionClaudeDir("", "fallback"); got != "fallback" {
		t.Errorf("got %q, want fallback", got)
	}
}

func TestDetectMCPs_ConfigDirHasItsOwnClaudeJSON(t *testing.T) {
	home := t.TempDir()
	second := filepath.Join(home, ".claude-2")
	if err := os.MkdirAll(second, 0755); err != nil {
		t.Fatal(err)
	}
	for path, server := range map[string]string{
		filepath.Join(home, ".claude.json"):   "first",
		filepath.Join(second, ".claude.json"): "second",
	} {
		if err := os.WriteFile(path, []byte(`{"mcpServers":{"`+server+`":{}}}`), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if got := detectMCPs(second, ""); !slices.Equal(got, []string{"second"}) {
		t.Errorf("got %v, want [second]", got)
	}
	if got := detectMCPs(filepath.Join(home, ".claude"), ""); !slices.Equal(got, []string{"first"}) {
		t.Errorf("got %v, want [first]", got)
	}
}
