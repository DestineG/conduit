package core_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv1 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v1"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

func TestFileAccessWhitelistTraversalAndSensitiveBlacklist(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "workspace")
	outside := filepath.Join(tmp, "outside")
	brain := filepath.Join(tmp, "brain")
	convBrain := filepath.Join(brain, "conv-1")
	inbox := filepath.Join(tmp, "inbox")
	for _, d := range []string{ws, outside, convBrain, inbox} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	_ = os.WriteFile(filepath.Join(ws, "main.go"), []byte("package main\nfunc main() {}\n"), 0o600)
	_ = os.WriteFile(filepath.Join(ws, ".env"), []byte("SECRET=123\n"), 0o600)
	_ = os.WriteFile(filepath.Join(ws, ".env.local"), []byte("SECRET=456\n"), 0o600)
	_ = os.WriteFile(filepath.Join(ws, "private.key"), []byte("KEY"), 0o600)
	_ = os.WriteFile(filepath.Join(ws, "id_rsa"), []byte("SSH"), 0o600)
	_ = os.WriteFile(filepath.Join(ws, "auth.json"), []byte("{}"), 0o600)
	_ = os.WriteFile(filepath.Join(ws, "gateway.db"), []byte("SQLite"), 0o600)
	_ = os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("outside"), 0o600)
	_ = os.WriteFile(filepath.Join(convBrain, "walkthrough.md"), []byte("# Artifact\n"), 0o600)
	_ = os.WriteFile(filepath.Join(inbox, "upload.txt"), []byte("inbox content"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	gw.SetBrainRoot(brain)
	gw.SetInboxDir(inbox)

	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:     "agy:conv-1",
		AgentId:       "antigravity",
		NativeId:      "conv-1",
		WorkspaceRoot: ws,
	})

	callPrepare := func(ns, p string) *conduitv1.CommandResult {
		payload, _ := json.Marshal(map[string]string{"path": p})
		return gw.HandleCommand(context.Background(), nil, &conduitv1.Command{
			CmdId: "prep-" + p,
			Body: &conduitv1.Command_InvokeExtension{
				InvokeExtension: &conduitv1.InvokeExtensionRequest{
					SessionId:   "agy:conv-1",
					Namespace:   ns,
					Method:      "prepare",
					PayloadJson: string(payload),
				},
			},
		})
	}

	// 1. Workspace file via file:/// URI + #L1-L2 anchor -> OK + inline preview_text.
	fileURI := "file:///" + filepath.ToSlash(filepath.Join(ws, "main.go")) + "#L1-L2"
	res := callPrepare("conduit.file", fileURI)
	if !res.GetOk() {
		t.Fatalf("expected workspace file:/// prepare OK, got %+v", res.GetError())
	}
	var meta map[string]any
	_ = json.Unmarshal([]byte(res.GetInvokeExtension().GetPayloadJson()), &meta)
	if meta["can_preview"] != true || !strings.Contains(meta["preview_text"].(string), "package main") {
		t.Fatalf("unexpected workspace preview response: %+v", meta)
	}

	// 2. Brain artifact & inbox file -> OK (also test conduit.file.v1 alias).
	if r := callPrepare("conduit.file.v1", filepath.Join(convBrain, "walkthrough.md")); !r.GetOk() {
		t.Fatalf("expected brain artifact prepare OK, got %+v", r.GetError())
	}
	if r := callPrepare("conduit.file", filepath.Join(inbox, "upload.txt")); !r.GetOk() {
		t.Fatalf("expected inbox file prepare OK, got %+v", r.GetError())
	}

	// 3. Path traversal outside allowed roots -> FORBIDDEN.
	trav := callPrepare("conduit.file", `..\outside\secret.txt`)
	if trav.GetOk() || trav.GetError().GetCode() != conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected FORBIDDEN for traversal, got ok=%v err=%+v", trav.GetOk(), trav.GetError())
	}

	// 4. Sensitive files inside workspace -> FORBIDDEN.
	for _, bad := range []string{".env", ".env.local", "private.key", "id_rsa", "auth.json", "gateway.db"} {
		r := callPrepare("conduit.file", filepath.Join(ws, bad))
		if r.GetOk() || r.GetError().GetCode() != conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN {
			t.Fatalf("expected FORBIDDEN for sensitive file %q, got ok=%v err=%+v", bad, r.GetOk(), r.GetError())
		}
	}
}

