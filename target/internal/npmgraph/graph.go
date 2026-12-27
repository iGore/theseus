package npmgraph

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"theseus/license-checker/internal/jsvalue"
)

type graphRead struct {
	dir, name   string
	parent      *Node
	parentWork  *graphWork
	node        *Node
	real        string
	link        bool
	names       []string
	err         error
	manifestErr error
	received    int
	readme      []byte
	readmeErr   error
}

type graphIO struct {
	job       *graphRead
	kind      string
	node      *Node
	real      string
	link      bool
	names     []string
	hasScope  bool
	readme    []byte
	readmeErr error
	err       error
}

type treeOptions struct {
	depth     float64
	dev       bool
	engine    SPDX
	scheduler Scheduler
	debug     Logger
}

func readTree(ctx context.Context, start string, options ...treeOptions) (*Node, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	opts := treeOptions{depth: math.Inf(1), dev: true}
	if len(options) > 0 {
		opts = options[0]
	}
	return resolveGraphCoordinator(ctx, start, opts.depth, opts.dev, false, opts.engine, opts.scheduler, opts.debug)
}

func assignResolverFields(n *Node, parent *Node) {
	n.Extraneous = true
	if parent != nil {
		n.Depth = parent.Depth + 1
		if n.Link == "" {
			n.Parent = parent
		}
	}
	n.OwnFields = graphOwnFields(n)
}

func validatePhysicalRequirement(n *Node, requirement string) {
	if requirement != "" && validRange(requirement) && !RangeSatisfied(n.Manifest.Version, requirement) {
		n.Invalid = true
	}
}

func prepareChildReads(_ *Node, names []string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		if !strings.HasPrefix(name, ".") {
			out = append(out, name)
		}
	}
	sort.Slice(out, func(i, j int) bool { return jsvalue.CompareUTF16(out[i], out[j]) < 0 })
	return out
}

func applyDepthCutoff(n *Node, depth, limit float64, installed ...int) *Node {
	count := len(n.Children)
	if len(installed) > 0 {
		count = installed[0]
	}
	if depth > limit && count > 0 {
		n.Children = make(map[string]*Node)
		n.Unmet = make(map[string]string)
		n.DependencyOrder = nil
	}
	return n
}

func synthesizeRoot(folder string, names []string) *Node {
	n := NewNode()
	n.Path = folder
	n.Manifest.Fields = map[string]any{"dependencies": map[string]any{}, "path": folder}
	n.Manifest.FieldOrder = []string{"dependencies", "path"}
	n.AnyRequirements = make(map[string]*Any)
	any := NewAnySentinel()
	for _, name := range names {
		n.AnyRequirements[name] = any
		n.DependencyOrder = appendKey(n.DependencyOrder, name)
		n.RequirementOrder = appendKey(n.RequirementOrder, name)
	}
	return n
}

