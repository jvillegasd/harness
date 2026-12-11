package changemap

import (
	"strings"
	"testing"
)

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func TestTierOrder(t *testing.T) {
	want := []Tier{Mechanical, TestsDocs, Structural, Behavioral, Critical}
	if len(Tiers) != len(want) {
		t.Fatalf("Tiers = %v, want %v", Tiers, want)
	}
	for i, tier := range want {
		if Tiers[i] != tier {
			t.Fatalf("Tiers[%d] = %q, want %q", i, Tiers[i], tier)
		}
		if i > 0 && Tiers[i].Rank() <= Tiers[i-1].Rank() {
			t.Errorf("%q does not rank above %q", Tiers[i], Tiers[i-1])
		}
	}
}

func TestClassify(t *testing.T) {
	cfg := Config{CriticalPaths: []string{"POLICY.md", "clients/**", "internal/install/**"}}
	cases := []struct {
		path string
		want Tier

		reason string
	}{

		{"POLICY.md", Critical, "POLICY.md"},
		{"clients/claude/settings.json", Critical, "clients/**"},
		{"internal/install/install.go", Critical, "internal/install/**"},

		{".github/workflows/ci.yml", Critical, ".github/workflows/**"},
		{"db/migrations/001_init.go", Critical, "**/migrations/**"},
		{"schema/up.sql", Critical, "**/*.sql"},
		{"Dockerfile", Critical, "**/Dockerfile"},
		{"svc/api/Dockerfile", Critical, "**/Dockerfile"},
		{"Dockerfile.prod", Critical, "**/Dockerfile.*"},
		{"svc/api/Dockerfile.dev", Critical, "**/Dockerfile.*"},
		{"docker-compose.yml", Critical, "**/docker-compose*.yml"},
		{"deploy/docker-compose.override.yml", Critical, "**/docker-compose*.yml"},
		{"prisma/schema.prisma", Critical, "**/*.prisma"},
		{".gitlab-ci.yml", Critical, "**/.gitlab-ci.yml"},
		{"helm/chart/values.yaml", Critical, "**/helm/**"},
		{"k8s/deploy.yaml", Critical, "**/k8s/**"},
		{"CODEOWNERS", Critical, "**/CODEOWNERS"},
		{"app/auth/login.go", Critical, "**/auth/**"},
		{"lib/security/policy.go", Critical, "**/security/**"},
		{"infra/main.tf", Critical, "**/*.tf"},

		{"go.sum", Mechanical, "lockfile"},
		{"web/package-lock.json", Mechanical, "lockfile"},
		{"yarn.lock", Mechanical, "lockfile"},
		{"pnpm-lock.yaml", Mechanical, "lockfile"},
		{"Cargo.lock", Mechanical, "lockfile"},
		{"poetry.lock", Mechanical, "lockfile"},
		{"uv.lock", Mechanical, "lockfile"},
		{"Gemfile.lock", Mechanical, "lockfile"},
		{"composer.lock", Mechanical, "lockfile"},
		{"api/service.pb.go", Mechanical, "generated"},
		{"x/models_gen.go", Mechanical, "generated"},
		{"x/schema.gen.ts", Mechanical, "generated"},
		{"x/types_generated.go", Mechanical, "generated"},

		{"internal/a/a_test.go", TestsDocs, "test"},
		{"web/app.test.ts", TestsDocs, "test"},
		{"web/app.spec.js", TestsDocs, "test"},
		{"pkg/test/helper.go", TestsDocs, "test"},
		{"pkg/tests/helper.go", TestsDocs, "test"},
		{"web/__tests__/a.js", TestsDocs, "test"},
		{"cmd/harness/testdata/a.golden", TestsDocs, "test"},
		{"pkg/test_foo.py", TestsDocs, "test"},
		{"pkg/foo_test.py", TestsDocs, "test"},
		{"spec/foo_spec.rb", TestsDocs, "test"},
		{"src/FooTest.java", TestsDocs, "test"},
		{"src/FooTest.kt", TestsDocs, "test"},
		{"Tests/FooTests.swift", TestsDocs, "test"},
		{"README.md", TestsDocs, "doc"},
		{"notes/a.mdx", TestsDocs, "doc"},
		{"notes/a.rst", TestsDocs, "doc"},
		{"notes/a.txt", TestsDocs, "doc"},
		{"docs/agents/tasks/x.json", TestsDocs, "doc"},

		{"skills/x/SKILL.md", Structural, "agent instruction"},
		{"skills/x/references/notes.md", Structural, "agent instruction"},
		{"skills/x/scripts/run_test.go", TestsDocs, "test"},
		{"skills/x/scripts/test/cli.test.ts", TestsDocs, "test"},
		{"skills/x/scripts/run.go", Structural, "no deterministic signal"},
		{"skills/x/assets/workflow.yml", Structural, "no deterministic signal"},
		{".claude/rules/style.md", Structural, "agent instruction"},
		{".agents/config/rules.md", Structural, "agent instruction"},
		{".agents/skills/x/SKILL.md", Structural, "agent instruction"},
		{"skills-lock.json", Critical, "skills-lock.json"},
		{"roles/executor.md", Structural, "agent instruction"},
		{"elsewhere/SKILL.md", Structural, "agent instruction"},
		{"docs/agents/harness.json", Critical, "docs/agents/harness.json"},
		{"AGENTS.md", Structural, "agent instruction"},
		{"sub/AGENTS.md", Structural, "agent instruction"},
		{"CLAUDE.md", Structural, "agent instruction"},

		{"internal/a/a.go", Structural, "no deterministic signal; judge whether behavior changes"},
		{"main.go", Structural, "no deterministic signal; judge whether behavior changes"},

		{"internal/skills/guards_test.go", TestsDocs, "test"},
	}
	for _, c := range cases {
		got := Classify(c.path, cfg)
		if got.Tier != c.want || !contains(got.Reason, c.reason) {
			t.Errorf("Classify(%q) = {%s, %q}, want tier %s with reason containing %q", c.path, got.Tier, got.Reason, c.want, c.reason)
		}
	}
}

