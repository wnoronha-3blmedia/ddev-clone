package clone

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCopyLocalConfigs(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	env := "# secrets\nweb_environment:\n  - API_KEY=abc\n"
	writeFile(t, filepath.Join(src, "config.yaml"), "name: src\n", 0644)
	writeFile(t, filepath.Join(src, "config.local.yaml"), "php_version: \"8.3\"\n", 0644)
	writeFile(t, filepath.Join(src, "config.env.local.yaml"), env, 0600)
	writeFile(t, filepath.Join(src, "config.host.local.yml"), "name: src\nhost_db_port: \"3306\"\n", 0644)
	writeFile(t, filepath.Join(src, "config.other.yaml"), "php_version: \"8.2\"\n", 0644)

	err := copyLocalConfigs(src, dst, configLocalOverrides{Name: "src-clone-x", HostDBPort: "40000"})
	if err != nil {
		t.Fatal(err)
	}

	envPath := filepath.Join(dst, "config.env.local.yaml")
	if got := readFile(t, envPath); got != env {
		t.Errorf("env config changed: %q", got)
	}
	if info, _ := os.Stat(envPath); info.Mode().Perm() != 0600 {
		t.Errorf("permissions not preserved: %v", info.Mode().Perm())
	}
	if got := readFile(t, filepath.Join(dst, "config.local.yaml")); !strings.Contains(got, "php_version") {
		t.Errorf("config.local.yaml not copied: %q", got)
	}
	host := readFile(t, filepath.Join(dst, "config.host.local.yml"))
	if !strings.Contains(host, "name: src-clone-x") || !strings.Contains(host, "40000") {
		t.Errorf("clone identity not rewritten: %q", host)
	}
	for _, name := range []string{"config.yaml", "config.other.yaml"} {
		if _, err := os.Stat(filepath.Join(dst, name)); !os.IsNotExist(err) {
			t.Errorf("%s should not be copied", name)
		}
	}
}

func TestDBVolumeSuffix(t *testing.T) {
	for dbType, want := range map[string]string{"mysql": "-mariadb", "mariadb": "-mariadb", "postgres": "-postgres"} {
		got, err := dbVolumeSuffix(dbType)
		if err != nil || got != want {
			t.Errorf("dbVolumeSuffix(%q) = %q, %v; want %q", dbType, got, err, want)
		}
	}
	if _, err := dbVolumeSuffix(""); err == nil {
		t.Error("expected error for empty database type")
	}
}

func TestGetVolumeCopyTimeout(t *testing.T) {
	t.Setenv("DDEV_CLONE_VOLUME_TIMEOUT", "")
	if got, err := getVolumeCopyTimeout(); err != nil || got != defaultVolumeCopyTimeout {
		t.Errorf("default = %v, %v", got, err)
	}
	t.Setenv("DDEV_CLONE_VOLUME_TIMEOUT", "90m")
	if got, err := getVolumeCopyTimeout(); err != nil || got != 90*time.Minute {
		t.Errorf("override = %v, %v", got, err)
	}
	t.Setenv("DDEV_CLONE_VOLUME_TIMEOUT", "soon")
	if _, err := getVolumeCopyTimeout(); err == nil {
		t.Error("expected error for invalid duration")
	}
}
