package render

import "theseus.local/licensechecker/model"

// AsTree is the nonmutating helper, independent of CLI Format dispatch.
func (r *Renderer) AsTree(records *model.Object) (string, error) { return AsTree(records) }

// AsSummary groups licenses without CLI key coloring.
func (r *Renderer) AsSummary(records *model.Object) (string, error) { return AsSummary(records) }

// AsCSV preserves the package helper's raw coercion and newline contract.
func (r *Renderer) AsCSV(records *model.Object, format, prefix model.Value) (string, error) {
	return AsCSV(records, format, prefix)
}

// AsMarkdown preserves the package helper's literal template contract.
func (r *Renderer) AsMarkdown(records *model.Object, format model.Value) (string, error) {
	return AsMarkdown(records, format)
}