func TestClassifyPrecedence(t *testing.T) {
	cfg := Config{
		CriticalPaths: []string{"go.sum", "docs/**", "skills/land/**", "**/*_test.go"},
		Locked: []Lock{
			{Dir: "skills/vendored", Name: "vendored", Source: "o/r", Verified: true, Hashed: map[string]bool{"SKILL.md": true, "scripts/run.go": true}},
			{Dir: "skills/land", Name: "land", Source: "o/r", Verified: true, Hashed: map[string]bool{"scripts/a.go": true}},
		},
	}
	cases := []struct {
		path string
		want Tier
	}{
		{"go.sum", Critical},
		{"docs/readme.md", Critical},
		{"skills/land/SKILL.md", Critical},
		{"internal/a/a_test.go", Critical},
		{"db/migrations/a_test.go", Critical},
		{"db/migrations/go.sum", Critical},
		{"queries/schema_gen.sql", Critical},
		{"test/api.pb.go", Mechanical},
		{"docs/package-lock.json", Critical},
		{"tests/yarn.lock", Mechanical},
		{"skills/x/yarn.lock", Mechanical},
		{"skills/x/api.pb.go", Mechanical},
		{"skills/x/notes.md", Structural},
		{"roles/a/tests/case.txt", Structural},
		{"skills/vendored/SKILL.md", Mechanical},
		{"skills/vendored/scripts/run.go", Mechanical},
		{"skills/vendored/__pycache__/x.pyc", Structural},
		{"skills/land/scripts/a.go", Critical},
	}
	for _, c := range cases {
		if got := Classify(c.path, cfg).Tier; got != c.want {
			t.Errorf("Classify(%q) = %s, want %s", c.path, got, c.want)
		}
	}
}

func TestMechanicalOnlyFromRules(t *testing.T) {
	cfg := Config{Locked: []Lock{
		{Dir: "skills/edited", Name: "edited", Source: "o/r"},
		{Dir: "skills/verified", Name: "verified", Source: "o/r", Verified: true, Hashed: map[string]bool{"SKILL.md": true}},
	}}
	for _, path := range []string{"a.go", "a.lock", "lock.json", "go.mod", "gen.go", "a.pb.gox", "x/generated/a.go", "README.md", "a.sum", "skills/edited/SKILL.md", "skills/edited/run.go", "skills/verified/__pycache__/x.pyc", "skills/verified/.git/config", "skills/verified/extra.md"} {
		if got := Classify(path, cfg).Tier; got == Mechanical {
			t.Errorf("Classify(%q) = mechanical without a deterministic rule", path)
		}
	}
}

func TestLockedBodiesCollapse(t *testing.T) {
	cfg := Config{
		CriticalPaths: []string{"skills/vendored/hook.sh"},
		Locked: []Lock{
			{Dir: "skills/vendored", Name: "vendored", Source: "owner/repo", Verified: true, Hashed: map[string]bool{"SKILL.md": true, "a/b.ts": true, "hook.sh": true}},
			{Dir: "skills/edited", Name: "edited", Source: "owner/repo"},
		},
	}
	changes := Changes{Files: []string{"skills/vendored/SKILL.md", "skills/vendored/a/b.ts", "skills/vendored/hook.sh", "skills/vendored-other/x.md", "skills-lock.json", "main.go", "skills/edited/a_test.go"}}
	report := Build(changes, cfg)
	byPath := map[string]File{}
	for _, f := range report.Files {
		byPath[f.Path] = f
	}
	group, ok := byPath["skills/vendored/"]
	if !ok || group.Tier != Mechanical || group.Files != 2 || !contains(group.Reason, "owner/repo") {
		t.Fatalf("locked group = %+v, want one mechanical entry for 2 files naming owner/repo; report %+v", group, report.Files)
	}
	if byPath["skills/vendored/hook.sh"].Tier != Critical {
		t.Errorf("configured critical file inside a locked body was not critical: %+v", report.Files)
	}
	if byPath["skills/vendored-other/x.md"].Tier != Structural || byPath["skills-lock.json"].Tier != Critical {
		t.Errorf("a sibling prefix was collapsed or the lock file was not critical: %+v", report.Files)
	}
	if edited := byPath["skills/edited/a_test.go"]; edited.Tier != Structural || !contains(edited.Reason, "does not match its lock hash") {
		t.Errorf("an edited locked body was not raised and named: %+v", edited)
	}
	if report.Totals[Mechanical] != 1 || len(report.Files) != 6 {
		t.Errorf("totals %v over %d entries, want one mechanical entry among 6", report.Totals, len(report.Files))
	}
	if !contains(report.Text(), "2 files: locked body vendored") {
		t.Errorf("text output does not name the file count:\n%s", report.Text())
	}
}
