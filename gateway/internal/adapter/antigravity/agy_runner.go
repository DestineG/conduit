package antigravity

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/proc"
	conduitv2 "github.com/conduit-dev/conduit/gateway/internal/gen/proto/conduit/v2"
	"github.com/google/uuid"
)

// StreamParserState tracks active streaming items across NDJSON lines from `agy --output-format stream-json`.
type StreamParserState struct {
	SessionID   string
	TurnID      string
	ActiveMDID  string
	ActiveThkID string
	ChunkIndex  uint32
}

// ParseStreamJSONLine parses a single NDJSON event line emitted by `agy -p "<prompt>" --output-format stream-json`
// into zero or more standard L1 SessionEvents.
func ParseStreamJSONLine(st *StreamParserState, line []byte) ([]*conduitv2.SessionEvent, error) {
	var rec map[string]any
	if err := json.Unmarshal(line, &rec); err != nil {
		return nil, err
	}

	now := time.Now().UnixMilli()
	evType := strings.ToLower(stringField(rec, "type", "event"))
	subtype := strings.ToLower(stringField(rec, "subtype"))

	switch evType {
	case "text_delta", "content_block_delta", "delta":
		delta := extractText(rec)
		if delta == "" {
			return nil, nil
		}
		var out []*conduitv2.SessionEvent
		if st.ActiveMDID == "" {
			st.ActiveMDID = "agy-md-" + uuid.NewString()[:8]
			out = append(out, &conduitv2.SessionEvent{
				SchemaVersion: 1,
				SessionId:     st.SessionID,
				TsMs:          now,
				TurnId:        st.TurnID,
				ItemId:        st.ActiveMDID,
				Payload: &conduitv2.SessionEvent_ItemStarted{
					ItemStarted: &conduitv2.ItemStartedEvent{
						Item: &conduitv2.Item{
							ItemId:      st.ActiveMDID,
							TurnId:      st.TurnID,
							Kind:        conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
							Status:      conduitv2.ItemStatus_ITEM_STATUS_IN_PROGRESS,
							StartedAtMs: now,
						},
					},
				},
			})
		}
		idx := st.ChunkIndex
		st.ChunkIndex++
		out = append(out, &conduitv2.SessionEvent{
			SchemaVersion: 1,
			SessionId:     st.SessionID,
			TsMs:          now,
			TurnId:        st.TurnID,
			ItemId:        st.ActiveMDID,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{
					ItemId:     st.ActiveMDID,
					Kind:       conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
					TextDelta:  delta,
					ChunkIndex: idx,
				},
			},
		})
		return out, nil

	case "thinking_delta", "thinking":
		delta := extractText(rec)
		if delta == "" {
			return nil, nil
		}
		var out []*conduitv2.SessionEvent
		if st.ActiveThkID == "" {
			st.ActiveThkID = "agy-thk-" + uuid.NewString()[:8]
			out = append(out, &conduitv2.SessionEvent{
				SchemaVersion: 1,
				SessionId:     st.SessionID,
				TsMs:          now,
				TurnId:        st.TurnID,
				ItemId:        st.ActiveThkID,
				Payload: &conduitv2.SessionEvent_ItemStarted{
					ItemStarted: &conduitv2.ItemStartedEvent{
						Item: &conduitv2.Item{
							ItemId:      st.ActiveThkID,
							TurnId:      st.TurnID,
							Kind:        conduitv2.ItemKind_ITEM_KIND_THINKING,
							Status:      conduitv2.ItemStatus_ITEM_STATUS_IN_PROGRESS,
							StartedAtMs: now,
						},
					},
				},
			})
		}
		out = append(out, &conduitv2.SessionEvent{
			SchemaVersion: 1,
			SessionId:     st.SessionID,
			TsMs:          now,
			TurnId:        st.TurnID,
			ItemId:        st.ActiveThkID,
			Payload: &conduitv2.SessionEvent_ItemDelta{
				ItemDelta: &conduitv2.ItemDeltaEvent{
					ItemId:    st.ActiveThkID,
					Kind:      conduitv2.ItemKind_ITEM_KIND_THINKING,
					TextDelta: delta,
				},
			},
		})
		return out, nil

	case "assistant", "message":
		text := extractText(rec)
		if text == "" {
			return nil, nil
		}
		itemID := st.ActiveMDID
		if itemID == "" {
			itemID = "agy-md-" + uuid.NewString()[:8]
		}
		st.ActiveMDID = ""
		return []*conduitv2.SessionEvent{completedItemEvent(st.SessionID, st.TurnID, itemID, now, &conduitv2.Item{
			ItemId:      itemID,
			TurnId:      st.TurnID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
			Text:        text,
			StartedAtMs: now,
			UpdatedAtMs: now,
		})}, nil

	case "tool_use", "tool_call":
		toolID := stringField(rec, "id", "tool_call_id", "toolCallId")
		if toolID == "" {
			toolID = "agy-tc-" + uuid.NewString()[:8]
		}
		toolName := stringField(rec, "name", "tool_name", "toolName")
		argsJSON := marshalField(rec, "input", "args", "arguments")
		return []*conduitv2.SessionEvent{{
			SchemaVersion: 1,
			SessionId:     st.SessionID,
			TsMs:          now,
			TurnId:        st.TurnID,
			ItemId:        toolID,
			Payload: &conduitv2.SessionEvent_ItemStarted{
				ItemStarted: &conduitv2.ItemStartedEvent{
					Item: &conduitv2.Item{
						ItemId:      toolID,
						TurnId:      st.TurnID,
						Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
						Status:      conduitv2.ItemStatus_ITEM_STATUS_IN_PROGRESS,
						StartedAtMs: now,
						ToolCall: &conduitv2.ToolCallData{
							ToolCallId: toolID,
							ToolName:   toolName,
							ArgsJson:   argsJSON,
						},
					},
				},
			},
		}}, nil

	case "tool_result":
		toolID := stringField(rec, "tool_use_id", "tool_call_id", "id")
		if toolID == "" {
			toolID = "agy-tc-" + uuid.NewString()[:8]
		}
		toolName := stringField(rec, "name", "tool_name", "toolName")
		preview := extractText(rec)
		if preview == "" {
			preview = marshalField(rec, "output", "result")
		}
		return []*conduitv2.SessionEvent{completedItemEvent(st.SessionID, st.TurnID, toolID, now, &conduitv2.Item{
			ItemId:      toolID,
			TurnId:      st.TurnID,
			Kind:        conduitv2.ItemKind_ITEM_KIND_TOOL_CALL,
			Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
			StartedAtMs: now,
			UpdatedAtMs: now,
			ToolCall: &conduitv2.ToolCallData{
				ToolCallId:    toolID,
				ToolName:      toolName,
				ResultPreview: truncateString(preview, maxInlineBytes),
			},
		})}, nil

	case "result":
		var out []*conduitv2.SessionEvent
		if st.ActiveMDID != "" {
			out = append(out, completedItemEvent(st.SessionID, st.TurnID, st.ActiveMDID, now, &conduitv2.Item{
				ItemId:      st.ActiveMDID,
				TurnId:      st.TurnID,
				Kind:        conduitv2.ItemKind_ITEM_KIND_MARKDOWN,
				Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
				UpdatedAtMs: now,
			}))
			st.ActiveMDID = ""
		}
		termReason := subtype
		if termReason == "" {
			termReason = "completed"
		}
		out = append(out, &conduitv2.SessionEvent{
			SchemaVersion: 1,
			SessionId:     st.SessionID,
			TsMs:          now,
			TurnId:        st.TurnID,
			Payload: &conduitv2.SessionEvent_TurnCompleted{
				TurnCompleted: &conduitv2.TurnCompletedEvent{
					TurnId:            st.TurnID,
					TerminationReason: termReason,
					ErrorMessage:      stringField(rec, "error"),
				},
			},
		})
		return out, nil

	default:
		return []*conduitv2.SessionEvent{{
			SchemaVersion: 1,
			SessionId:     st.SessionID,
			TsMs:          now,
			TurnId:        st.TurnID,
			Payload: &conduitv2.SessionEvent_Extension{
				Extension: &conduitv2.ExtensionEvent{
					Namespace:        "ext.antigravity.stream_json",
					EventName:        evType,
					PayloadJson:      truncateString(string(line), maxInlineBytes),
					FallbackMarkdown: fmt.Sprintf("`[agy:%s]`", evType),
				},
			},
		}}, nil
	}
}

