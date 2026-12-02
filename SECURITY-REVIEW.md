# Security Review Findings

Review scope: document generation and the related UI files listed in the review request. Findings below are based on the code inspected and are not remediated in this commit.

## Findings

### HIGH — Generated HTML can access the application origin

**Files:** `app/ui/app/src/components/ArtifactPreviewPanel.tsx:450`, `app/ui/app/src/components/ArtifactRenderer.tsx:225`, `app/ui/app/src/lib/renderers.ts:295`

The HTML artifact preview iframe enables both `allow-scripts` and `allow-same-origin`. This combination allows same-origin artifact script to reach the parent application's DOM and APIs. The “Open in new tab” flow also opens generated HTML/JS without a sandbox.

**Impact:** If untrusted or prompt-injected artifact content is rendered, it may access or modify application state and invoke same-origin APIs.

**Recommendation:** Render untrusted HTML with a sandboxed opaque origin (for example, omit `allow-same-origin`) and do not open it in a context that can access the application origin.

### MEDIUM — Workbook strings beginning with `=` become executable formulas

**File:** `app/tools/doc_xlsx.go:135-142`

The XLSX generation path passes any string beginning with `=` to `SetCellFormula`. Model-generated or externally sourced cell content can therefore become a live Excel formula, including formulas such as `WEBSERVICE` or `HYPERLINK`.

**Impact:** Opening a generated workbook may execute formulas, potentially making network requests or exposing workbook data depending on the user's spreadsheet application and settings. Formula support is explicitly advertised by the tool, so this is a data-trust boundary rather than an accidental parser behavior.

**Recommendation:** Treat arbitrary strings as text. Support formulas only via an explicitly structured and suitably restricted formula input.

### LOW — Theme toggle can fail silently while settings are unavailable

**Files:** `app/ui/app/src/components/layout/layout.tsx:30-37`, `app/ui/app/src/hooks/useSettings.ts:106-116`

The theme toggle calls `setSettings`, which returns without applying the update when settings data is unavailable. The UI does not report that no change occurred.

**Impact:** During settings loading or query failure, a user can click the toggle without the requested theme change being persisted or applied. This is a correctness/usability issue, not a direct security vulnerability.

**Recommendation:** Disable the control until settings are loaded and surface settings update/query failures.

## Model Loading and Dependency Audit (2026-12-02)

The scoped audit did not confirm a model scheduling, GPU allocation, mutex/deadlock, download integrity, hot-swap, or inference-recovery defect. This is a source review, not a proof of race-freedom or a hardware/runtime stress test.

### MEDIUM — Dependencies conflict with the stated MIT/BSD-3-only license policy

**File:** `go.mod:73-74` for the newly added modules; other dependencies are in indirect requirements throughout the resolved module graph.

The Excelize dependency path adds `github.com/richardlehane/mscfb@v1.0.9` and `github.com/richardlehane/msoleps@v1.0.6`, both Apache-2.0. The resolved graph also contains Apache-2.0 dependencies `github.com/apache/arrow/go/arrow`, `github.com/bytedance/sonic`, `github.com/bytedance/sonic/loader`, `github.com/cloudwego/base64x`, `github.com/cloudwego/iasm`, `github.com/containerd/console`, `github.com/google/flatbuffers`, `github.com/inconshreveable/mousetrap`, `github.com/modern-go/concurrent`, `github.com/modern-go/reflect2`, `github.com/spf13/cobra`, `github.com/tkrajina/go-reflector`, `github.com/tkrajina/typescriptify-golang-structs`, `github.com/wk8/go-ordered-map/v2`, and Apache-licensed portions of `gopkg.in/yaml.v3`. It also includes BSD-2-Clause `github.com/chewxy/math32` and `github.com/nlpodyssey/gopickle`, and ISC-licensed `github.com/davecgh/go-spew`. These licenses are outside the stated MIT/BSD-3-only policy. Licenses for `github.com/dgryski/trifles` and `github.com/pdevine/tensor` could not be established in this review.

**Impact:** The dependency graph may not comply with the project's distribution policy. The two Apache-2.0 modules above are part of the newly added Excelize path; the remaining dependencies were already present in the broader graph.

**Recommendation:** Resolve the policy conflict by replacing/removing affected dependencies or obtaining explicit license-policy exceptions, and verify unresolved upstream licenses before distribution.

### Dependency intelligence and network review limitations

As of 2026-12-02, the OSV check returned DoS advisories and an `x/crypto` OpenPGP advisory for code not imported by the application; no applicable non-DoS dependency vulnerability was confirmed. This is not a CVE-free attestation. Version comparison found newer releases for some modules, including `golang.org/x/image`, `golang.org/x/crypto`, `golang.org/x/net`, and `golang.org/x/sys`; newer versions alone were not treated as a security finding.

Static inspection did not confirm automatic telemetry or phone-home behavior in the application paths or the newly added document dependencies. Some dependencies expose optional network-capable APIs, but no runtime network-capture audit was performed, so this is not proof that all code paths are network-silent. The license scan covered the resolved module graph, not historical versions appearing only in `go.sum`.
