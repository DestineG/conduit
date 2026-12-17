# Input patch fixtures

Each .pb file contains one unframed, deterministic SessionDetailPatch. Decode with SessionDetailPatch.fromBuffer(bytes). The detail field is present even in clear.pb, where pendingInputs is empty and replaces the previous list.

- desktop_only.pb contains one single-select and one multi-select question.
- text.pb contains a single text prompt.
- incomplete.pb contains a desktop-only reminder without recoverable options.
- clear.pb clears the Antigravity example.

Regenerate by setting UPDATE_INPUT_VECTORS=1 and running go test -count=1 -run TestInputPatchVectors ./internal/api from gateway.
