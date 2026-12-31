package paneltune

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func lcsLen(a, b []string) int {
	t := make([][]int, len(a)+1)
	for i := range t {
		t[i] = make([]int, len(b)+1)
	}
	for i := range a {
		for j := range b {
			switch {
			case a[i] == b[j]:
				t[i+1][j+1] = t[i][j] + 1
			case t[i][j+1] > t[i+1][j]:
				t[i+1][j+1] = t[i][j+1]
			default:
				t[i+1][j+1] = t[i+1][j]
			}
		}
	}
	return t[len(a)][len(b)]
}

func TestDiffLinesIsExactAndShortest(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	random := func() []string {
		out := make([]string, rng.Intn(14))
		for i := range out {
			out[i] = string(rune('a' + rng.Intn(4)))
		}
		return out
	}
	for i := 0; i < 5000; i++ {
		a, b := random(), random()
		var gotA, gotB []string
		kept := 0
		for _, op := range diffLines(a, b) {
			if op.kind != '+' {
				gotA = append(gotA, op.text)
			}
			if op.kind != '-' {
				gotB = append(gotB, op.text)
			}
			if op.kind == ' ' {
				kept++
			}
		}
		if strings.Join(gotA, "") != strings.Join(a, "") || strings.Join(gotB, "") != strings.Join(b, "") {
			t.Fatalf("diff of %v and %v rebuilds %v and %v", a, b, gotA, gotB)
		}
		if want := lcsLen(a, b); kept != want {
			t.Fatalf("diff of %v and %v keeps %d lines, want %d", a, b, kept, want)
		}
	}
}

func TestUnifiedTextDiffShowsOnlyWhatChanged(t *testing.T) {
	var before []string
	for i := 1; i <= 40; i++ {
		before = append(before, fmt.Sprintf("line %d", i))
	}
	after := append([]string(nil), before...)
	after[4] = "line five"
	after = append(after[:30], append([]string{"inserted"}, after[30:]...)...)
	got := UnifiedTextDiff("x", strings.Join(before, "\n"), strings.Join(after, "\n"))
	want := `--- x (before)
+++ x (after)
@@ -3,5 +3,5 @@
 line 3
 line 4
-line 5
+line five
 line 6
 line 7
@@ -29,4 +29,5 @@
 line 29
 line 30
+inserted
 line 31
 line 32
`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDiffLinesFallsBackOnUnrelatedFiles(t *testing.T) {
	a, b := make([]string, 6000), make([]string, 6000)
	for i := range a {
		a[i], b[i] = fmt.Sprint("a", i), fmt.Sprint("b", i)
	}
	if n := len(diffLines(a, b)); n != 12000 {
		t.Fatalf("got %d lines, want 12000", n)
	}
}
