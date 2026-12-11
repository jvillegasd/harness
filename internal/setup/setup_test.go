package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mkdir(t *testing.T, root string, parts ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(append([]string{root}, parts...)...), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestProposeCriticalPathsFromRepositoryDirectories(t *testing.T) {
	root := t.TempDir()
	for _, dir := range [][]string{
		{"auth"},
		{"internal", "payments"},
		{"k8s"},
		{"node_modules", "auth"},
		{".hidden", "terraform"},
		{"docs", "agents"},
	} {
		mkdir(t, root, dir...)
	}
	got := ProposeCriticalPaths(root)
	want := []string{"auth/**", "internal/payments/**", "k8s/**"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProposeCriticalPaths = %v, want %v (dependencies and hidden dirs stay out)", got, want)
	}
}

func TestMergeCriticalPathsKeepsExistingEntriesAndDeduplicates(t *testing.T) {
	root := t.TempDir()
	mkdir(t, root, "infra")
	doc := map[string]json.RawMessage{"criticalPaths": json.RawMessage(`["keep/**", "infra/**"]`)}
	got, err := mergeCriticalPaths(doc, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"keep/**", "infra/**"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("mergeCriticalPaths = %v, want %v", got, want)
	}
}

func TestMergeCriticalPathsRejectsAnInvalidGlob(t *testing.T) {
	root := t.TempDir()
	for _, body := range []string{`["ok/**", "/absolute"]`, `["ok/**", ""]`, `"not-an-array"`, `null`} {
		doc := map[string]json.RawMessage{"criticalPaths": json.RawMessage(body)}
		if _, err := mergeCriticalPaths(doc, root); err == nil || !strings.Contains(err.Error(), "criticalPaths") {
			t.Errorf("mergeCriticalPaths(%s) = %v, want a criticalPaths error", body, err)
		}
	}
}
