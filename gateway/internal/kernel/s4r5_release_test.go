package kernel

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func TestS4R5DurableSteer(t *testing.T) {
	for _, outcome := range []string{"accepted", "edited", "rejected", "reservation failed"} {
		t.Run(outcome, func(t *testing.T) {
			caps := model.Capabilities{SendMessage: true, Steer: true, TurnLifecycleEvents: true}
			dir := t.TempDir()
			path := filepath.Join(dir, "live.db")
			crash := filepath.Join(dir, "inflight.db")
			k, rt, _, st := invariantKernelAt(t, caps, path)
			f := auditFact("s", rt.accID)
			k.IngestFact(f)
			k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "turn", NativeTurnID: "native"})
			r, err := k.SubmitInput(t.Context(), SubmitInputParams{SessionID: "s", Text: "once", Mode: model.SubmitInputModeEnqueue})
			if err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			want := "once"
			rt.failSteer.Store(outcome == "rejected")
			k.agents.RegisterDriver(&editingDriver{&invFakeDriver{id: "inv", caps: caps, rt: rt}, func() error {
				if outcome == "edited" {
					want = "new edit"
					if _, _, err := k.EditQueueItem("s", r.QueueItemID, r.Queue.Version, want, nil, model.QueueConfigModeInherit, nil); err != nil {
						return err
					}
				}
				// Capture exactly the durable state available if this RPC never returns.
				_, err := db.Exec("VACUUM INTO ?", crash)
				return err
			}})
			if outcome == "reservation failed" {
				_, err = db.Exec(`CREATE TRIGGER fail BEFORE INSERT ON queue_items
 WHEN NEW.steer_rev IS NOT NULL BEGIN SELECT RAISE(ABORT,'forced'); END`)
				if err != nil {
					t.Fatal(err)
				}
				if _, _, _, _, err := k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeSteer); err == nil || rt.steerCalls.Load() != 0 {
					t.Fatal("steered without a durable reservation", err, rt.steerCalls.Load())
				}
				if _, err := db.Exec("DROP TRIGGER fail"); err != nil {
					t.Fatal(err)
				}
				// Retry below to ensure both reservations were rolled back.
			}
			_, _, _, _, err = k.FlushQueueItem(t.Context(), "s", r.QueueItemID, model.SubmitInputModeSteer)
			if (err != nil) != (outcome == "rejected") || rt.steerCalls.Load() != 1 {
				t.Fatal(err, rt.steerCalls.Load())
			}
			q, err := st.LoadQueueState("s")
			if err != nil {
				t.Fatal(err)
			}
			if outcome == "edited" || outcome == "rejected" {
				if len(q.Items) != 1 || q.Items[0].SteerRev != nil || q.Items[0].State != model.QueueItemStateQueued || q.Items[0].Text != want {
					t.Fatal(q)
				}
			} else if len(q.Items) != 0 {
				t.Fatal("acknowledged revision retained", q)
			}
			for i := range 2 {
				k, rt, clk, st := invariantKernelAt(t, caps, crash)
				if i == 0 {
					q, err := st.LoadQueueState("s")
					if err != nil || len(q.Items) != 1 || q.Items[0].SteerRev == nil || *q.Items[0].SteerRev != 0 ||
						(q.Items[0].EditRev != 0) != (outcome == "edited") {
						t.Fatal("missing submitted revision", err, q)
					}
				}
				if err := k.Bootstrap(t.Context()); err != nil {
					t.Fatal(err)
				}
				k.reapLeases(clk.NowMs())
				k.tryDequeue("s")
				q, err := st.LoadQueueState("s")
				if err != nil || !q.Paused || len(q.Items) != 1 || q.Items[0].Text != want ||
					q.Items[0].State != model.QueueItemStateNeedsConfirm || q.Items[0].FlushOnIdle ||
					q.Items[0].SteerRev != nil || rt.sendCalls.Load() != 0 {
					t.Fatal("restart", i, err, q)
				}
				k.Close()
				if err := st.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestS4R5QuotaTiesCannotRecover(t *testing.T) {
	k, rt, clk, st := newInvariantKernel(t, model.Capabilities{SendMessage: true, TurnLifecycleEvents: true})
	f := auditFact("s", rt.accID)
	k.IngestFact(f)
	k.quotas.Refresh(t.Context(), "inv", false) // throttle the post-turn refresh
	clk.Set(time.Now().Add(-time.Second))
	at := clk.NowMs()
	k.IngestFact(model.FactTurnStarted{FactMeta: f.FactMeta, TurnID: "t", NativeTurnID: "n"})
	k.IngestFact(model.FactTurnCompleted{FactMeta: f.FactMeta, TurnID: "t", NativeTurnID: "n", Outcome: "quota_exhausted"})
	check := func(blocked bool) {
		t.Helper()
		q, err := st.LoadQueueState("s")
		if err != nil || q.QuotaBlocked != blocked || q.Paused != blocked || q.PausedForQuota != blocked {
			t.Fatal(err, q)
		}
	}
	healthy := []model.QuotaWindow{{RemainingPercent: 80, HasOfficialQuota: true, Source: model.QuotaSourceOfficialQuota}}
	rev := k.quotas.EvidenceReader("inv")
	before := rev()
	k.quotas.Push("inv", healthy, at)
	check(true)
	if rev() <= before {
		t.Fatal("push did not advance evidence")
	}
	// Even a later result is inconclusive when the refresh started in the block millisecond.
	q := &model.AgentQuota{SourceID: rt.accID, Signal: model.QuotaSignalDesktopRPC, ObservedMs: at + 2,
		StartedAtMs: at, Windows: healthy, EvidenceRev: rev()}
	k.recoverQuota("inv", q)
	check(true)
	q.StartedAtMs++
	k.recoverQuota("inv", q)
	check(false)
}
