package core_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/adapter"
	"github.com/conduit-dev/conduit/gateway/internal/core"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type stubAuthorizedAdapter struct {
	id         string
	authRoots  map[string][]string
	wsRoots    []string
}

func (s *stubAuthorizedAdapter) Info() *conduitv2.AgentInfo {
	return &conduitv2.AgentInfo{AgentId: s.id, DisplayName: "Stub", Available: true}
}
func (s *stubAuthorizedAdapter) Init(ctx context.Context, sink adapter.EventSink) error { return nil }
func (s *stubAuthorizedAdapter) ListSessions(ctx context.Context) ([]*conduitv2.Session, error) {
	return nil, nil
}
func (s *stubAuthorizedAdapter) CreateSession(ctx context.Context, req *conduitv2.CreateSessionRequest) (*conduitv2.Session, error) {
	return nil, nil
}
func (s *stubAuthorizedAdapter) SendTurn(ctx context.Context, sessionID string, req *conduitv2.SendTurnRequest) (string, error) {
	return "t1", nil
}
func (s *stubAuthorizedAdapter) CancelTurn(ctx context.Context, sessionID, turnID, reason string) (bool, string, error) {
	return false, "", nil
}
func (s *stubAuthorizedAdapter) OnApprovalResolved(ctx context.Context, approval *conduitv2.Approval) error {
	return nil
}
func (s *stubAuthorizedAdapter) InvokeExtension(ctx context.Context, sessionID, namespace, method, payloadJSON string) (string, error) {
	return "", nil
}
func (s *stubAuthorizedAdapter) AuthorizedRoots(sessionID string) []string {
	return s.authRoots[sessionID]
}
func (s *stubAuthorizedAdapter) ListWorkspaceRoots() []string {
	return s.wsRoots
}

func TestFileAccessWhitelistTraversalAndSensitiveBlacklist(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "workspace")
	outside := filepath.Join(tmp, "outside")
	convBrain := filepath.Join(tmp, "brain", "conv-1")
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
	defer gw.Close()
	gw.SetInboxDir(inbox)

	_ = gw.RegisterAdapter(context.Background(), &stubAuthorizedAdapter{
		id: "antigravity",
		authRoots: map[string][]string{
			"agy:conv-1": {convBrain},
		},
	})

	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "agy:conv-1",
		AgentId:   "antigravity",
		NativeId:  "conv-1",
		Project:   &conduitv2.ProjectRef{WorkspaceRoot: ws},
	})

	callPrepare := func(p string) *conduitv2.CommandResult {
		return gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
			CmdId: "prep-" + p,
			Body: &conduitv2.Command_PrepareFileAccess{
				PrepareFileAccess: &conduitv2.PrepareFileAccessRequest{
					SessionId: "agy:conv-1",
					Path:      p,
				},
			},
		})
	}

	// 1. Workspace file via file:/// URI + #L1-L2 anchor -> OK + inline preview_text.
	fileURI := "file:///" + filepath.ToSlash(filepath.Join(ws, "main.go")) + "#L1-L2"
	res := callPrepare(fileURI)
	if !res.GetOk() {
		t.Fatalf("expected workspace file:/// prepare OK, got %+v", res.GetError())
	}
	prep := res.GetPrepareFileAccess()
	if !prep.CanPreview || !strings.Contains(prep.PreviewText, "package main") {
		t.Fatalf("unexpected workspace preview response: %+v", prep)
	}

	// 2. Adapter-authorized artifact root & inbox file -> OK.
	if r := callPrepare(filepath.Join(convBrain, "walkthrough.md")); !r.GetOk() {
		t.Fatalf("expected authorized root artifact prepare OK, got %+v", r.GetError())
	}
	if r := callPrepare(filepath.Join(inbox, "upload.txt")); !r.GetOk() {
		t.Fatalf("expected inbox file prepare OK, got %+v", r.GetError())
	}

	// 3. Path traversal outside allowed roots -> FORBIDDEN.
	trav := callPrepare(`..\outside\secret.txt`)
	if trav.GetOk() || trav.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN {
		t.Fatalf("expected FORBIDDEN for traversal, got ok=%v err=%+v", trav.GetOk(), trav.GetError())
	}

	// 4. Sensitive files inside workspace -> FORBIDDEN.
	for _, bad := range []string{".env", ".env.local", "private.key", "id_rsa", "auth.json", "gateway.db"} {
		r := callPrepare(filepath.Join(ws, bad))
		if r.GetOk() || r.GetError().GetCode() != conduitv2.ErrorCode_ERROR_CODE_FORBIDDEN {
			t.Fatalf("expected FORBIDDEN for sensitive file %q, got ok=%v err=%+v", bad, r.GetOk(), r.GetError())
		}
	}
}