func TestFileAccess512KiBPreviewBoundaryAndStreamingFetchBlob(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	_ = os.MkdirAll(ws, 0o755)

	// 600 KiB text file (> 512 KiB boundary)
	bigText := bytes.Repeat([]byte("0123456789abcdef"), (600*1024)/16)
	bigPath := filepath.Join(ws, "large.log")
	if err := os.WriteFile(bigPath, bigText, 0o600); err != nil {
		t.Fatal(err)
	}

	// Small PNG image
	pngBytes := []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 1, 2, 3, 4}
	pngPath := filepath.Join(ws, "diagram.png")
	if err := os.WriteFile(pngPath, pngBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:     "codex:t1",
		AgentId:       "codex",
		WorkspaceRoot: ws,
	})

	ctx := context.Background()
	pBig, _ := json.Marshal(map[string]string{"path": bigPath})
	resBig := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "prep-big",
		Body: &conduitv1.Command_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionRequest{
				SessionId:   "codex:t1",
				Namespace:   "conduit.file",
				Method:      "prepare",
				PayloadJson: string(pBig),
			},
		},
	})
	if !resBig.GetOk() {
		t.Fatalf("prepare big.log failed: %+v", resBig.GetError())
	}
	var bigMeta map[string]any
	_ = json.Unmarshal([]byte(resBig.GetInvokeExtension().GetPayloadJson()), &bigMeta)
	if bigMeta["can_preview"] != false {
		t.Fatalf("expected can_preview=false for 600 KiB text, got %+v", bigMeta)
	}
	if _, hasPreview := bigMeta["preview_text"]; hasPreview {
		t.Fatalf("expected no preview_text for >512 KiB text")
	}
	blobID := bigMeta["blob_id"].(string)

	// Stream the entire 600 KiB file via FetchBlob in 256 KiB chunks.
	var reassembled bytes.Buffer
	var offset uint64
	chunks := 0
	for {
		fr := gw.HandleCommand(ctx, nil, &conduitv1.Command{
			CmdId: "fb",
			Body: &conduitv1.Command_FetchBlob{
				FetchBlob: &conduitv1.FetchBlobRequest{
					BlobId:   blobID,
					Offset:   offset,
					MaxBytes: 256 * 1024,
				},
			},
		})
		if !fr.GetOk() {
			t.Fatalf("FetchBlob offset=%d failed: %+v", offset, fr.GetError())
		}
		fb := fr.GetFetchBlob()
		reassembled.Write(fb.Data)
		offset = fb.NextOffset
		chunks++
		if fb.Eof {
			break
		}
	}
	if chunks != 3 || !bytes.Equal(reassembled.Bytes(), bigText) {
		t.Fatalf("expected 3 chunks & exact 600 KiB content, got chunks=%d len=%d", chunks, reassembled.Len())
	}

	// Verify PNG image gets can_preview=true and blob_id.
	pPng, _ := json.Marshal(map[string]string{"path": pngPath})
	resPng := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "prep-png",
		Body: &conduitv1.Command_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionRequest{
				SessionId:   "codex:t1",
				Namespace:   "conduit.file",
				Method:      "prepare",
				PayloadJson: string(pPng),
			},
		},
	})
	var pngMeta map[string]any
	_ = json.Unmarshal([]byte(resPng.GetInvokeExtension().GetPayloadJson()), &pngMeta)
	if pngMeta["can_preview"] != true || pngMeta["is_text"] != false || pngMeta["blob_id"] == "" {
		t.Fatalf("unexpected PNG metadata: %+v", pngMeta)
	}
}

