// Package scripts tests the shell scripts in this directory.
package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLoadEnv(t *testing.T) {
	t.Parallel()
	script, err := filepath.Abs("load-env.sh")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		file string // no .env when empty
		env  []string
		want string
	}{
		{name: "no file", want: "default"},
		{name: "value", file: "URL=postgres://u:p@h/db?a=b&c=d\n", want: "postgres://u:p@h/db?a=b&c=d"},
		{name: "empty value keeps the default", file: "URL=\n", want: "default"},
		{name: "comment", file: "# URL=no\n#URL=no\n", want: "default"},
		{name: "last line without a newline", file: "OTHER=1\nURL=yes", want: "yes"},
		{name: "windows line ending", file: "URL=yes\r\n", want: "yes"},
		{name: "quotes", file: "URL=\"a b\"\n", want: "a b"},
		{name: "environment wins", file: "URL=file\n", env: []string{"URL=shell"}, want: "shell"},
		{name: "empty environment does not win", file: "URL=file\n", env: []string{"URL="}, want: "file"},
		{name: "value is not run", file: "URL=$(echo ran)`echo ran`\n", want: "$(echo ran)`echo ran`"},
		{name: "only blank lines", file: "\n  \n\n", want: "default"},
		{name: "export prefix", file: "export URL=yes\n", want: "yes"},
		{name: "comment after a value", file: "URL=yes # no\n", want: "yes"},
		{name: "comment after an empty value", file: "URL= # no\n", want: "default"},
		{name: "comment after quotes", file: "URL=\"a # b\" # no\n", want: "a # b"},
		{name: "hash inside a value", file: "URL=http://h/#a\n", want: "http://h/#a"},
		{name: "last duplicate wins", file: "URL=first\nURL=second\n", want: "second"},
		{name: "empty last duplicate keeps the default", file: "URL=first\nURL=\n", want: "default"},
		{name: "environment wins over duplicates", file: "URL=first\nURL=second\n", env: []string{"URL=shell"}, want: "shell"},
		{name: "invalid names are skipped", file: "a b=1\nX;echo=1\n1A=1\n=1\nURL=yes\n", want: "yes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if tt.file != "" {
				if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(tt.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("sh", "-euc", `. "$1"; sh -c 'printf %s "${URL:-default}"'`, "sh", script)
			cmd.Dir = dir
			cmd.Env = append([]string{"PATH=" + os.Getenv("PATH")}, tt.env...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("load-env.sh: %v\n%s", err, out)
			}
			if string(out) != tt.want {
				t.Errorf("URL = %q, want %q", out, tt.want)
			}
		})
	}
}
