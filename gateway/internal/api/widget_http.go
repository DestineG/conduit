package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/access"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

const (
	widgetClockSkewMaxMs     int64 = 300_000 // ±5 minutes
	widgetMaxWaitMs          int64 = 25_000
	widgetNotifRecentWindow  int64 = 10 * 60 * 1000 // 10 minutes
)

type widgetWaiterEntry struct {
	id     uint64
	cancel context.CancelFunc
}

type widgetSessionItem struct {
	SessionID string `json:"session_id"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	Badge     string `json:"badge"`
	AgentID   string `json:"agent_id"`
}

type widgetNotificationItem struct {
	NotifID      string `json:"notif_id"`
	Kind         string `json:"kind"`
	SessionID    string `json:"session_id"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	HighPriority bool   `json:"high_priority"`
	CreatedAtMs  int64  `json:"created_at_ms"`
}

// widgetSummaryCore holds the deterministic fields hashed into Digest (excludes Digest and UpdatedAtMs).
type widgetSummaryCore struct {
	Paired               bool                     `json:"paired"`
	Connected            bool                     `json:"connected"`
	HostName             string                   `json:"host_name"`
	StatusLabel          string                   `json:"status_label"`
	RunningCount         int32                    `json:"running_count"`
	WaitingApprovalCount int32                    `json:"waiting_approval_count"`
	ErrorCount           int32                    `json:"error_count"`
	QueueTotal           int32                    `json:"queue_total"`
	QuotaLine            string                   `json:"quota_line"`
	Sessions             []widgetSessionItem      `json:"sessions"`
	Notifications        []widgetNotificationItem `json:"notifications"`
}

type widgetSummaryPayload struct {
	Digest               string                   `json:"digest"`
	Paired               bool                     `json:"paired"`
	Connected            bool                     `json:"connected"`
	HostName             string                   `json:"host_name"`
	StatusLabel          string                   `json:"status_label"`
	RunningCount         int32                    `json:"running_count"`
	WaitingApprovalCount int32                    `json:"waiting_approval_count"`
	ErrorCount           int32                    `json:"error_count"`
	QueueTotal           int32                    `json:"queue_total"`
	QuotaLine            string                   `json:"quota_line"`
	UpdatedAtMs          int64                    `json:"updated_at_ms"`
	Sessions             []widgetSessionItem      `json:"sessions"`
	Notifications        []widgetNotificationItem `json:"notifications"`
}

// RegisterHTTP mounts the read-only native widget summary endpoint on the access HTTP server (#498).
func (b *Bridge) RegisterHTTP(srv *access.Server) {
	if srv == nil {
		return
	}
	srv.HandleHTTP("/api/v3/widget-summary", http.HandlerFunc(b.handleWidgetSummaryHTTP))
}

func (b *Bridge) now() time.Time {
	if b.nowFn != nil {
		return b.nowFn()
	}
	return time.Now()
}

func (b *Bridge) deriveWidgetSecretForDevice(deviceID string) ([]byte, error) {
	if b.hostID == nil || b.kernel == nil || b.kernel.Store() == nil || strings.TrimSpace(deviceID) == "" {
		return nil, fmt.Errorf("missing host identity, store, or device id")
	}
	dev, err := b.kernel.Store().GetDevice(deviceID)
	if err != nil || dev == nil || dev.RevokedAtMs > 0 {
		return nil, fmt.Errorf("unauthorized device")
	}
	return access.DeriveWidgetSecret(b.hostID.Ed25519Priv, dev.DeviceID, dev.Ed25519Pub)
}