func TestUploadBlobChunkOver20MiBStreaming(t *testing.T) {
	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	gw.SetInboxDir(filepath.Join(t.TempDir(), "inbox"))

	const totalSize = 22 * 1024 * 1024 // 22 MiB (> old 20 MiB cap)
	const chunkSize = 256 * 1024
	chunk := bytes.Repeat([]byte("A"), chunkSize)
	expectedHash := sha256.New()

	ctx := context.Background()
	var finalBlobID string
	for off := 0; off < totalSize; off += chunkSize {
		n := chunkSize
		if off+n > totalSize {
			n = totalSize - off
		}
		isLast := off+n == totalSize
		expectedHash.Write(chunk[:n])
		res := gw.HandleCommand(ctx, nil, &conduitv1.Command{
			CmdId: "up-big",
			Body: &conduitv1.Command_UploadBlobChunk{
				UploadBlobChunk: &conduitv1.UploadBlobChunkRequest{
					UploadId:       "u-22mb",
					SessionId:      "s-1",
					Filename:       "big_archive.bin",
					MimeType:       "application/octet-stream",
					TotalSizeBytes: totalSize,
					Offset:         int64(off),
					Data:           chunk[:n],
					IsLast:         isLast,
				},
			},
		})
		if !res.GetOk() {
			t.Fatalf("upload chunk offset=%d failed: %+v", off, res.GetError())
		}
		if isLast {
			up := res.GetUploadBlobChunk()
			if !up.Completed || up.SizeBytes != totalSize || up.Sha256Hex != hex.EncodeToString(expectedHash.Sum(nil)) {
				t.Fatalf("unexpected final 22 MiB upload resp: %+v", up)
			}
			finalBlobID = up.BlobId
		}
	}

	// Verify FetchBlob can stream the tail of the 22 MiB file directly from disk.
	tailRes := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "fb-tail",
		Body: &conduitv1.Command_FetchBlob{
			FetchBlob: &conduitv1.FetchBlobRequest{
				BlobId:   finalBlobID,
				Offset:   totalSize - 1024,
				MaxBytes: 4096,
			},
		},
	})
	if !tailRes.GetOk() || !tailRes.GetFetchBlob().GetEof() || len(tailRes.GetFetchBlob().GetData()) != 1024 {
		t.Fatalf("unexpected 22 MiB FetchBlob tail: %+v", tailRes)
	}
}

type stubWorkspaceRootsAdapter struct {
	stubUsageQueueAdapter
	roots []string
}

func (a *stubWorkspaceRootsAdapter) ListWorkspaceRoots() []string { return a.roots }

