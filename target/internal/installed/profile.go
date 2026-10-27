package installed

// Profile names deliberately selected documentary dependencies, not a recovered
// historical lock. No runtime source retrieval or JS evaluation is performed.
const Profile = "static-compat-v1: read-installed@4.0.3 read-package-json@2.0.0 normalize-package-data@2.0.0 hosted-git-info@2.1.4 readdir-scoped-modules@1.0.0 glob@5.0.3 semver@5.5.0"

// Transitive matching inputs inspected statically: minimatch 2.0.1,
// brace-expansion 1.0.0, balanced-match 0.2.0, concat-map 0.0.0. Only the five
// patterns actually requested by read-json are implemented, not the public
// minimatch/brace APIs. They add no runtime modules or downloads. Exact URLs,
// hashes and attribution are in THIRD_PARTY_NOTICES.md and F-003 BUILD.md.
// slide/asyncMap and glob's once/inflight scheduling are replaced by the
// architecture-selected sequential scan; util-extend's shallow option copy is
// represented by the value-carrier copy. Native FS/path, shared ordered DecodeJSON
// and compatible Go diagnostics replace graceful-fs/json-parse-helpfulerror/
// debuglog plumbing. No transitive data table is omitted by those substitutions.
