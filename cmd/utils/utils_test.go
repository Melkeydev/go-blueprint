package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateModuleName(t *testing.T) {
	passTestCases := []string{
		"github.com/user/project",
		"github.com/user/projec1-hyphen",
		"github.com/user/projecT_under_Score",
		"github.com/user/project.hyphen3",
		"project",
		"ProJEct",
		"PRo_45-.4Jc",
		"PRo_/4J/c",
	}
	for _, testCase := range passTestCases {
		ok := ValidateModuleName(testCase)
		if !ok {
			t.Errorf("testing:%s expected:true got:%v", testCase, ok)
		}
	}

	failTestCases := []string{
		"",
		"/",
		".",
		"//",
		"/project",
		"ProJEct/",
		"PRo_$4Jc",
		"PRo_@J/c",
	}
	for _, testCase := range failTestCases {
		ok := ValidateModuleName(testCase)
		if ok {
			t.Errorf("testing:%s expected:false got:%v", testCase, ok)
		}
	}
}

func TestGeRootDir(t *testing.T) {
	testCases := map[string]string{
		"github.com/user/pro-ject": "pro-ject",
		"pro-ject":                 "pro-ject",
		"/":                        "",
		"":                         "",
		"//":                       "",
		"@":                        "@",
	}

	for intput, output := range testCases {
		rootDir := GetRootDir(intput)
		if rootDir != output {
			t.Errorf("testing:%s expected:%s got:%s", intput, output, rootDir)
		}
	}
}

func TestGoGetPackageBatchesInvocations(t *testing.T) {
	binDir := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "calls.log")
	fakeGo := filepath.Join(binDir, "go")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"" + logFile + "\"\n"
	if err := os.WriteFile(fakeGo, []byte(script), 0o755); err != nil {
		t.Fatalf("failed to write fake go script: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	if err := GoGetPackage(t.TempDir(), nil); err != nil {
		t.Fatalf("GoGetPackage(nil) returned error: %v", err)
	}
	if _, err := os.Stat(logFile); !os.IsNotExist(err) {
		t.Fatalf("expected no invocation for empty package slice, stat err=%v", err)
	}

	pkgs := []string{"example.com/a", "example.com/b", "example.com/c"}
	if err := GoGetPackage(t.TempDir(), pkgs); err != nil {
		t.Fatalf("GoGetPackage returned error: %v", err)
	}
	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("failed to read call log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 batched go invocation, got %d: %v", len(lines), lines)
	}
	want := "get -u example.com/a example.com/b example.com/c"
	if lines[0] != want {
		t.Fatalf("unexpected args: got %q want %q", lines[0], want)
	}
}
