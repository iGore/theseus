package npmgraph

import (
	"reflect"
	"testing"
)

func TestCollectCompletions(t *testing.T) {
	launched := []string{"devtool", "shared", "spare"}
	ch := make(chan Completion, 3)
	want := []Completion{{Name: "spare"}, {Name: "devtool"}, {Name: "shared"}}
	for _, v := range want {
		ch <- v
	}
	close(ch)
	if got := CollectCompletions(launched, ch); !reflect.DeepEqual(got, want) {
		t.Fatalf("%v != %v", got, want)
	}
}

func TestScopeFreeDeferredFIFO(t *testing.T) {
	var queue continuationQueue
	trace := []string{}
	handler := func() {
		trace = append(trace, "handler-start")
		queue.listing(false, func() { trace = append(trace, "scope-free") })
		trace = append(trace, "handler-end")
	}
	handler()
	// Another I/O completion is already ready, but the deferred callback runs first.
	queue.drain()
	queue.listing(true, func() { trace = append(trace, "next-io") })
	want := []string{"handler-start", "handler-end", "scope-free", "next-io"}
	if !reflect.DeepEqual(trace, want) {
		t.Fatalf("%v != %v", trace, want)
	}
}

func TestListingDeferredExactlyOnce(t *testing.T) {
	var q continuationQueue
	calls := 0
	q.listing(false, func() { calls++ })
	if calls != 0 {
		t.Fatal("callback ran inline")
	}
	q.drain()
	q.drain()
	if calls != 1 {
		t.Fatalf("callback called %d times", calls)
	}
}

func TestDrainBeforeReadyIO(t *testing.T) {
	var q continuationQueue
	var trace []string
	q.listing(false, func() { trace = append(trace, "A") })
	q.listing(false, func() { trace = append(trace, "B") })
	io := func() { trace = append(trace, "C") }
	q.drain()
	io()
	if !reflect.DeepEqual(trace, []string{"A", "B", "C"}) {
		t.Fatal(trace)
	}
}

func TestApplyChildResult(t *testing.T) {
	parent := NewNode()
	child := &Node{RealName: "wire"}
	applyChildResult(parent, child)
	applyChildResult(parent, nil)
	if parent.Children["wire"] != child || len(parent.Children) != 1 {
		t.Fatal(parent.Children)
	}
}

func TestCompleteGraphChildOrder(t *testing.T) {
	n := NewNode()
	w := &graphWork{node: n, outstanding: 2}
	completeGraphChild(w, &Node{RealName: "b"})
	completeGraphChild(w, &Node{RealName: "a"})
	if !reflect.DeepEqual(n.DependencyOrder, []string{"b", "a"}) {
		t.Fatal(n.DependencyOrder)
	}
}

func TestScheduleChildren(t *testing.T) {
	n := NewNode()
	var launched []string
	callbacks := map[string]func(*Node){}
	scheduleChildren(n, []string{"b", "a"}, func(name string, cb func(*Node)) {
		launched = append(launched, name)
		callbacks[name] = cb
	})
	callbacks["b"](&Node{RealName: "b"})
	callbacks["a"](&Node{RealName: "a"})
	if !reflect.DeepEqual(launched, []string{"a", "b"}) || !reflect.DeepEqual(n.DependencyOrder, []string{"b", "a"}) {
		t.Fatalf("%v %v", launched, n.DependencyOrder)
	}
}

func TestSubtreeCompletionOrder(t *testing.T) {
	root := &Node{Children: map[string]*Node{}}
	slow := &Node{RealName: "slow", Children: map[string]*Node{}}
	fast := &Node{RealName: "fast", Children: map[string]*Node{}}
	deep := &Node{RealName: "deep", Children: map[string]*Node{}}
	r := &graphWork{node: root, outstanding: 2}
	s := &graphWork{node: slow, parent: r, outstanding: 1}
	// Slow's own read completed first, but its subtree completes after fast.
	completeGraphChild(r, fast)
	if len(root.Children) != 0 {
		t.Fatal("siblings applied before all callbacks")
	}
	completeGraphChild(s, deep)
	if !reflect.DeepEqual(root.DependencyOrder, []string{"fast", "slow"}) || root.Children["slow"] != slow || slow.Children["deep"] != deep {
		t.Fatalf("root=%+v slow=%+v", root, slow)
	}
}