func readPhysicalNode(dir string, parent *Node, engines ...SPDX) (*Node, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	real, err = filepath.Abs(real)
	if err != nil {
		return nil, err
	}
	v, err := normalizeManifest(dir, engines...)
	if err != nil {
		return nil, err
	}
	o, ok := v.Data.(*jsvalue.Object)
	arrayManifest := v.Kind == jsvalue.Array
	if arrayManifest {
		o = jsvalue.NewObject()
		for i, item := range v.Data.([]jsvalue.Value) {
			o.DefineOwn(strconv.Itoa(i), item)
		}
		ok = true
	}
	if !ok {
		return nil, nil
	}
	var convert func(jsvalue.Value) any
	convert = func(v jsvalue.Value) any {
		if obj, ok := v.Data.(*jsvalue.Object); ok {
			out := make(map[string]any)
			for _, k := range obj.OwnKeys() {
				x, _ := obj.Get(k)
				out[k] = convert(x)
			}
			return out
		}
		if v.Kind == jsvalue.Array {
			a := v.Data.([]jsvalue.Value)
			out := make([]any, len(a))
			for i, x := range a {
				out[i] = convert(x)
			}
			return out
		}
		return v.Data
	}
	var ordered func(jsvalue.Value) any
	ordered = func(v jsvalue.Value) any {
		if obj, ok := v.Data.(*jsvalue.Object); ok {
			out := GraphObject{}
			for _, key := range obj.OwnKeys() {
				item, _ := obj.Get(key)
				out.Fields = append(out.Fields, GraphField{key, ordered(item)})
			}
			return out
		}
		if v.Kind == jsvalue.Array {
			items := v.Data.([]jsvalue.Value)
			out := make([]any, len(items))
			for i, item := range items {
				out[i] = ordered(item)
			}
			return out
		}
		return v.Data
	}
	n := NewNode()
	n.ArrayRoot = arrayManifest
	n.Path, n.RealPath = dir, real
	if info.Mode()&os.ModeSymlink != 0 {
		n.Link = real
	}
	n.Manifest.Fields = make(map[string]any)
	n.Manifest.OrderedFields = make(map[string]any)
	n.Manifest.FieldOrder = o.OwnKeys()
	for _, k := range o.OwnKeys() {
		x, _ := o.Get(k)
		n.Manifest.Fields[k] = convert(x)
		n.Manifest.OrderedFields[k] = ordered(x)
		if obj, ok := x.Data.(*jsvalue.Object); ok {
			switch k {
			case "dependencies":
				n.Manifest.DependencyOrder = obj.OwnKeys()
			case "devDependencies":
				n.Manifest.DevOrder = obj.OwnKeys()
			case "optionalDependencies":
				n.Manifest.OptionalOrder = obj.OwnKeys()
			case "peerDependencies":
				n.Manifest.PeerOrder = obj.OwnKeys()
			}
		}
	}
	n.Manifest.Name, _ = n.Manifest.Fields["name"].(string)
	n.Manifest.Version, _ = n.Manifest.Fields["version"].(string)
	n.Manifest.License = n.Manifest.Fields["license"]
	n.Manifest.Licenses, _ = n.Manifest.Fields["licenses"].([]any)
	n.ID, _ = n.Manifest.Fields["_id"].(string)
	n.Readme, _ = n.Manifest.Fields["readme"].(string)
	n.RealName = n.Manifest.Name
	if p, ok := n.Manifest.Fields["path"].(string); ok && p != "" {
		n.Path = p
	}
	n.Author = NormalizePerson(n.Manifest.Fields["author"])
	manifestMaps := []struct {
		key  string
		dest *map[string]string
	}{
		{"dependencies", &n.Manifest.Dependencies}, {"devDependencies", &n.Manifest.DevDependencies},
		{"optionalDependencies", &n.Manifest.OptionalDependencies}, {"peerDependencies", &n.Manifest.PeerDependencies},
	}
	for _, item := range manifestMaps {
		if entries, ok := n.Manifest.Fields[item.key].(map[string]any); ok {
			out := make(map[string]string)
			for k, value := range entries {
				if s, ok := value.(string); ok {
					out[k] = s
				}
			}
			*item.dest = out
		}
	}
	n.DependencyOrder = append([]string(nil), n.Manifest.DependencyOrder...)
	n.RequirementOrder = append([]string(nil), n.Manifest.DependencyOrder...)
	for k, value := range n.Manifest.Dependencies {
		n.Requirements[k] = value
		n.Unmet[k] = value
	}
	assignResolverFields(n, parent)
	return n, nil
}

// ResolveGraph coordinates filesystem completions and owns all graph mutations.
func ResolveGraph(root string) (*Node, error) {
	return resolveGraphCoordinator(context.Background(), root, math.Inf(1), true, true, nil, nil)
}

func resolveGraphWithOptions(root string, depth float64, dev bool, engines ...SPDX) (*Node, error) {
	var engine SPDX
	if len(engines) > 0 {
		engine = engines[0]
	}
	return resolveGraphCoordinator(context.Background(), root, depth, dev, false, engine, nil)
}

