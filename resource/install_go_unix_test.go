//go:build linux || darwin

package resource

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallGoScript(t *testing.T) {
	src, err := Templates.ReadFile("templates/install_go.sh")
	if err != nil {
		t.Fatal(err)
	}
	// 只替换测试副本中的系统路径，保留真实的解压、切换和恢复流程。
	script := strings.NewReplacer("/usr/local/go", "$PWD/go", "/etc/profile", "$PWD/profile").Replace(string(src))
	const newGo = `#!/bin/sh
case "$SCENARIO" in
    verify*) [ "$GOROOT" != "$PWD/go" ] || exit 1 ;;
    wrong-version) echo "go version go1.20.1 linux/amd64"; exit 0 ;;
esac
echo "go version go1.20 linux/amd64"
`
	for _, tc := range []struct {
		name    string
		upgrade bool
		success bool
	}{
		{"fresh", false, true},
		{"upgrade", true, true},
		{"download", true, false},
		{"extract", true, false},
		{"wrong-version", true, false},
		{"switch", true, false},
		{"verify", true, false},
		{"verify-fresh", false, false},
		{"profile", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, content string) {
				t.Helper()
				path := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0755); err != nil {
					t.Fatal(err)
				}
			}
			write("sudo", "#!/bin/sh\nexec \"$@\"\n")
			write("wget", `#!/bin/sh
case "$SCENARIO" in
    download) exit 1 ;;
    extract) echo broken > "$2" ;;
    *) tar -czf "$2" -C package go ;;
esac
`)
			write("package/go/bin/go", newGo)
			write("profile", "# existing profile\n")
			if tc.upgrade {
				write("go/bin/go", "old")
			}
			switch tc.name {
			case "switch":
				write("mv", `#!/bin/sh
case "$1" in */go.install.*/go) exit 1 ;; esac
exec /bin/mv "$@"
`)
			case "profile":
				write("tee", "#!/bin/sh\nexit 1\n")
			}
			cmd := exec.Command("bash", "-c", script, "install_go.sh", "1.20")
			cmd.Dir = dir
			cmd.Env = []string{"PATH=" + dir + ":/usr/bin:/bin", "TMPDIR=" + dir, "SCENARIO=" + tc.name}
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.success || strings.Contains(string(out), "安装成功") != tc.success {
				t.Fatalf("exit=%v, output=%s", err, out)
			}
			data, err := os.ReadFile(filepath.Join(dir, "go/bin/go"))
			switch {
			case tc.success:
				if err != nil || string(data) != newGo {
					t.Fatalf("new Go missing: %q, %v", data, err)
				}
			case tc.upgrade:
				if err != nil || string(data) != "old" {
					t.Fatalf("old Go lost: %q, %v, output=%s", data, err, out)
				}
			case !os.IsNotExist(err):
				t.Fatalf("failed first install left a binary: %v", err)
			}
			if paths, err := filepath.Glob(filepath.Join(dir, "go.install.*")); err != nil || len(paths) != 0 {
				t.Fatalf("temporary directories: %v, %v", paths, err)
			}
		})
	}
}
