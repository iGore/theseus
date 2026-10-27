# F-003 selected static profile

Go reimplementations refer to read-installed 4.0.3, read-package-json 2.0.0,
normalize-package-data 2.0.0, hosted-git-info 2.1.4, readdir-scoped-modules 1.0.0,
glob 5.0.3 and npm semver 5.5.0. These are documentary target selections, not
recovered historical installation provenance. No JavaScript is executed or shipped.
Masterminds semver v3.5.0 comparison primitives retain their upstream MIT license
in the Go module distribution. Source hashes and outstanding completeness work
are recorded in specs/installed-dependency-graph/BUILD.md.

## normalize-package-data 2.0.0 (BSD-2-Clause)

This package contains code originally written by Isaac Z. Schlueter.
Used with permission.

Copyright (c) Meryn Stol ("Author")
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

1. Redistributions of source code must retain the above copyright
   notice, this list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright
   notice, this list of conditions and the following disclaimer in the
   documentation and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE AUTHOR AND CONTRIBUTORS ``AS IS'' AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR
PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS
BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR
BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY,
WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE
OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN
IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

## ISC ports

read-installed and read-package-json: Copyright (c) Isaac Z. Schlueter.
hosted-git-info: Copyright (c) 2015, Rebecca Turner.
semver, readdir-scoped-modules and glob: Copyright (c) Isaac Z. Schlueter
and Contributors.

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND
FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
PERFORMANCE OF THIS SOFTWARE.

## Ancillary Stack

Copyright (c) 2012, Yahoo! Inc. All rights reserved.
Code licensed under the BSD License: http://yuilibrary.com/license/
Original source notice retained from source/lib/stack.js. The pinned source/LICENSE
supplies the BSD-3-Clause redistribution text reproduced below. This also covers
the application/classifier/report/derivation rules adapted from license-checker
25.0.1 (source commit de6e9a42513aa38a58efc6b202ee5281ed61f486).

Copyright 2012 Yahoo Inc.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:
    * Redistributions of source code must retain the above copyright
      notice, this list of conditions and the following disclaimer.
    * Redistributions in binary form must reproduce the above copyright
      notice, this list of conditions and the following disclaimer in the
      documentation and/or other materials provided with the distribution.
    * Neither the name of the Yahoo! Inc. nor the
      names of its contributors may be used to endorse or promote products
      derived from this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL YAHOO! INC. BE LIABLE FOR ANY
DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

## Additional distribution notices

The target is a Go adaptation, not unmodified upstream JavaScript. Complete
selected SPDX lists and range ranks are unchanged except documented representation
changes; algorithm ports have been modified to use Go's typed dynamic model.

- nopt 4.0.1: full upstream notice in internal/args/LICENSE.nopt (ISC).
- debug 3.1.0: full MIT attribution in NOTICE.
- treeify/chalk/supports-color/ansi-styles/has-flag: THIRD_PARTY_NOTICES_F006.
- spdx-expression-parse 3.0.0, spdx-license-ids 3.0.0, spdx-exceptions 2.1.0:
  internal/spdxcompat/data/NOTICE.txt (MIT, CC0-1.0, CC-BY-3.0 respectively).
- spdx-correct 3.0.0: Copyright 2015 Kyle E. Mitchell, Apache-2.0. Full
  license: internal/spdxcompat/policydata/LICENSE.apache-2.0, retrieved from
  https://unpkg.com/spdx-correct@3.0.0/LICENSE. Algorithm and asset hashes:
  internal/spdxcompat/policydata/NOTICE.txt.
- spdx-satisfies 4.0.0, spdx-compare 1.0.0, spdx-ranges 2.0.0: full MIT notice
  in internal/spdxcompat/policydata/NOTICE.txt. Ranges metadata also declares
  CC-BY-3.0 / The Linux Foundation; both notices and the license link are retained.

Distribute these referenced notices/licenses with the binary. These provenance
selections do not establish a historical installed dependency lockfile.

### Independently re-read static license inputs (2026-10-27)

All URLs use https://unpkg.com/ and are version-pinned; no source was executed.