func (a *Adapter) startAgyTurn(sess *conduitv2.Session, prompt string) (string, error) {
	turnID := "agy-turn-" + uuid.NewString()[:8]
	now := time.Now().UnixMilli()

	// Persist TurnStarted and UserMessage synchronously.
	userItemID := "agy-user-" + uuid.NewString()[:8]
	_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
		SchemaVersion: 1,
		SessionId:     sess.SessionId,
		TsMs:          now,
		TurnId:        turnID,
		Payload: &conduitv2.SessionEvent_TurnStarted{
			TurnStarted: &conduitv2.TurnStartedEvent{
				TurnId:        turnID,
				PromptPreview: prompt,
			},
		},
	})
	_, _ = a.sink.PublishEvent(completedItemEvent(sess.SessionId, turnID, userItemID, now, &conduitv2.Item{
		ItemId:      userItemID,
		TurnId:      turnID,
		Kind:        conduitv2.ItemKind_ITEM_KIND_USER_MESSAGE,
		Status:      conduitv2.ItemStatus_ITEM_STATUS_COMPLETED,
		Text:        prompt,
		StartedAtMs: now,
		UpdatedAtMs: now,
	}))
	_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_RUNNING, "agy CLI turn started")

	args := []string{"-p", prompt, "--output-format", "stream-json"}
	if sess.ActiveModel != nil {
		if folded := FoldModelSelection(sess.ActiveModel); folded != "" {
			args = append(args, "--model", folded)
		}
	}

	runCtx, cancelCtx := context.WithCancel(context.Background())
	cmd := exec.Command(a.cfg.AgyBinary, args...)
	if sess.Project != nil && sess.Project.WorkspaceRoot != "" {
		cmd.Dir = sess.Project.WorkspaceRoot
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		cancelCtx()
		return "", fmt.Errorf("agy stdout pipe: %w", err)
	}

	proc.ConfigureChild(cmd)
	if err := cmd.Start(); err != nil {
		cancelCtx()
		_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_ERROR, err.Error())
		return "", fmt.Errorf("start %s: %w", a.cfg.AgyBinary, err)
	}
	cleanupProc := proc.AttachKillOnClose(cmd)

	terminate := func() {
		cancelCtx()
		cleanupProc()
	}

	a.mu.Lock()
	if prev, ok := a.activeRuns[sess.SessionId]; ok && prev != nil {
		prev.cancel()
	}
	a.activeRuns[sess.SessionId] = &managedRun{
		turnID: turnID,
		cancel: terminate,
	}
	a.mu.Unlock()

	go func() {
		defer func() {
			cleanupProc()
			cancelCtx()
			a.mu.Lock()
			if cur, ok := a.activeRuns[sess.SessionId]; ok && cur.turnID == turnID {
				delete(a.activeRuns, sess.SessionId)
			}
			a.mu.Unlock()
		}()

		parserState := &StreamParserState{
			SessionID: sess.SessionId,
			TurnID:    turnID,
		}
		sawResult := false
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			evs, err := ParseStreamJSONLine(parserState, []byte(line))
			if err != nil {
				continue
			}
			for _, ev := range evs {
				if ev.GetTurnCompleted() != nil {
					sawResult = true
				}
				_, _ = a.sink.PublishEvent(ev)
			}
		}

		waitErr := cmd.Wait()
		if !sawResult {
			termReason := "completed"
			errMsg := ""
			nextStatus := conduitv2.SessionStatus_SESSION_STATUS_IDLE
			if runCtx.Err() != nil {
				termReason = "cancelled"
				nextStatus = conduitv2.SessionStatus_SESSION_STATUS_CANCELLED
			} else if waitErr != nil {
				termReason = "error"
				errMsg = waitErr.Error()
				nextStatus = conduitv2.SessionStatus_SESSION_STATUS_ERROR
			}
			_, _ = a.sink.PublishEvent(&conduitv2.SessionEvent{
				SchemaVersion: 1,
				SessionId:     sess.SessionId,
				TsMs:          time.Now().UnixMilli(),
				TurnId:        turnID,
				Payload: &conduitv2.SessionEvent_TurnCompleted{
					TurnCompleted: &conduitv2.TurnCompletedEvent{
						TurnId:            turnID,
						TerminationReason: termReason,
						ErrorMessage:      errMsg,
					},
				},
			})
			_ = a.sink.UpdateSessionStatus(sess.SessionId, nextStatus, termReason)
		} else {
			_ = a.sink.UpdateSessionStatus(sess.SessionId, conduitv2.SessionStatus_SESSION_STATUS_IDLE, "completed")
		}
	}()

	return turnID, nil
}
