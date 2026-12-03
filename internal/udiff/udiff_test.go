package udiff

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEqualFilesHaveNoDiff(t *testing.T) {
	if d := Diff("a", "b", "x\ny\n", "x\ny\n"); d != "" {
		t.Errorf("the diff is %q", d)
	}
}

func TestADiffHasHunksWithContext(t *testing.T) {
	a := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\n"
	b := "1\n2\nthree\n4\n5\n6\n7\n8\n9\n10\n11\n12\n13\n14\n15\nsixteen\n"
	want := `--- a/f
+++ b/f
@@ -1,6 +1,6 @@
 1
 2
-3
+three
 4
 5
 6
@@ -13,3 +13,4 @@
 13
 14
 15
+sixteen
`
	if got := Diff("a/f", "b/f", a, b); got != want {
		t.Errorf("the diff is\n%s\nwant\n%s", got, want)
	}
}

// TestPatchAppliesTheDiff checks the output against patch(1), when it is
// installed.
func TestPatchAppliesTheDiff(t *testing.T) {
	patch, err := exec.LookPath("patch")
	if err != nil {
		t.Skip("patch is not installed")
	}
	a := "package x\n\nfunc A() {}\n\nfunc B() {}\n\nfunc C() {}\n"
	b := "package x\n\nimport \"fmt\"\n\nfunc A() { fmt.Println() }\n\nfunc C() {}\n\nfunc D() {}\n"
	dir := t.TempDir()
	file := filepath.Join(dir, "x.go")
	if err := os.WriteFile(file, []byte(a), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(patch, file)
	cmd.Stdin = strings.NewReader(Diff("x.go", "x.go", a, b))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("patch failed: %v\n%s", err, out)
	}
	got, _ := os.ReadFile(file)
	if string(got) != b {
		t.Errorf("patched, the file is\n%s", got)
	}
}