func TestFileAccess512KiBPreviewBoundaryAndStreamingFetchBlob(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	_ = os.MkdirAll(ws, 0o755)

	bigText := bytes.Repeat([]byte("0123456789abcdef"), (600*1024)/16)
	bigPath := filepath.Join(ws, "large.log")
	if err := os.WriteFile(bigPath, bigText, 0o600); err != nil {
		t.Fatal(err)
	}

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	defer gw.Close()
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "codex:t1",
		AgentId:   "codex",
		Project:   &conduitv2.ProjectRef{WorkspaceRoot: ws},
	})

	ctx := context.Background()
	resBig := gw.HandleCommand(ctx, nil, &conduitv2.Command{
		CmdId: "prep-big",
		Body: &conduitv2.Command_PrepareFileAccess{
			PrepareFileAccess: &conduitv2.PrepareFileAccessRequest{
				SessionId: "codex:t1",
				Path:      bigPath,
			},
		},
	})
	if !resBig.GetOk() {
		t.Fatalf("prepare big.log failed: %+v", resBig.GetError())
	}
	bigResp := resBig.GetPrepareFileAccess()
	if bigResp.CanPreview {
		t.Fatalf("expected can_preview=false for 600 KiB text")
	}
	if bigResp.BlobId == "" {
		t.Fatalf("expected blob_id for streaming download")
	}

	// Stream via FetchBlob in 256 KiB chunks and verify exact SHA-256.
	var collected []byte
	var offset uint64
	for {
		fr := gw.HandleCommand(ctx, nil, &conduitv2.Command{
			CmdId: "fetch-" + string(rune('a'+len(collected)%26)),
			Body: &conduitv2.Command_FetchBlob{
				FetchBlob: &conduitv2.FetchBlobRequest{
					SessionId: "codex:t1",
					BlobId:    bigResp.BlobId,
					Offset:    offset,
					MaxBytes:  256 * 1024,
				},
			},
		})
		if !fr.GetOk() {
			t.Fatalf("FetchBlob failed at offset %d: %+v", offset, fr.GetError())
		}
		chunk := fr.GetFetchBlob()
		collected = append(collected, chunk.Data...)
		offset = chunk.NextOffset
		if chunk.Eof {
			break
		}
	}
	wantSum := sha256.Sum256(bigText)
	gotSum := sha256.Sum256(collected)
	if hex.EncodeToString(wantSum[:]) != hex.EncodeToString(gotSum[:]) {
		t.Fatalf("streamed file hash mismatch: got %d bytes want %d", len(collected), len(bigText))
	}
}

func TestGetImageThumbnailRawBinaryBytes(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "ws")
	_ = os.MkdirAll(ws, 0o755)

	// Generate a 400x200 PNG image.
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}
	pngPath := filepath.Join(ws, "chart.png")
	f, err := os.Create(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	defer gw.Close()
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "codex:img",
		AgentId:   "codex",
		Project:   &conduitv2.ProjectRef{WorkspaceRoot: ws},
	})

	res := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "thumb-1",
		Body: &conduitv2.Command_GetImageThumbnail{
			GetImageThumbnail: &conduitv2.GetImageThumbnailRequest{
				SessionId: "codex:img",
				Path:      pngPath,
				MaxDim:    160,
			},
		},
	})
	if !res.GetOk() {
		t.Fatalf("GetImageThumbnail failed: %+v", res.GetError())
	}
	th := res.GetGetImageThumbnail()
	if th.MimeType != "image/jpeg" || th.Width != 160 || th.Height != 80 || len(th.ThumbnailData) == 0 {
		t.Fatalf("unexpected raw binary thumbnail response: mime=%q w=%d h=%d bytes=%d", th.MimeType, th.Width, th.Height, len(th.ThumbnailData))
	}
	// Verify JPEG magic header (FF D8).
	if len(th.ThumbnailData) < 2 || th.ThumbnailData[0] != 0xFF || th.ThumbnailData[1] != 0xD8 {
		t.Fatalf("expected raw JPEG bytes, got header %x", th.ThumbnailData[:min(4, len(th.ThumbnailData))])
	}
}

