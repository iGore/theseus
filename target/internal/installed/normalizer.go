package installed

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"theseus.local/licensechecker/internal/fileio"
	"theseus.local/licensechecker/internal/jscompat"
	"theseus.local/licensechecker/model"
)

// Normalizer reads the selected read-package-json/normalize-package-data profile.
// It retains arbitrary ordered fields. All mutable work is local to Read.
type Normalizer struct {
	fs       FS
	decode   Decoder
	versions Versions
}

// NewNormalizer binds the ordered decoder and selected version adapter.
func NewNormalizer(fs FS, decode Decoder, versions Versions) *Normalizer {
	return &Normalizer{fs, decode, versions}
}

// text replaces each ill-formed UTF-8 byte/subpart at the text boundary.
func text(b []byte) string {
	return fileio.DecodeUTF8(b)
}

var packageComment = regexp.MustCompile(`(?:^|[\r\n\x{2028}\x{2029}])/\*\*package(?:[` + jscompat.SpaceRunes + `]|$)`)
var commentEnd = regexp.MustCompile(`\*\*/(?:$|[\r\n\x{2028}\x{2029}])`)
var commentStar = regexp.MustCompile(`(^|[\r\n\x{2028}\x{2029}])[` + jscompat.SpaceRunes + `]*\*`)

func (n *Normalizer) fallback(b []byte) (model.Value, error) {
	s := text(b)
	loc := packageComment.FindStringIndex(s)
	if loc == nil {
		return model.Value{}, fmt.Errorf("missing package data comment")
	}
	s = s[loc[1]:]
	end := commentEnd.FindStringIndex(s)
	if end == nil {
		return model.Value{}, fmt.Errorf("unterminated package data comment")
	}
	v, err := n.decode([]byte(commentStar.ReplaceAllString(s[:end[0]], "$1")))
	if err == nil && !model.Truthy(v) {
		err = fmt.Errorf("missing package data comment")
	}
	return v, err
}

// Read performs raw loading, extras and fixers without warning emission.
func (n *Normalizer) Read(ctx context.Context, file string) (model.Value, error) {
	return n.ReadWithWarnings(ctx, file, nil)
}

// ReadWithWarnings exposes selected normalization warnings without global
// suppression. A nil sink, as used by read-installed, is a no-op.
func (n *Normalizer) ReadWithWarnings(ctx context.Context, file string, sink func(string)) (model.Value, error) {
	if e := ctx.Err(); e != nil {
		return model.Value{}, e
	}
	b, e := n.fs.ReadFile(ctx, file)
	var v model.Value
	if e != nil {
		if !errors.Is(e, fs.ErrNotExist) {
			return v, e
		}
		x, er := n.fs.ReadFile(ctx, path.Join(path.Dir(file), "index.js"))
		if er != nil {
			return v, e
		}
		v, er = n.fallback(x)
		if er != nil {
			return v, e
		}
	} else {
		v, e = n.decode([]byte(strings.TrimPrefix(text(b), "\ufeff")))
		if e != nil {
			v, e = n.fallback(b)
			if e != nil {
				return v, e
			}
		}
	}
	if v.Kind() == model.NullKind || v.Kind() == model.UndefinedKind {
		// gypfile's first data.scripts read is outside final's catch block.
		return v, extrasPropertyError{&model.Fault{Kind: "Type", Stage: "manifest", Operation: "data.scripts"}}
	}
	var o model.PropertyView = model.ManifestView(v)
	if o == nil {
		o = primitiveManifest{v}
	}
	if e = n.extras(ctx, path.Dir(file), o); e != nil {
		return v, e
	}
	warn := func(key string, args ...any) {
		if sink == nil || truth(o, "private") {
			return
		}
		format := key + ": '%s'"
		for _, x := range warningMessages {
			if x[0] == key {
				format = x[1]
				break
			}
		}
		sink(fmt.Sprintf(format, args...))
	}
	if e = n.fix(o, warn); e != nil {
		return v, e
	}
	if bins := obj(o, "bin"); bins != nil {
		for _, k := range bins.Keys() {
			rel := bins.Get(k)
			if rel.Kind() != model.StringKind {
				return v, &model.Fault{Kind: "Type", Stage: "manifest", Operation: "bin.path"}
			}
			if _, err := n.fs.Stat(ctx, n.resolve(path.Dir(file), rel.String())); err != nil && ctx.Err() == nil {
				// checkBinReferences runs outside normalizeData's private-warning
				// suppression in read-package-json 2.0.0.
				if sink != nil {
					sink("No bin file found at " + rel.String())
				}
			}
		}
	}
	return v, ctx.Err()
}
func obj(o model.PropertyView, k string) *model.Object { return o.Get(k).Object() }
func truth(o model.PropertyView, k string) bool        { return model.Truthy(o.Get(k)) }
func stringOf(v model.Value) string                    { s, _ := model.ToString(v); return s }
func jsTrim(s string) string                           { return jscompat.Trim(s) }

// Text transforms are not IO boundaries. Preserve isolated UTF-16 units as
// opaque WTF-8 while applying ASCII/whitespace regexes, then restore on storage.
// The existing model already supports this; only its consumers need repair.
func rawText(v model.Value) string   { s, _ := model.ToJSString(v); return model.KeyString(s) }
func textValue(s string) model.Value { return model.StringValue(model.KeyJSString(s)) }
func clone(o *model.Object) *model.Object {
	r := model.NewObject()
	for _, k := range o.Keys() {
		r.Set(k, o.Get(k))
	}
	return r
}
