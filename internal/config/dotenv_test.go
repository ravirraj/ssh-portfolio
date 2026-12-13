package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	t.Run("missing file is a no-op", func(t *testing.T) {
		LoadDotEnv(filepath.Join(t.TempDir(), "nonexistent.env"))
	})

	t.Run("parses entries and preserves existing env", func(t *testing.T) {
		dir := t.TempDir()
		envPath := filepath.Join(dir, ".env")
		content := `
# Comment line
   # Indented comment

PLAIN_KEY=plain_value
DOUBLE_QUOTED="quoted value"
SINGLE_QUOTED='single value'
WITH_EQUALS=abc=def==ghi
EXISTING_KEY=from_file
MALFORMED_LINE_WITHOUT_EQUALS
=empty_key_ignored
   SPACED_KEY  =   spaced_val  
`
		if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
			t.Fatalf("write .env: %v", err)
		}

		t.Setenv("EXISTING_KEY", "already_set")
		t.Setenv("PLAIN_KEY", "")
		t.Setenv("DOUBLE_QUOTED", "")
		t.Setenv("SINGLE_QUOTED", "")
		t.Setenv("WITH_EQUALS", "")
		t.Setenv("SPACED_KEY", "")

		LoadDotEnv(envPath)

		cases := map[string]string{
			"EXISTING_KEY":  "already_set",
			"PLAIN_KEY":     "plain_value",
			"DOUBLE_QUOTED": "quoted value",
			"SINGLE_QUOTED": "single value",
			"WITH_EQUALS":   "abc=def==ghi",
			"SPACED_KEY":    "spaced_val",
		}
		for k, want := range cases {
			if got := os.Getenv(k); got != want {
				t.Errorf("%s = %q, want %q", k, got, want)
			}
		}
		if got := os.Getenv("MALFORMED_LINE_WITHOUT_EQUALS"); got != "" {
			t.Errorf("unexpected env for malformed line: %q", got)
		}
	})
}
