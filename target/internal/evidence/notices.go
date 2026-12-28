package evidence

import (
	"path"
	"path/filepath"
	"strings"
	"theseus/license-checker/internal/jsvalue"
)

func IsNotice(name string) bool {
	upper := strings.ToUpper(name)
	base := path.Base(upper)
	return strings.Replace(base, nodeExt(upper), "", 1) == "NOTICE"
}

func ProcessNotices(fs FS, entries []string, pkgPath, root string, relative bool, fields *jsvalue.Object) error {
	for _, name := range entries {
		if !IsNotice(name) {
			continue
		}
		p := filepath.Join(pkgPath, name)
		info, err := fs.Lstat(p)
		if err != nil {
			return FSFailure("lstat", p, err)
		}
		if info.Mode().IsRegular() {
			fields.Set("noticeFile", jsvalue.String(EvidencePath(root, p, relative)))
		}
	}
	return nil
}