func TestWorkspaceInboxUploadAndGitExclude(t *testing.T) {
	tmp := t.TempDir()
	ws := filepath.Join(tmp, "repo")
	_ = os.MkdirAll(filepath.Join(ws, ".git", "info"), 0o755)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hostID, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hostID, 10*time.Millisecond)
	defer gw.Close()
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "s-repo",
		AgentId:   "mock",
		Project:   &conduitv2.ProjectRef{WorkspaceRoot: ws},
	})

	res := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "up-repo",
		Body: &conduitv2.Command_UploadBlobChunk{
			UploadBlobChunk: &conduitv2.UploadBlobChunkRequest{
				UploadId:       "u-repo-1",
				SessionId:      "s-repo",
				Filename:       "report.txt",
				MimeType:       "text/plain",
				TotalSizeBytes: 5,
				Offset:         0,
				Data:           []byte("hello"),
				IsLast:         true,
			},
		},
	})
	if !res.GetOk() || !res.GetUploadBlobChunk().GetCompleted() {
		t.Fatalf("upload failed: %+v", res)
	}
	att := res.GetUploadBlobChunk().GetAttachment()
	if att == nil || !strings.Contains(att.FilePath, filepath.Join(".conduit", "inbox")) {
		t.Fatalf("expected workspace-local .conduit/inbox path, got %+v", att)
	}
	excludeBytes, err := os.ReadFile(filepath.Join(ws, ".git", "info", "exclude"))
	if err != nil || !strings.Contains(string(excludeBytes), ".conduit/") {
		t.Fatalf("expected .conduit/ in .git/info/exclude, got %q err=%v", string(excludeBytes), err)
	}
}

func TestPrepareFileAccessRelativePathResolvesAuthorizedRoots(t *testing.T) {
	tmp := t.TempDir()
	convBrain := filepath.Join(tmp, "brain", "conv-bare")
	_ = os.MkdirAll(convBrain, 0o755)
	_ = os.WriteFile(filepath.Join(convBrain, "walkthrough.md"), []byte("# Hello Artifact\n"), 0o600)

	st, _ := store.Open(":memory:")
	defer st.Close()
	hid, _ := st.GetOrCreateHostIdentity("h")
	gw := core.NewGateway(st, hid, 10*time.Millisecond)
	defer gw.Close()

	_ = gw.RegisterAdapter(context.Background(), &stubAuthorizedAdapter{
		id: "antigravity",
		authRoots: map[string][]string{
			"agy:conv-bare": {convBrain},
		},
	})
	// Session has NO WorkspaceRoot — relative bare filename must resolve against AuthorizedRoots.
	_ = gw.UpsertSession(&conduitv2.Session{
		SessionId: "agy:conv-bare",
		AgentId:   "antigravity",
		NativeId:  "conv-bare",
	})

	res := gw.HandleCommand(context.Background(), nil, &conduitv2.Command{
		CmdId: "prep-bare",
		Body: &conduitv2.Command_PrepareFileAccess{
			PrepareFileAccess: &conduitv2.PrepareFileAccessRequest{
				SessionId: "agy:conv-bare",
				Path:      "walkthrough.md",
			},
		},
	})
	if !res.GetOk() {
		t.Fatalf("expected relative path to resolve via AuthorizedRoots, got err=%+v", res.GetError())
	}
	if !strings.Contains(res.GetPrepareFileAccess().GetPreviewText(), "Hello Artifact") {
		t.Fatalf("unexpected preview text: %+v", res.GetPrepareFileAccess())
	}
}