| Path | SHA256 of retrieved license/attribution bytes |
|---|---|
| read-installed@4.0.3/LICENSE | 5ffe28e7ade7d8f10d85d5337a73fd793dac5c462fb9a28fbf8c5046c7fbca3b |
| read-package-json@2.0.0/LICENSE | 69be713b3d6c33e0dba76c4d23d986d568593abca04ce47d75162af255d6a345 |
| normalize-package-data@2.0.0/LICENSE | 4f9a4635316d57972c0308000617a2f7a89e1929abae2181abbef99b8ad91022 |
| hosted-git-info@2.1.4/LICENSE | c1476ec53119cd4c8370f91f5152ac76312a29b4fae2d49b5e0e0970fe0fa5ee |
| readdir-scoped-modules@1.0.0/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| glob@5.0.3/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| semver@5.5.0/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| nopt@4.0.1/LICENSE | 4ec3d4c66cd87f5c8d8ad911b10f99bf27cb00cdfcff82621956e379186b016b |
| spdx-expression-parse@3.0.0/AUTHORS | 44ba6c2bc625f3b99bce248a62b29b088538f4f337f9e04679547c1195e634a4 |

The ISC text above retains these permission/disclaimer terms; internal/args/LICENSE.nopt
retains the full ISC terms with a target-port header and different line wrapping,
not byte identity to the upstream LICENSE hash. Full port source/data URL
and content-hash inventories remain in each specs/<use-case>/BUILD.md.

## F-003 transitive matching contracts (static inspection)

Additional documentary selections: minimatch 2.0.1 (Isaac Z. Schlueter),
brace-expansion 1.0.0 and balanced-match 0.2.0 (Copyright (c) 2013 Julian
Gruber), concat-map 0.0.0 (James Halliday), all MIT. util-extend 1.0.1 retains
Copyright Joyent, Inc. and other Node contributors (MIT). No upstream JS files
or generic brace/matching runtime are shipped. The five used patterns are Go
implementations; these static reads verify their dot/globstar/brace/class rules.
slide 1.1.3 async-map is documentary scheduling evidence; sequential per-scan
state is an explicit target choice, not a reconstruction of asynchronous arrival.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies
of the Software, and to permit persons to whom the Software is furnished to do
so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

All paths below have prefix https://unpkg.com/; SHA256 is of the complete
retrieved bytes, not target output. These are selected lower-bound documentary
inputs, not a recovered dependency lock or additions to go.mod.

| Static path | SHA256 |
|---|---|
| minimatch@2.0.1/minimatch.js | fb35c1215330b02051206f071c1b5976572fc4b23abbb37159e6adf016d61ea5 |
| minimatch@2.0.1/LICENSE | ab95d69fc43021e0451b5021ff09fbc89ee6f9199354397f18fe7ce3f4b50554 |
| brace-expansion@1.0.0/index.js | c00a68258bbfc0036b4224193add872fa29410f652f53d8074a00c83ee31fc83 |
| brace-expansion@1.0.0/README.md (full MIT terms) | 9582f77a6f374baccf58fb53fab250a722234491acfbbe3cc90c487d212032f2 |
| balanced-match@0.2.0/index.js | 27cdb7d953371ef11ddeecd649eb60e3e4a3e1a5433c2cb23336a3029e89587c |
| balanced-match@0.2.0/README.md (full MIT terms) | 4e7904a31092849de212a1a33548078687832bcd833aabae7863493b6a78b2f7 |
| concat-map@0.0.0/index.js | 34f81119e712450a5b4cbb0c1e32c0de674077323a68e702dc380538bd807937 |
| concat-map@0.0.0/package.json (MIT metadata) | ffbe2ac9489bf74408f7be99f287c85afabd2ce9b0a2d93c12c0f43d509908f7 |
| glob@5.0.3/sync.js | 6d36c16ee961e8647d5b036ba2fae87f910237dbfb19babf89e8bfdbd769a57e |
| slide@1.1.3/lib/async-map.js | 1d38e1745c1d569e44403c3bf6201573f5b4c814b81c8158352a5f9424ad31b8 |
| util-extend@1.0.1/extend.js | 53b5c4b8154b23d3fcc0e8e34385fbf8a55a239850601519066d837cc6c31de9 |

brace-expansion 1.0.0 has no LICENSE file in its published file inventory;
the full license was verified in its README instead (not inferred from a 404).
