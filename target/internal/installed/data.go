package installed

// Complete normalize-package-data 2.0.0 tables (BSD-2-Clause).
var coreModuleNames = [...]string{"http", "events", "util", "domain", "cluster", "buffer", "stream", "crypto", "tls", "fs", "string_decoder", "path", "net", "dgram", "dns", "https", "url", "punycode", "readline", "repl", "vm", "child_process", "assert", "zlib", "tty", "os", "querystring"}
var topLevelTypos = [...][2]string{{"dependancies", "dependencies"}, {"dependecies", "dependencies"}, {"depdenencies", "dependencies"}, {"devEependencies", "devDependencies"}, {"depends", "dependencies"}, {"dev-dependencies", "devDependencies"}, {"devDependences", "devDependencies"}, {"devDepenencies", "devDependencies"}, {"devdependencies", "devDependencies"}, {"repostitory", "repository"}, {"repo", "repository"}, {"prefereGlobal", "preferGlobal"}, {"hompage", "homepage"}, {"hampage", "homepage"}, {"autohr", "author"}, {"autor", "author"}, {"contributers", "contributors"}, {"publicationConfig", "publishConfig"}, {"script", "scripts"}}
var bugTypos = [...][2]string{{"web", "url"}, {"name", "url"}}
var scriptTypos = [...][2]string{{"server", "start"}, {"tests", "test"}}
var warningMessages = [...][2]string{
	{"repositories", "'repositories' (plural) Not supported. Please pick one as the 'repository' field"},
	{"missingRepository", "No repository field."}, {"brokenGitUrl", "Probably broken git url: %s"},
	{"nonObjectScripts", "scripts must be an object"}, {"nonStringScript", "script values must be string commands"},
	{"nonArrayFiles", "Invalid 'files' member"}, {"invalidFilename", "Invalid filename in 'files' list: %s"},
	{"nonArrayBundleDependencies", "Invalid 'bundleDependencies' list. Must be array of package names"},
	{"nonStringBundleDependency", "Invalid bundleDependencies member: %s"}, {"nonDependencyBundleDependency", "Non-dependency in bundleDependencies: %s"},
	{"nonObjectDependencies", "%s field must be an object"}, {"nonStringDependency", "Invalid dependency: %s %s"},
	{"deprecatedArrayDependencies", "specifying %s as array is deprecated"}, {"deprecatedModules", "modules field is deprecated"},
	{"nonArrayKeywords", "keywords should be an array of strings"}, {"nonStringKeyword", "keywords should be an array of strings"},
	{"conflictingName", "%s is also the name of a node core module."}, {"nonStringDescription", "'description' field should be a string"},
	{"missingDescription", "No description"}, {"missingReadme", "No README data"},
	{"nonEmailUrlBugsString", "Bug string field must be url, email, or {email,url}"},
	{"nonUrlBugsUrlField", "bugs.url field must be a string url. Deleted."},
	{"nonEmailBugsEmailField", "bugs.email field must be a string email. Deleted."},
	{"emptyNormalizedBugs", "Normalized value of bugs field is an empty object. Deleted."},
	{"nonUrlHomepage", "homepage field must be a string url. Deleted."}, {"missingProtocolHomepage", "homepage field must start with a protocol."},
	{"typo", "%s should probably be %s."},
}