func TestFileAccessTier2RegisteredRootTier3ExactRefAndHardDeny(t *testing.T) {
	tmp := t.TempDir()
	projRoot := filepath.Join(tmp, "registered_project")
	unregisteredDir := filepath.Join(tmp, "exported_dir")
	sshDir := filepath.Join(tmp, ".ssh")
	for _, d := range []string{projRoot, unregisteredDir, sshDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	apkPath := filepath.Join(projRoot, "app-release.apk")
	refFile := filepath.Join(unregisteredDir, "report.md")
	siblingFile := filepath.Join(unregisteredDir, "unreferenced_sibling.md")
	sshKey := filepath.Join(sshDir, "config")
	envFile := filepath.Join(unregisteredDir, ".env")
	_ = os.WriteFile(apkPath, []byte("PK\x03\x04fakeapk"), 0o600)
	_ = os.WriteFile(refFile, []byte("# Report\n"), 0o600)
	_ = os.WriteFile(siblingFile, []byte("secret sibling\n"), 0o600)
	_ = os.WriteFile(sshKey, []byte("Host *"), 0o600)
	_ = os.WriteFile(envFile, []byte("TOKEN=xyz"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	ctx := context.Background()

	// Register adapter exposing registered_project + a drive root (which MUST be filtered out!).
	home, _ := os.UserHomeDir()
	adp := &stubWorkspaceRootsAdapter{
		stubUsageQueueAdapter: stubUsageQueueAdapter{id: "stub"},
		roots:                 []string{projRoot, filepath.VolumeName(tmp) + `\`, home},
	}
	_ = gw.RegisterAdapter(ctx, adp)

	// Session with empty WorkspaceRoot (like "长期维护项目").
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:     "stub:no-ws",
		AgentId:       "stub",
		WorkspaceRoot: "",
	})

	// Publish an Assistant message referencing refFile, sshKey, and envFile via file:/// links.
	_, _ = gw.PublishEvent(&conduitv1.SessionEvent{
		SchemaVersion: 1,
		SessionId:     "stub:no-ws",
		TsMs:          time.Now().UnixMilli(),
		ItemId:        "asst-1",
		Payload: &conduitv1.SessionEvent_ItemCompleted{
			ItemCompleted: &conduitv1.ItemCompletedEvent{
				Item: &conduitv1.Item{
					ItemId: "asst-1",
					Kind:   conduitv1.ItemKind_ITEM_KIND_MARKDOWN,
					Text: "See [report](file:///" + filepath.ToSlash(refFile) + ") and [ssh](file:///" + filepath.ToSlash(sshKey) + ") and [env](file:///" + filepath.ToSlash(envFile) + ")",
				},
			},
		},
	})

	callPrepare := func(p string) *conduitv1.CommandResult {
		payload, _ := json.Marshal(map[string]string{"path": p})
		return gw.HandleCommand(ctx, nil, &conduitv1.Command{
			CmdId: "prep",
			Body: &conduitv1.Command_InvokeExtension{
				InvokeExtension: &conduitv1.InvokeExtensionRequest{
					SessionId:   "stub:no-ws",
					Namespace:   "conduit.file",
					Method:      "prepare",
					PayloadJson: string(payload),
				},
			},
		})
	}

	// 1. Tier 2: Empty-workspace session allows app-release.apk under registered project root with .apk MIME.
	apkRes := callPrepare("file:///" + filepath.ToSlash(apkPath))
	if !apkRes.GetOk() {
		t.Fatalf("expected Tier 2 registered project apk allowed, got %+v", apkRes.GetError())
	}
	var apkMeta map[string]any
	_ = json.Unmarshal([]byte(apkRes.GetInvokeExtension().GetPayloadJson()), &apkMeta)
	if apkMeta["mime_type"] != "application/vnd.android.package-archive" {
		t.Fatalf("expected .apk MIME application/vnd.android.package-archive, got %v", apkMeta["mime_type"])
	}

	// 2. Tier 3: Exact file referenced by Assistant in this session is allowed, but unreferenced sibling in same dir is FORBIDDEN!
	if r := callPrepare(refFile); !r.GetOk() {
		t.Fatalf("expected Tier 3 referenced file allowed, got %+v", r.GetError())
	}
	if r := callPrepare(siblingFile); r.GetOk() || r.GetError().GetCode() != conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected unreferenced sibling file FORBIDDEN, got ok=%v err=%+v", r.GetOk(), r.GetError())
	}

	// 3. Hard-deny layer: Even when referenced via file:/// by Assistant, .ssh/* and .env MUST remain FORBIDDEN!
	for _, blocked := range []string{sshKey, envFile} {
		if r := callPrepare(blocked); r.GetOk() || r.GetError().GetCode() != conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN {
			t.Fatalf("expected hard-denied %q to be FORBIDDEN even when referenced, got ok=%v err=%+v", blocked, r.GetOk(), r.GetError())
		}
	}
}

func TestFileThumbnailDownscaleAndHardDeny(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	sshDir := filepath.Join(tmp, ".ssh")
	_ = os.MkdirAll(ws, 0o755)
	_ = os.MkdirAll(sshDir, 0o755)

	// Create an 800x400 PNG image inside ws.
	img := image.NewRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 50, G: 150, B: 220, A: 255})
		}
	}
	imgPath := filepath.Join(ws, "wide.png")
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	// Blocked image in .ssh
	sshImg := filepath.Join(sshDir, "secret.png")
	_ = os.WriteFile(sshImg, []byte{0x89, 'P', 'N', 'G'}, 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	_ = gw.UpsertSession(&conduitv1.Session{
		SessionId:     "agy:thumb-1",
		AgentId:       "antigravity",
		WorkspaceRoot: ws,
	})

	ctx := context.Background()
	p, _ := json.Marshal(map[string]any{"path": imgPath, "max_dim": 360})
	res := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "thumb-ok",
		Body: &conduitv1.Command_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionRequest{
				SessionId:   "agy:thumb-1",
				Namespace:   "conduit.file.v1",
				Method:      "thumbnail",
				PayloadJson: string(p),
			},
		},
	})
	if !res.GetOk() {
		t.Fatalf("thumbnail failed: %+v", res.GetError())
	}
	var out struct {
		OK           bool   `json:"ok"`
		MimeType     string `json:"mime_type"`
		ThumbnailB64 string `json:"thumbnail_b64"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
	}
	if err := json.Unmarshal([]byte(res.GetInvokeExtension().GetPayloadJson()), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.MimeType != "image/jpeg" || out.Width != 360 || out.Height != 180 {
		t.Fatalf("expected 360x180 JPEG thumbnail, got %+v", out)
	}
	rawThumb, err := base64.StdEncoding.DecodeString(out.ThumbnailB64)
	if err != nil || len(rawThumb) < 100 {
		t.Fatalf("invalid thumbnail_b64: len=%d err=%v", len(rawThumb), err)
	}

	// Hard-deny .ssh image MUST return FORBIDDEN.
	pBad, _ := json.Marshal(map[string]any{"path": sshImg, "max_dim": 360})
	badRes := gw.HandleCommand(ctx, nil, &conduitv1.Command{
		CmdId: "thumb-bad",
		Body: &conduitv1.Command_InvokeExtension{
			InvokeExtension: &conduitv1.InvokeExtensionRequest{
				SessionId:   "agy:thumb-1",
				Namespace:   "conduit.file.v1",
				Method:      "thumbnail",
				PayloadJson: string(pBad),
			},
		},
	})
	if badRes.GetOk() || badRes.GetError().GetCode() != conduitv1.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected FORBIDDEN for .ssh thumbnail, got ok=%v err=%+v", badRes.GetOk(), badRes.GetError())
	}
}

func TestUploadToProjectInboxGitExcludeAndUUIDIsolation(t *testing.T) {
	tmp := t.TempDir()
	wsA := filepath.Join(tmp, "projA")
	wsB := filepath.Join(tmp, "projB")
	_ = os.MkdirAll(filepath.Join(wsA, ".git", "info"), 0o755)
	_ = os.MkdirAll(filepath.Join(wsB, ".git", "info"), 0o755)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	// Note: do NOT call SetInboxDir so resolveInboxDirForSessionLocked uses <WorkspaceRoot>/.conduit/inbox!

	_ = gw.UpsertSession(&conduitv1.Session{SessionId: "sA", AgentId: "mock", WorkspaceRoot: wsA})
	_ = gw.UpsertSession(&conduitv1.Session{SessionId: "sB", AgentId: "mock", WorkspaceRoot: wsB})

	ctx := context.Background()
	upload := func(uid, sid string) string {
		res := gw.HandleCommand(ctx, nil, &conduitv1.Command{
			CmdId: uid,
			Body: &conduitv1.Command_UploadBlobChunk{
				UploadBlobChunk: &conduitv1.UploadBlobChunkRequest{
					UploadId:       uid,
					SessionId:      sid,
					Filename:       "same.txt",
					MimeType:       "text/plain",
					TotalSizeBytes: 9,
					Offset:         0,
					Data:           []byte("identical"),
					IsLast:         true,
				},
			},
		})
		if !res.GetOk() || !res.GetUploadBlobChunk().GetCompleted() {
			t.Fatalf("upload %s failed: %+v", uid, res.GetError())
		}
		return res.GetUploadBlobChunk().GetBlobId()
	}

	blobA := upload("uA", "sA")
	blobB := upload("uB", "sB")
	if blobA == blobB {
		t.Fatalf("expected distinct UUID blob_ids across projects for identical content, both got %q", blobA)
	}
	fpA, _, _, _ := gw.ResolveBlobFile(blobA)
	fpB, _, _, _ := gw.ResolveBlobFile(blobB)
	if !strings.HasPrefix(fpA, filepath.Join(wsA, ".conduit", "inbox")) {
		t.Fatalf("expected projA upload under <wsA>/.conduit/inbox, got %q", fpA)
	}
	if !strings.HasPrefix(fpB, filepath.Join(wsB, ".conduit", "inbox")) {
		t.Fatalf("expected projB upload under <wsB>/.conduit/inbox, got %q", fpB)
	}

	// Verify .git/info/exclude contains ".conduit/" exactly once (idempotent).
	_ = upload("uA2", "sA")
	excl, err := os.ReadFile(filepath.Join(wsA, ".git", "info", "exclude"))
	if err != nil {
		t.Fatalf("expected .git/info/exclude created: %v", err)
	}
	if strings.Count(string(excl), ".conduit/") != 1 {
		t.Fatalf("expected '.conduit/' written idempotently once, got %q", string(excl))
	}
}
