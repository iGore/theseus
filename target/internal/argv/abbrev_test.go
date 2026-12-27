package argv

import "testing"

func TestBuildAbbreviations(t *testing.T) {
	a := BuildAbbreviations([]string{"production", "packages"})
	if a["pr"] != "production" || a["pa"] != "packages" || a["p"] != "" {
		t.Fatal(a)
	}
	names := []string{"production", "development", "json", "csv", "csvComponentPrefix", "markdown", "out", "unknown", "onlyunknown", "version", "color", "start", "help", "relativeLicensePath", "exclude", "customPath", "customFormat", "files", "summary", "failOn", "onlyAllow", "direct", "packages", "excludePackages", "excludePrivatePackages"}
	a = BuildAbbreviations(names)
	if a["csvC"] != "csvComponentPrefix" || a["excludeP"] != "" || a["excludePr"] != "excludePrivatePackages" {
		t.Fatal(a)
	}
}
