package derive

import (
	"context"
	"theseus.local/licensechecker/model"
)

func (d *Deriver) files(ctx context.Context, n model.PropertyView, r *model.Object, o Options) error {
	raw := n.OrdinaryGet("path")
	if !model.Truthy(raw) {
		return nil
	}
	p, err := nodePath(n)
	if err != nil {
		return err
	}
	exists, err := d.exists(ctx, p)
	if err != nil || !exists {
		return err
	}
	if err = ctx.Err(); err != nil {
		return fault("readdir", p, err)
	}
	names, err := d.fs.ReadDirNames(ctx, p)
	if err != nil {
		return fault("readdir", p, err)
	}
	regular := func(p string) (bool, error) {
		if e := ctx.Err(); e != nil {
			return false, fault("lstat", p, e)
		}
		info, e := d.fs.Lstat(ctx, p)
		if e != nil {
			return false, fault("lstat", p, e)
		}
		return info.Mode().IsRegular(), nil
	}
	for i, name := range LicenseFiles(names) {
		filename := join(p, name)
		ok, err := regular(filename)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		replace, err := needsLicense(r.OrdinaryGet("licenses"))
		if err != nil {
			return err
		}
		if replace {
			s, err := d.read(ctx, filename)
			if err != nil {
				return err
			}
			v, err := d.classifier.Classify(model.String(s))
			if err != nil {
				return err
			}
			r.OrdinarySet("licenses", v)
		}
		if i != 0 {
			continue
		}
		included, err := d.projector.Include(o.CustomFormat, "licenseFile")
		if err != nil {
			return err
		}
		if included {
			v, err := filePath(o.BasePath, filename)
			if err != nil {
				return err
			}
			r.OrdinarySet("licenseFile", v)
		}
		if !model.Truthy(o.CustomFormat) {
			continue
		}
		included, err = d.projector.Include(o.CustomFormat, "licenseText")
		if err != nil {
			return err
		}
		if included {
			s, err := d.read(ctx, filename)
			if err != nil {
				return err
			}
			r.OrdinarySet("licenseText", LicenseText(s, o.OriginalArgs))
		}
		included, err = d.projector.Include(o.CustomFormat, "copyright")
		if err != nil {
			return err
		}
		if included {
			s, err := d.read(ctx, filename)
			if err != nil {
				return err
			}
			if v, ok := Copyright(s); ok {
				r.OrdinarySet("copyright", v)
			}
		}
	}
	for _, name := range names {
		if stem(name) != "NOTICE" {
			continue
		}
		filename := join(p, name)
		ok, err := regular(filename)
		if err != nil {
			return err
		}
		if ok {
			v, err := filePath(o.BasePath, filename)
			if err != nil {
				return err
			}
			r.OrdinarySet("noticeFile", v)
		}
	}
	return nil
}
func needsLicense(v model.Value) (bool, error) {
	if !model.Truthy(v) {
		return true, nil
	}
	i, err := model.IndexOf(v, model.String("UNKNOWN"))
	if err != nil || i >= 0 {
		return i >= 0, err
	}
	i, err = model.IndexOf(v, model.String("Custom:"))
	return i == 0, err
}