func (b *Bridge) handleWidgetSummaryHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	deviceID := strings.TrimSpace(r.Header.Get("X-Conduit-Device"))
	tsStr := strings.TrimSpace(r.Header.Get("X-Conduit-Ts"))
	sigHex := strings.TrimSpace(r.Header.Get("X-Conduit-Sig"))
	acceptEnc := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Conduit-Accept-Enc")))

	q := r.URL.Query()
	afterDigest := q.Get("after_digest")
	waitMsStr := q.Get("wait_ms")

	// 1. Device lookup & revocation check
	secret, err := b.deriveWidgetSecretForDevice(deviceID)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "unauthorized"})
		return
	}

	// 2. Verify HMAC-SHA256 FIRST (before clock skew check so unauthenticated callers cannot probe clock)
	if !access.VerifyWidgetHMAC(secret, deviceID, tsStr, afterDigest, waitMsStr, sigHex) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "unauthorized"})
		return
	}

	// 3. Clock skew check (±5m); return server_now_ms so Kotlin auto-calibrates and retries once!
	tsMs, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "unauthorized"})
		return
	}
	serverNowMs := b.now().UnixMilli()
	diff := serverNowMs - tsMs
	if diff < 0 {
		diff = -diff
	}
	if diff > widgetClockSkewMaxMs {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":         "clock_skew",
			"server_now_ms": serverNowMs,
		})
		return
	}

	// 4. Clamp wait_ms in [0, 25000]
	var waitMs int64
	if waitMsStr != "" {
		if parsed, pErr := strconv.ParseInt(waitMsStr, 10, 64); pErr == nil && parsed > 0 {
			waitMs = parsed
		}
	}
	if waitMs > widgetMaxWaitMs {
		waitMs = widgetMaxWaitMs
	}

	// 5. Build initial summary & optionally long-poll until digest changes or wait_ms elapses
	payload := b.buildWidgetSummaryPayload(b.now().UnixMilli())
	if afterDigest != "" && payload.Digest == afterDigest && waitMs > 0 {
		waitCtx, cancel := context.WithTimeout(r.Context(), time.Duration(waitMs)*time.Millisecond)
		waiterID := b.registerWidgetWaiter(deviceID, cancel)
		b.kernel.Projection().WaitSummaryChange(waitCtx, func() bool {
			payload = b.buildWidgetSummaryPayload(b.now().UnixMilli())
			return payload.Digest != afterDigest
		})
		b.unregisterWidgetWaiter(deviceID, waiterID)
		cancel()

		// If the HTTP client itself disconnected, stop without writing.
		if r.Context().Err() != nil {
			return
		}
		payload = b.buildWidgetSummaryPayload(b.now().UnixMilli())
	}

	rawJSON, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if acceptEnc == "aes-256-gcm" {
		env, encErr := access.EncryptWidgetGCM(secret, rawJSON)
		if encErr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(env)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(rawJSON)
}

func (b *Bridge) registerWidgetWaiter(deviceID string, cancel context.CancelFunc) uint64 {
	b.widgetPollMu.Lock()
	defer b.widgetPollMu.Unlock()
	if prev, ok := b.widgetWaiters[deviceID]; ok && prev.cancel != nil {
		prev.cancel()
	}
	b.widgetWaiterSeq++
	id := b.widgetWaiterSeq
	b.widgetWaiters[deviceID] = widgetWaiterEntry{id: id, cancel: cancel}
	return id
}

func (b *Bridge) unregisterWidgetWaiter(deviceID string, id uint64) {
	b.widgetPollMu.Lock()
	defer b.widgetPollMu.Unlock()
	if cur, ok := b.widgetWaiters[deviceID]; ok && cur.id == id {
		delete(b.widgetWaiters, deviceID)
	}
}

