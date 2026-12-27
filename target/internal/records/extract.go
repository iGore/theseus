package records

import (
	"errors"
	"sort"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
)

type Extractor struct {
	fs         EvidenceFS
	classifier Classifier
	candidates Candidates
}

func NewExtractor(fs EvidenceFS, classifier Classifier, candidates Candidates) *Extractor {
	return &Extractor{fs: fs, classifier: classifier, candidates: candidates}
}

func (e *Extractor) Extract(root *npmgraph.Node, table *Table, options Options) (*Table, error) {
	if table == nil {
		table = NewTable()
	}
	options.FS, options.Classifier, options.Candidates = e.fs, e.classifier, e.candidates
	if err := VisitNode(root, table, options); err != nil {
		return table, err
	}
	return table, nil
}

func VisitNode(node *npmgraph.Node, table *Table, options Options) error {
	if node == nil {
		return nil
	}
	name, version := nodeValue(node, "name"), nodeValue(node, "version")
	id := RecordID(name, version)
	for _, r := range table.Records {
		if r.ID == id {
			return nil
		}
	}
	if options.Production && node.Extraneous || options.Development && !node.Extraneous && !node.Root {
		return nil
	}
	table.Set(NewRecord(id, nodeValue(node, "private")))
	index := len(table.Records) - 1
	if err := ExtractNode(&table.Records[index], node, options); err != nil {
		return err
	}
	keys := append([]string(nil), node.DependencyOrder...)
	// Any keys not represented in DependencyOrder are retained for manually constructed graphs.
	var extra []string
	for k := range node.Children {
		found := false
		for _, prior := range keys {
			if k == prior {
				found = true
				break
			}
		}
		if !found {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	keys = append(keys, extra...)
	for _, key := range keys {
		if child := node.Children[key]; child != nil {
			if err := VisitNode(child, table, options); err != nil {
				return err
			}
		}
	}
	if !jsvalue.Truthy(name) || !jsvalue.Truthy(version) {
		for i := range table.Records {
			if table.Records[i].ID == id {
				table.Records = append(table.Records[:i], table.Records[i+1:]...)
				break
			}
		}
	}
	return nil
}

// ExtractGraphChecked carries the selected value to record projection and
// reports the null property access only when a record is actually visited.
func ExtractGraphChecked(root *npmgraph.Node, options ProjectOptions) ([]Record, error) {
	return extractGraph(root, options)
}

func ExtractGraph(root *npmgraph.Node, options ...ProjectOptions) []Record {
	var opt ProjectOptions
	if len(options) > 0 {
		opt = options[0]
	}
	result, _ := extractGraph(root, opt)
	return result
}

func extractGraph(root *npmgraph.Node, options ProjectOptions) ([]Record, error) {
	out := []Record{}
	seen := map[string]bool{}
	var failure error
	var visit func(*npmgraph.Node)
	visit = func(n *npmgraph.Node) {
		if n == nil || seen[n.ID] || failure != nil {
			return
		}
		if options.Production && n.Extraneous || options.Development && !n.Extraneous && !n.Root {
			return
		}
		seen[n.ID] = true
		if n.Manifest.Name != "" && n.Manifest.Version != "" {
			if options.HasCustomFormat && options.CustomFormatValue.Kind == jsvalue.Null {
				failure = errors.New("TypeError: Cannot read properties of null (reading 'repository')")
				return
			}
			out = append(out, ProjectNode(n, options))
		}
		keys := append([]string(nil), n.DependencyOrder...)
		var remaining []string
		for key := range n.Children {
			found := false
			for _, existing := range keys {
				if existing == key {
					found = true
					break
				}
			}
			if !found {
				remaining = append(remaining, key)
			}
		}
		sort.Strings(remaining)
		keys = append(keys, remaining...)
		for _, key := range keys {
			visit(n.Children[key])
		}
	}
	visit(root)
	return out, failure
}
