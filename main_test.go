package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateRequired(t *testing.T) {
	tests := []struct {
		name    string
		field   string
		value   string
		wantErr bool
	}{
		{name: "ok", field: "name", value: "test"},
		{name: "spaces only", field: "name", value: "   ", wantErr: true},
		{name: "empty", field: "user", value: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRequired(tt.field, tt.value)
			if tt.wantErr && err == nil {
				t.Fatalf("validateRequired(%q, %q) = nil, want error", tt.field, tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateRequired(%q, %q) = %v, want nil", tt.field, tt.value, err)
			}
		})
	}
}

func TestValidateProfileName(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "ok", value: "test"},
		{name: "empty", value: "", wantErr: true},
		{name: "spaces", value: "   ", wantErr: true},
		{name: "path slash", value: "foo/bar", wantErr: true},
		{name: "windows slash", value: "foo\\bar", wantErr: true},
		{name: "double dot", value: "foo..bar", wantErr: true},
		{name: "dot", value: ".", wantErr: true},
		{name: "dot dot", value: "..", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProfileName(tt.value)
			if tt.wantErr && err == nil {
				t.Fatalf("validateProfileName(%q) = nil, want error", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateProfileName(%q) = %v, want nil", tt.value, err)
			}
		})
	}
}

func TestWriteAndReadProfileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.yaml")
	want := Profile{User: "example", Project: "new-project"}

	if err := writeProfile(path, want); err != nil {
		t.Fatalf("writeProfile() error = %v", err)
	}

	got, err := readProfile(path)
	if err != nil {
		t.Fatalf("readProfile() error = %v", err)
	}
	if got != want {
		t.Fatalf("readProfile() = %+v, want %+v", got, want)
	}
}

func TestFindProfilePath(t *testing.T) {
	dir := t.TempDir()
	withChdir(t, dir, func() {
		if err := os.WriteFile("test.yml", []byte("user: example\nproject: new-project\n"), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}

		got, err := findProfilePath("test")
		if err != nil {
			t.Fatalf("findProfilePath() error = %v", err)
		}
		if got != "test.yml" {
			t.Fatalf("findProfilePath() = %q, want %q", got, "test.yml")
		}
	})
}

func TestRunProfileLifecycle(t *testing.T) {
	dir := t.TempDir()
	withChdir(t, dir, func() {
		stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}

		if code := run([]string{"profile", "create", "--name=test", "--user=example", "--project=new-project"}, stdout, stderr); code != 0 {
			t.Fatalf("create exit code = %d, stderr=%q", code, stderr.String())
		}
		if got := stdout.String(); !strings.Contains(got, `profile "test" created in test.yaml`) {
			t.Fatalf("create stdout = %q", got)
		}
		if _, err := os.Stat("test.yaml"); err != nil {
			t.Fatalf("expected test.yaml to exist: %v", err)
		}

		stdout.Reset()
		stderr.Reset()

		if code := run([]string{"profile", "get", "--name=test"}, stdout, stderr); code != 0 {
			t.Fatalf("get exit code = %d, stderr=%q", code, stderr.String())
		}
		if got := stdout.String(); !strings.Contains(got, "name: test") || !strings.Contains(got, "user: example") || !strings.Contains(got, "project: new-project") {
			t.Fatalf("get stdout = %q", got)
		}

		stdout.Reset()
		stderr.Reset()

		if code := run([]string{"profile", "list"}, stdout, stderr); code != 0 {
			t.Fatalf("list exit code = %d, stderr=%q", code, stderr.String())
		}
		if got := strings.TrimSpace(stdout.String()); got != "test" {
			t.Fatalf("list stdout = %q, want %q", got, "test")
		}

		stdout.Reset()
		stderr.Reset()

		if code := run([]string{"profile", "delete", "--name=test"}, stdout, stderr); code != 0 {
			t.Fatalf("delete exit code = %d, stderr=%q", code, stderr.String())
		}
		if got := stdout.String(); !strings.Contains(got, `profile "test" deleted`) {
			t.Fatalf("delete stdout = %q", got)
		}
		if _, err := os.Stat("test.yaml"); !os.IsNotExist(err) {
			t.Fatalf("expected test.yaml to be removed, stat err = %v", err)
		}
	})
}

func TestRunListEmpty(t *testing.T) {
	dir := t.TempDir()
	withChdir(t, dir, func() {
		stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
		if code := run([]string{"profile", "list"}, stdout, stderr); code != 0 {
			t.Fatalf("list exit code = %d, stderr=%q", code, stderr.String())
		}
		if got := strings.TrimSpace(stdout.String()); got != "no profiles found" {
			t.Fatalf("list stdout = %q, want %q", got, "no profiles found")
		}
	})
}

func TestRunUnknownCommand(t *testing.T) {
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	if code := run([]string{"unknown"}, stdout, stderr); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if got := stderr.String(); !strings.Contains(got, `error: unknown command "unknown"`) {
		t.Fatalf("stderr = %q", got)
	}
}

func withChdir(t *testing.T, dir string, fn func()) {
	t.Helper()

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir(%q) error = %v", dir, err)
	}
	defer func() {
		if err := os.Chdir(oldWD); err != nil {
			t.Fatalf("restore chdir to %q failed: %v", oldWD, err)
		}
	}()

	fn()
}
