package records

import (
	"os"
	"path/filepath"
	"strings"
	"theseus/license-checker/internal/jsvalue"
	"theseus/license-checker/internal/npmgraph"
)

func ApplyNotices(record *Record, node *npmgraph.Node, names []string, base string, fs EvidenceFS) error {
	for _, name := range names {
		if !IsNoticeName(name) {
			continue
		}
		path := filepath.Join(jsvalue.ToString(nodeValue(node, "path")), name)
		info, err := fs.Lstat(path)
		if err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			setRecordField(record, "noticeFile", RelativeEvidence(path, base))
		}
	}
	return nil
}

func IsNoticeName(name string) bool {
	return strings.ToUpper(strings.Replace(name, filepath.Ext(name), "", 1)) == "NOTICE"
}

func NoticeFile(dir string) string {
	f, err := os.Open(dir)
	if err != nil {
		return ""
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return ""
	}
	var notice string
	for _, entry := range entries {
		name := entry.Name()
		ext := filepath.Ext(name)
		if strings.ToUpper(strings.Replace(name, ext, "", 1)) != "NOTICE" {
			continue
		}
		p := filepath.Join(dir, name)
		info, err := os.Lstat(p)
		if err == nil && info.Mode().IsRegular() {
			notice = p
		}
	}
	return notice
}