func (b *Bridge) buildWidgetSummaryPayload(nowMs int64) widgetSummaryPayload {
	sum := b.kernel.Projection().CurrentSummary()
	hostName := "Conduit"
	if b.hostID != nil && strings.TrimSpace(b.hostID.DisplayName) != "" {
		hostName = b.hostID.DisplayName
	}

	limit := len(sum.TopRows)
	if limit > 5 {
		limit = 5
	}
	sessions := make([]widgetSessionItem, 0, limit)
	for i := 0; i < limit; i++ {
		row := sum.TopRows[i]
		statusKey := widgetPhaseKey(row.Phase, row.AttentionFlags)
		title := strings.TrimSpace(row.Title)
		if title == "" {
			title = "未命名会话"
		}
		sessions = append(sessions, widgetSessionItem{
			SessionID: row.SessionID,
			Title:     title,
			Status:    statusKey,
			Badge:     widgetRowBadge(row, statusKey),
			AgentID:   row.AgentID,
		})
	}

	notifications := make([]widgetNotificationItem, 0)
	if b.kernel != nil && b.kernel.Store() != nil {
		if unread, err := b.kernel.Store().ListUnreadNotifications(5); err == nil {
			cutoff := nowMs - widgetNotifRecentWindow
			for _, n := range unread {
				if n.CreatedAtMs > 0 && n.CreatedAtMs < cutoff {
					continue
				}
				notifications = append(notifications, widgetNotificationItem{
					NotifID:      n.NotifID,
					Kind:         widgetNotifKindStr(n.Kind),
					SessionID:    n.SessionID,
					Title:        n.Title,
					Body:         n.Body,
					HighPriority: n.HighPriority,
					CreatedAtMs:  n.CreatedAtMs,
				})
			}
		}
	}

	core := widgetSummaryCore{
		Paired:               true,
		Connected:            true,
		HostName:             hostName,
		StatusLabel:          "已连接",
		RunningCount:         sum.RunningCount,
		WaitingApprovalCount: sum.WaitingApprovalCount,
		ErrorCount:           sum.ErrorCount,
		QueueTotal:           sum.QueueTotal,
		QuotaLine:            sum.QuotaSummaryLine,
		Sessions:             sessions,
		Notifications:        notifications,
	}
	coreBytes, _ := json.Marshal(core)
	h := sha256.Sum256(coreBytes)
	digest := hex.EncodeToString(h[:8]) // first 16 lowercase hex chars

	updatedAt := sum.UpdatedAtMs
	if updatedAt <= 0 {
		updatedAt = nowMs
	}
	return widgetSummaryPayload{
		Digest:               digest,
		Paired:               core.Paired,
		Connected:            core.Connected,
		HostName:             core.HostName,
		StatusLabel:          core.StatusLabel,
		RunningCount:         core.RunningCount,
		WaitingApprovalCount: core.WaitingApprovalCount,
		ErrorCount:           core.ErrorCount,
		QueueTotal:           core.QueueTotal,
		QuotaLine:            core.QuotaLine,
		UpdatedAtMs:          updatedAt,
		Sessions:             core.Sessions,
		Notifications:        core.Notifications,
	}
}

func widgetPhaseKey(phase model.SessionPhase, attentionFlags model.AttentionFlag) string {
	switch phase {
	case model.SessionPhaseWaitingApproval:
		return "waiting_approval"
	case model.SessionPhaseWaitingInput:
		return "waiting_input"
	case model.SessionPhaseStarting,
		model.SessionPhaseRunning,
		model.SessionPhaseRunningBackground,
		model.SessionPhaseCancelling:
		return "running"
	case model.SessionPhaseUnknown:
		return "unknown"
	case model.SessionPhaseBlocked:
		return "error"
	default:
		if attentionFlags&model.AttentionError != 0 {
			return "error"
		}
		return "idle"
	}
}

func widgetRowBadge(row model.SessionRow, statusKey string) string {
	if row.PendingApprovalCount > 0 {
		return fmt.Sprintf("待审 %d", row.PendingApprovalCount)
	}
	if strings.TrimSpace(row.PhaseLabel) != "" {
		return row.PhaseLabel
	}
	switch statusKey {
	case "waiting_approval":
		return "待审批"
	case "waiting_input":
		return "待输入"
	case "running":
		return "运行中"
	case "unknown":
		return "未同步"
	case "error":
		return "错误"
	default:
		return "空闲"
	}
}

func widgetNotifKindStr(k model.NotificationKind) string {
	switch k {
	case model.NotificationKindTurnDone:
		return "turn_done"
	case model.NotificationKindNeedsApproval:
		return "needs_approval"
	case model.NotificationKindTurnError:
		return "turn_error"
	case model.NotificationKindQuotaExhausted:
		return "quota_exhausted"
	case model.NotificationKindQueuePaused:
		return "queue_paused"
	case model.NotificationKindNeedsConfirm:
		return "needs_confirm"
	case model.NotificationKindAccountAuthRequired:
		return "account_auth_required"
	default:
		return "unspecified"
	}
}
