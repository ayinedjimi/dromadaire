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
