package evidence

import "theseus/license-checker/internal/jsvalue"

type Collector struct{ FS FS }

func (c Collector) Collect(input Input, fields *jsvalue.Object) error {
	if err := ReloadREADME(c.FS, input.Package); err != nil {
		return err
	}
	current, _ := fields.Get("licenses")
	v, err := SelectManifestLicense(input.Package, current)
	if err != nil {
		return err
	}
	fields.Set("licenses", v)
	p, _ := input.Package.Get("path")
	if !jsvalue.Truthy(p) {
		return nil
	}
	dir := jsvalue.ToString(p)
	if !c.FS.Exists(dir) {
		return nil
	}
	entries, err := c.FS.ReadDir(dir)
	if err != nil {
		return FSFailure("scandir", dir, err)
	}
	if err = ProcessCandidates(c.FS, LicenseFiles(entries), input, fields); err != nil {
		return err
	}
	return ProcessNotices(c.FS, entries, dir, input.Root, input.Relative, fields)
}
