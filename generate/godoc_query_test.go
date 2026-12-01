package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIncludeQueryInGodoc(t *testing.T) {
	dir := t.TempDir()
	schemaPath := filepath.Join(dir, "schema.graphql")
	queryPath := filepath.Join(dir, "query.graphql")
	outPath := filepath.Join(dir, "generated.go")

	if err := os.WriteFile(schemaPath, []byte("type Query { hello: String! }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(queryPath, []byte("query Hello {\n  hello\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &Config{
		Package:             "example",
		Generated:           outPath,
		Schema:              StringList{schemaPath},
		Operations:          StringList{queryPath},
		IncludeQueryInGodoc: true,
	}
	if err := cfg.ValidateAndFillDefaults(dir); err != nil {
		t.Fatalf("ValidateAndFillDefaults: %v", err)
	}

	files, err := Generate(cfg)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	content := string(files[outPath])
	if !strings.Contains(content, "// Query:") {
		t.Errorf("expected generated GoDoc to contain '// Query:', got:\n%s", content)
	}
	if !strings.Contains(content, "//\tquery Hello {") {
		t.Errorf("expected generated GoDoc to contain '//\tquery Hello {', got:\n%s", content)
	}
}
