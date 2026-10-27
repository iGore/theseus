package installed

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestCompleteSelectedData(t *testing.T) {
	pairs := func(a [][2]string) string {
		p := []string{}
		for _, x := range a {
			p = append(p, x[0]+"\x00"+x[1])
		}
		return strings.Join(p, "\x00")
	}
	for _, x := range []struct {
		name, text, hash string
		n, want          int
	}{{"core", strings.Join(coreModuleNames[:], "\x00"), "84f93f7d7cdfb5555b5ab9466e55dc3eb8e4bea0d786efe9595357979db1095a", len(coreModuleNames), 27}, {"topLevel", pairs(topLevelTypos[:]), "00ac5796d1f626a8b8e15e1f41eb98d595e0403a4456f2babf5c5ad5637e31f8", len(topLevelTypos), 19}, {"bugs", pairs(bugTypos[:]), "09759c6e2df36bbaf64dc0e2fb10d7f4a80395e1dea2d9e43bd2c4a77e74560b", len(bugTypos), 2}, {"script", pairs(scriptTypos[:]), "5b57186de4b2f62423a059ac974741b78625fbe68ebf70c4a809f080489eaf3d", len(scriptTypos), 2}, {"warnings", pairs(warningMessages[:]), "92c7b7a717b1eb37102b0e854e0a1ce0f769a6625203dbfd02e36a365a361c05", len(warningMessages), 27}} {
		if x.n != x.want || fmt.Sprintf("%x", sha256.Sum256([]byte(x.text))) != x.hash {
			t.Errorf("%s complete-content mismatch", x.name)
		}
	}
}
