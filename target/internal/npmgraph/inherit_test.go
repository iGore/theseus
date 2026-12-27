package npmgraph

import (
	"reflect"
	"testing"
)

type capturedLogger struct{ calls [][]string }

func (l *capturedLogger) Log(parts ...string) {
	l.calls = append(l.calls, append([]string(nil), parts...))
}

func TestFindUnmetLogsInheritedMismatch(t *testing.T) {
	root, client, wrong := NewNode(), NewNode(), NewNode()
	client.Path = "/graph/node_modules/client"
	wrong.Path = "/graph/node_modules/wrong"
	wrong.Manifest.Version = "2.0.0"
	root.Children["wrong"], client.Parent = wrong, root
	logger := &capturedLogger{}
	findUnmet(client, "wrong", "^3.0.0", logger)
	want := [][]string{{"unmet dependency", "/graph/node_modules/client requires wrong@'^3.0.0' but will load\n/graph/node_modules/wrong,\nwhich is version 2.0.0"}}
	if !reflect.DeepEqual(logger.calls, want) {
		t.Fatalf("%v", logger.calls)
	}
}

func TestFindDep(t *testing.T) {
	root, alpha, shared := NewNode(), NewNode(), NewNode()
	root.Children["shared"] = shared
	alpha.Parent = root
	if findDep(alpha, "shared") != shared {
		t.Fatal("hoisted identity lost")
	}
}

func TestFindUnmet(t *testing.T) {
	root, client, wrong := NewNode(), NewNode(), NewNode()
	wrong.Manifest.Version = "2.0.0"
	root.Children["wrong"] = wrong
	client.Parent = root
	if got := findUnmet(client, "wrong", "^3.0.0"); got != wrong || !wrong.Invalid {
		t.Fatal("mismatch not retained and marked")
	}
}

func TestResolveInheritanceSelf(t *testing.T) {
	alpha := NewNode()
	alpha.RealName = "alpha"
	alpha.Unmet["alpha"] = "*"
	alpha.DependencyOrder = []string{"alpha"}
	resolveInheritance(alpha)
	if alpha.Children["alpha"] != alpha {
		t.Fatal("missing self reference")
	}
}

func TestResolveInheritanceOrderedMismatchLogs(t *testing.T) {
	root, client, a, b := NewNode(), NewNode(), NewNode(), NewNode()
	root.Path = "/scan"
	client.Path, client.Parent = "/scan/node_modules/client", root
	a.Path, a.RealName, a.Manifest.Version = "/scan/node_modules/a", "a", "2.0.0"
	b.Path, b.RealName, b.Manifest.Version = "/scan/node_modules/b", "b", "2.0.0"
	root.Children["client"], root.Children["a"], root.Children["b"] = client, a, b
	root.DependencyOrder = []string{"client", "a", "b"}
	client.DependencyOrder = []string{"b", "a"}
	client.Unmet["b"], client.Unmet["a"] = "^1.0.0", "^1.0.0"
	logger := &capturedLogger{}
	resolveInheritance(root, logger)
	want := [][]string{
		{"unmet dependency", "/scan/node_modules/client requires b@'^1.0.0' but will load\n/scan/node_modules/b,\nwhich is version 2.0.0"},
		{"unmet dependency", "/scan/node_modules/client requires a@'^1.0.0' but will load\n/scan/node_modules/a,\nwhich is version 2.0.0"},
	}
	if !reflect.DeepEqual(logger.calls, want) || !a.Invalid || !b.Invalid || client.Children["a"] != a || client.Children["b"] != b {
		t.Fatalf("%v", logger.calls)
	}
}

func TestUnmarkExtraneous(t *testing.T) {
	root, alpha, spare := NewNode(), NewNode(), NewNode()
	root.Root, root.Extraneous, alpha.Extraneous, spare.Extraneous = true, true, true, true
	root.Children["alpha"], root.Children["spare"] = alpha, spare
	root.Requirements["alpha"] = "1.0.0"
	root.RequirementOrder = []string{"alpha"}
	unmarkExtraneous(root, false)
	if root.Extraneous || alpha.Extraneous || !spare.Extraneous {
		t.Fatal("incorrect extraneous closure")
	}
}

func TestUnmarkExtraneousHoistedPeer(t *testing.T) {
	root, client, shared := NewNode(), NewNode(), NewNode()
	root.ID, root.RealName, root.Root, root.Extraneous = "app@1.0.0", "app", true, true
	client.ID, client.RealName, client.Parent, client.Extraneous = "client@1.0.0", "client", root, true
	shared.ID, shared.RealName, shared.Parent, shared.Extraneous = "shared@1.0.0", "shared", root, true
	shared.Manifest.Version = "1.0.0"
	root.Children["client"], root.Children["shared"] = client, shared
	root.Requirements["client"], root.RequirementOrder = "1.0.0", []string{"client"}
	client.Manifest.PeerDependencies = map[string]string{"shared": "1.0.0"}
	client.Manifest.PeerOrder = []string{"shared"}
	ApplyPeerRequirements(client)
	unmarkExtraneous(root, false)
	if root.Extraneous || client.Extraneous || shared.Extraneous || root.Children["shared"] != shared {
		t.Fatalf("closure root=%v client=%v shared=%v", root.Extraneous, client.Extraneous, shared.Extraneous)
	}
	if _, ok := client.Children["shared"]; ok {
		t.Fatal("fabricated local peer edge")
	}
}
