package cli

import "testing"

func TestHelpText(t *testing.T) {
	want := `license-checker@25.0.1

   --production only show production dependencies.
   --development only show development dependencies.
   --unknown report guessed licenses as unknown licenses.
   --start [path of the initial json to look for]
   --onlyunknown only list packages with unknown or guessed licenses.
   --json output in json format.
   --csv output in csv format.
   --csvComponentPrefix column prefix for components in csv file
   --out [filepath] write the data to a specific file.
   --customPath to add a custom Format file in JSON
   --exclude [list] exclude modules which licenses are in the comma-separated list from the output
   --relativeLicensePath output the location of the license files as relative paths
   --summary output a summary of the license usage
   --failOn [list] fail (exit with code 1) on the first occurrence of the licenses of the semicolon-separated list
   --onlyAllow [list] fail (exit with code 1) on the first occurrence of the licenses not in the semicolon-seperated list
   --direct look for direct dependencies only
   --packages [list] restrict output to the packages (package@version) in the semicolon-seperated list
   --excludePackages [list] restrict output to the packages (package@version) not in the semicolon-seperated list
   --excludePrivatePackages restrict output to not include any package marked as private

   --version The current version
   --help  The text you are reading right now :)
 

`
	if got := HelpText(); got != want {
		t.Fatalf("help bytes differ: %q", got)
	}
}
