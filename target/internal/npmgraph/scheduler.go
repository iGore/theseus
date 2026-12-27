package npmgraph

type Completion struct {
	Name string
	Node *Node
	Err  error
}

// continuationQueue is owned by the graph coordinator. Scope-free readdir
// completion is deferred until the current I/O handler returns.
type continuationQueue struct{ ready []func() }

func (q *continuationQueue) listing(hasScope bool, callback func()) {
	if hasScope {
		callback()
		return
	}
	q.ready = append(q.ready, callback)
}

func (q *continuationQueue) drain() {
	for len(q.ready) > 0 {
		f := q.ready[0]
		q.ready = q.ready[1:]
		f()
	}
}

type graphWork struct {
	node        *Node
	parent      *graphWork
	outstanding int
	completed   []*Node
}

func applyChildResult(parent, child *Node) {
	if child == nil || child.RealName == "" {
		return
	}
	if parent.Children == nil {
		parent.Children = make(map[string]*Node)
	}
	parent.Children[child.RealName] = child
	parent.DependencyOrder = appendKey(parent.DependencyOrder, child.RealName)
}

// completeGraphChild mirrors slide's completion-order collection: a parent's
// child assignments are applied only once all of its child callbacks complete.
func completeGraphChild(parent *graphWork, child *Node) {
	if child != nil {
		parent.completed = append(parent.completed, child)
	}
	parent.outstanding--
	if parent.outstanding != 0 {
		return
	}
	for _, item := range parent.completed {
		applyChildResult(parent.node, item)
	}
	if parent.parent != nil {
		completeGraphChild(parent.parent, parent.node)
	}
}

func scheduleChildren(parent *Node, names []string, launch func(string, func(*Node))) {
	ordered := prepareChildReads(parent, names)
	work := &graphWork{node: parent, outstanding: len(ordered)}
	for _, name := range ordered {
		launch(name, func(child *Node) { completeGraphChild(work, child) })
	}
}

// CollectCompletions collects one result for every launched operation in arrival order.
func CollectCompletions(launched []string, completed <-chan Completion) []Completion {
	out := make([]Completion, 0, len(launched))
	for range launched {
		item, ok := <-completed
		if !ok {
			break
		}
		out = append(out, item)
	}
	return out
}
