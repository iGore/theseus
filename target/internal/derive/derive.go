package derive

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"theseus.local/licensechecker/model"
)

// FS is the current-node reader. Listings must retain filesystem/input order.
type FS interface {
	ReadFile(context.Context, string) ([]byte, error)
	Stat(context.Context, string) (fs.FileInfo, error)
	Lstat(context.Context, string) (fs.FileInfo, error)
	ReadDirNames(context.Context, string) ([]string, error)
}

// LicenseClassifier retains typed classifier results, including Null.
type LicenseClassifier interface {
	Classify(model.Value) (model.Value, error)
}

// Projector is supplied by F-009, including its strict-false inclusion rule.
type Projector interface {
	Include(model.Value, string) (bool, error)
	Project(model.Value, model.PropertyView, *model.Object) error
}

// Styler transforms a sentinel independently of the parsed color gate.
type Styler interface{ BoldRed(string) string }

// Options aliases the shared carrier. Nil OriginalArgs remains distinct from
// a supplied empty object; neither derivation nor this alias applies defaults.
type Options = model.DeriveOptions

// Deriver enriches exactly one normalized mutable property view, never a graph.
type Deriver struct {
	fs         FS
	classifier LicenseClassifier
	projector  Projector
	styler     Styler
}

// New binds collaborators without IO, option defaulting, or global state.
func New(fs FS, classifier LicenseClassifier, projector Projector, styler Styler) *Deriver {
	return &Deriver{fs, classifier, projector, styler}
}

// DeriveObject enriches the shared normalized property view. The public Checker
// wrapper synchronizes model.Node annotations before entering this seam.
func (d *Deriver) DeriveObject(ctx context.Context, node model.PropertyView, o Options) (*model.Object, error) {
	if err := ctx.Err(); err != nil {
		return nil, fault("cancelled", "", err)
	}
	if node == nil {
		return nil, &model.Fault{Kind: "Type", Stage: "derive", Operation: "node", Message: "missing normalized property view"}
	}
	r := model.NewObject()
	r.OrdinarySet("licenses", model.String("UNKNOWN"))
	if model.Truthy(node.OrdinaryGet("private")) {
		r.OrdinarySet("private", model.Bool(true))
	}
	if err := d.metadata(node, r, o.CustomFormat); err != nil {
		return nil, err
	}
	if model.Truthy(o.Unknown) {
		r.OrdinarySet("dependencyPath", node.OrdinaryGet("path"))
	}
	if err := d.projector.Project(o.CustomFormat, node, r); err != nil {
		return nil, err
	}
	include, err := d.projector.Include(o.CustomFormat, "path")
	if err != nil {
		return nil, err
	}
	p := node.OrdinaryGet("path")
	if include && model.Truthy(p) && p.Kind() == model.StringKind {
		r.OrdinarySet("path", p)
	}
	if err = d.refreshReadme(ctx, node); err != nil {
		return nil, err
	}
	if err = d.licenses(node, r); err != nil {
		return nil, err
	}
	if err = d.files(ctx, node, r, o); err != nil {
		return nil, err
	}
	return r, nil
}

func fault(op, path string, cause error) error {
	kind := "IO"
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		kind = "Cancelled"
	}
	return &model.Fault{Kind: kind, Stage: "derive", Operation: op, Path: path, Cause: cause}
}
func (d *Deriver) exists(ctx context.Context, p string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fault("stat", p, err)
	}
	_, err := d.fs.Stat(ctx, p)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false, fault("stat", p, err)
	}
	return err == nil, nil
}
func (d *Deriver) read(ctx context.Context, p string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fault("readFile", p, err)
	}
	b, err := d.fs.ReadFile(ctx, p)
	if err != nil {
		return "", fault("readFile", p, err)
	}
	return decodeUTF8(b), nil
}
func (d *Deriver) metadata(n model.PropertyView, r *model.Object, format model.Value) error {
	assign := func(key string, v model.Value) error {
		inc, err := d.projector.Include(format, key)
		if err != nil {
			return err
		}
		if inc {
			r.OrdinarySet(key, v)
		}
		return nil
	}
	repo := n.OrdinaryGet("repository")
	if isObject(repo) && model.Truthy(repo) {
		v, err := model.Property(repo, "url")
		if err != nil {
			return err
		}
		if v.Kind() == model.StringKind {
			s := regexString(v.JSString())
			for _, pair := range [][2]string{{"git+ssh://git@", "git://"}, {"git+https://github.com", "https://github.com"}, {"git://github.com", "https://github.com"}, {"git@github.com:", "https://github.com/"}} {
				s = strings.Replace(s, pair[0], pair[1], 1)
			}
			s = strings.TrimSuffix(s, ".git")
			if err = assign("repository", model.StringValue(fromRegex(s))); err != nil {
				return err
			}
		}
	}
	url := n.OrdinaryGet("url")
	if model.Truthy(url) && isObject(url) {
		v, err := model.Property(url, "web")
		if err != nil {
			return err
		}
		if err = assign("url", v); err != nil {
			return err
		}
	}
	author := n.OrdinaryGet("author")
	if model.Truthy(author) {
		for _, pair := range [][2]string{{"name", "publisher"}, {"email", "email"}, {"url", "url"}} {
			v, err := model.Property(author, pair[0])
			if err != nil {
				return err
			}
			if model.Truthy(v) {
				if err = assign(pair[1], v); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
func isObject(v model.Value) bool {
	return v.Kind() == model.ObjectKind || v.Kind() == model.ArrayKind || v.Kind() == model.ErrorKind || v.Kind() == model.NullKind
}
