package npmmanifest

import "theseus/license-checker/internal/jsvalue"

func Normalize(o *jsvalue.Object) error {
	scripts, _ := o.Get("scripts")
	if scripts.Kind == jsvalue.ObjectKind {
		install, _ := scripts.Object.Get("install")
		pre, _ := scripts.Object.Get("preinstall")
		if install.Kind == jsvalue.StringKind && install.Text == "node-gyp rebuild" && !jsvalue.Truthy(pre) {
			o.Set("gypfile", jsvalue.Bool(true))
		}
	}
	if e := FixNameVersion(o); e != nil {
		return e
	}
	FixDescription(o)
	FixRepository(o)
	for _, field := range []string{"modules", "scripts", "files", "bin", "man", "bugs", "keywords", "readme", "homepage"} {
		fixPackageField(o, field)
	}
	FixLicense(o)
	FixDependencies(o)
	FixPeople(o)
	name, _ := o.Get("name")
	version, _ := o.Get("version")
	o.Set("_id", jsvalue.String(jsvalue.ToString(name)+"@"+jsvalue.ToString(version)))
	return nil
}