func resolveGraphCoordinator(ctx context.Context, root string, depth float64, dev bool, legacy bool, engine SPDX, scheduler Scheduler, logs ...Logger) (*Node, error) {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	results := make(chan graphIO)
	scheduleTail := make(chan struct{})
	close(scheduleTail)
	startWorker := func(f func() graphIO) {
		prior := scheduleTail
		next := make(chan struct{})
		scheduleTail = next
		workers.Add(1)
		go func() {
			defer workers.Done()
			select {
			case <-prior:
			case <-ctx.Done():
				close(next)
				return
			}
			var mu sync.Mutex
			done := make(chan struct{})
			started, cancelled := false, false
			work := func() {
				mu.Lock()
				if cancelled || started {
					mu.Unlock()
					return
				}
				started = true
				mu.Unlock()
				defer close(done)
				result := f()
				select {
				case results <- result:
				case <-ctx.Done():
				}
			}
			if scheduler == nil {
				close(next)
				work()
			} else {
				scheduler.Schedule(work)
				close(next)
			}
			select {
			case <-done:
			case <-ctx.Done():
				mu.Lock()
				cancelled = true
				running := started
				mu.Unlock()
				if running {
					<-done
				}
			}
		}()
	}
	pending := 0
	cache := map[string]*Node{}
	var rootNode *Node
	launch := func(dir, name string, parent *graphWork) {
		pending += 3
		if parent != nil {
			parent.outstanding++
		}
		r := &graphRead{dir: dir, name: name, parentWork: parent}
		if parent != nil {
			r.parent = parent.node
		}
		startWorker(func() graphIO {
			real, err := filepath.EvalSymlinks(dir)
			link := false
			if err == nil {
				if info, e := os.Lstat(dir); e == nil {
					link = info.Mode()&os.ModeSymlink != 0
				}
			}
			return graphIO{job: r, kind: "realpath", real: real, link: link, err: err}
		})
		startWorker(func() graphIO {
			var node *Node
			var err error
			if legacy {
				node, err = ReadNode(dir)
			} else {
				node, err = readPhysicalNode(dir, r.parent, engine)
			}
			var readme []byte
			var readmeErr error
			if err == nil {
				readme, readmeErr = os.ReadFile(filepath.Join(dir, "README.md"))
			}
			return graphIO{job: r, kind: "manifest", node: node, err: err, readme: readme, readmeErr: readmeErr}
		})
		startWorker(func() graphIO {
			entries, listErr := os.ReadDir(filepath.Join(dir, "node_modules"))
			hasScope := listErr != nil
			for _, entry := range entries {
				if strings.HasPrefix(entry.Name(), "@") {
					hasScope = true
					break
				}
			}
			names, err := InstalledNames(dir)
			return graphIO{job: r, kind: "listing", names: names, hasScope: hasScope, err: err}
		})
	}
	launch(root, "", nil)
	var ready continuationQueue
	handle := func(r graphRead) error {
		if r.err != nil {
			if r.parent == nil {
				rootNode = NewArrayRoot()
				return nil
			}
			completeGraphChild(r.parentWork, nil)
			return nil
		}
		var synthetic *Node
		if r.manifestErr != nil {
			var fatal *fatalExtrasError
			if errors.As(r.manifestErr, &fatal) {
				return fatal
			}
			if r.parent != nil {
				completeGraphChild(r.parentWork, nil)
				return nil
			}
			synthetic = synthesizeRoot(r.dir, prepareChildReads(nil, r.names))
			r.node = synthetic
		}
		if r.node == nil {
			if r.parentWork != nil {
				completeGraphChild(r.parentWork, nil)
				return nil
			}
			return nil
		}
		n := cache[r.real]
		fresh := n == nil
		if fresh {
			n = r.node
			cache[r.real] = n
			n.Extraneous = true
			n.RealPath = r.real
			if r.link {
				n.Link = r.real
			}
			n.RealName = r.name
			if n.RealName == "" {
				n.RealName = n.Manifest.Name
			}
			n.Root = r.parent == nil
			if r.parent != nil {
				n.Depth = r.parent.Depth + 1
				if !r.link {
					n.Parent = r.parent
				}
				n.Invalid = n.RealName != n.Manifest.Name
				if req, ok := r.parent.Requirements[r.name]; ok && validRange(req) && !RangeSatisfied(n.Manifest.Version, req) {
					n.Invalid = true
				}
			}
			n.Author = NormalizePerson(n.Manifest.Fields["author"])
			if _, present := n.Manifest.Fields["author"]; present {
				author := map[string]any{}
				if n.Author.Name != "" {
					author["name"] = n.Author.Name
				}
				if n.Author.Email != "" {
					author["email"] = n.Author.Email
				}
				if n.Author.URL != "" {
					author["url"] = n.Author.URL
				}
				n.Manifest.Fields["author"] = author
			}
			n.Readme = "ERROR: No README data found!"
			if v, ok := n.Manifest.Fields["readme"].(string); ok && v != "" {
				n.Readme = v
			} else if r.readmeErr == nil && !n.ArrayRoot {
				n.Readme = string(r.readme)
				n.Manifest.Fields["readmeFilename"] = "README.md"
				if _, ok := n.Manifest.Fields["description"]; !ok {
					n.Manifest.Fields["description"] = strings.TrimSpace(strings.SplitN(n.Readme, "\n\n", 2)[0])
				}
			}
			if !n.ArrayRoot {
				rawReadme, present := n.Manifest.Fields["readme"]
				_, stringReadme := rawReadme.(string)
				if !present || stringReadme || !jsvalue.Truthy(jsvalue.NewValue(rawReadme)) {
					n.Manifest.Fields["readme"] = n.Readme
				}
				n.Manifest.Fields["_id"] = n.ID
			}
			n.Unmet = make(map[string]string)
			n.Requirements = make(map[string]string)
			n.DependencyOrder = append([]string(nil), n.Manifest.DependencyOrder...)
			n.RequirementOrder = append([]string(nil), n.Manifest.DependencyOrder...)
			if legacy {
				for _, name := range n.Manifest.OptionalOrder {
					n.DependencyOrder = appendKey(n.DependencyOrder, name)
					n.RequirementOrder = appendKey(n.RequirementOrder, name)
				}
			}
			for k, v := range n.Manifest.Dependencies {
				n.Unmet[k] = v
				n.Requirements[k] = v
			}
			if legacy {
				for k, v := range n.Manifest.OptionalDependencies {
					n.Unmet[k] = v
					n.Requirements[k] = v
				}
			}
			if synthetic != nil {
				n.Manifest.Fields = map[string]any{"dependencies": map[string]any{}, "path": r.dir}
				n.Manifest.FieldOrder = []string{"dependencies", "path"}
				n.DependencyOrder = prepareChildReads(nil, r.names)
				n.RequirementOrder = prepareChildReads(nil, r.names)
				n.AnyRequirements = synthetic.AnyRequirements
			}
		}
		if r.parent == nil {
			rootNode = n
		}
		if fresh {
			work := &graphWork{node: n, parent: r.parentWork}
			if float64(n.Depth) > depth && len(r.names) > 0 {
				applyDepthCutoff(n, float64(n.Depth), depth, len(r.names))
				r.names = nil
			}
			for _, name := range r.names {
				if !strings.HasPrefix(name, ".") {
					launch(filepath.Join(r.dir, "node_modules", name), name, work)
				}
			}
			if work.outstanding == 0 && work.parent != nil {
				completeGraphChild(work.parent, n)
			}
		} else if r.parentWork != nil {
			completeGraphChild(r.parentWork, n)
		}
		return nil
	}
	for pending > 0 {
		ready.drain()
		if pending == 0 {
			break
		}
		var event graphIO
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case event = <-results:
		}
		pending--
		var handleErr error
		apply := func() {
			job := event.job
			job.received++
			if event.kind == "manifest" {
				job.manifestErr = event.err
			} else if event.err != nil && job.err == nil {
				job.err = event.err
			}
			switch event.kind {
			case "manifest":
				job.node = event.node
				job.readme = event.readme
				job.readmeErr = event.readmeErr
			case "realpath":
				job.real = event.real
				job.link = event.link
			case "listing":
				job.names = event.names
			}
			if job.received == 3 {
				handleErr = handle(*job)
			}
		}
		if event.kind == "listing" {
			ready.listing(event.hasScope, apply)
		} else {
			apply()
		}
		ready.drain()
		if handleErr != nil {
			return nil, handleErr
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, node := range cache {
		for name := range node.Children {
			delete(node.Unmet, name)
		}
		for name := range node.Manifest.OptionalDependencies {
			if _, missing := node.Unmet[name]; missing {
				delete(node.Unmet, name)
				for i, key := range node.DependencyOrder {
					if key == name {
						node.DependencyOrder = append(node.DependencyOrder[:i], node.DependencyOrder[i+1:]...)
						break
					}
				}
			}
		}
	}
	resolveInheritance(rootNode, logs...)
	unmarkExtraneous(rootNode, dev)
	for _, node := range cache {
		node.OwnFields = graphOwnFields(node)
	}
	return rootNode, nil
}
