package records

import (
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
)

type Field struct {
	Key   string
	Value any
}
type Record struct {
	ID     string
	Fields []Field
	// IsNull represents a direct helper input whose record value is null.
	IsNull bool
}

// Table keeps insertion slots stable when a package ID is overwritten.
type Table struct{ Records []Record }

func NewTable() *Table { return &Table{} }

func RecordID(name, version jsvalue.Value) string {
	return jsvalue.ToString(name) + "@" + jsvalue.ToString(version)
}

func NewRecord(id string, private jsvalue.Value) Record {
	r := Record{ID: id, Fields: []Field{{"licenses", "UNKNOWN"}}}
	if jsvalue.Truthy(private) {
		r.Fields = append(r.Fields, Field{"private", true})
	}
	return r
}

func (t *Table) Set(r Record) {
	for i := range t.Records {
		if t.Records[i].ID == r.ID {
			t.Records[i] = r
			return
		}
	}
	t.Records = append(t.Records, r)
}

func RootRecord(m npmgraph.RootManifest, path string) Record {
	license, _ := m.License.(string)
	return Record{ID: m.Name + "@" + m.Version, Fields: []Field{{"licenses", license}, {"path", path}}}
}
