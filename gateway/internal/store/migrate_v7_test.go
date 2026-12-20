package store

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func execute(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	// Positional queue fixtures describe the six v6 columns. Name them
	// explicitly so later additive v7 columns receive their defaults.
	query = strings.ReplaceAll(query, "INSERT INTO queue_meta VALUES",
		"INSERT INTO queue_meta(session_id,paused,paused_reason,paused_by_system,paused_for_quota,version) VALUES")
	_, err := db.Exec(query, args...)
	mustOK(t, err)
}
func scalar[T any](t *testing.T, db *sql.DB, query string) T {
	t.Helper()
	var value T
	mustOK(t, db.QueryRow(query).Scan(&value))
	return value
}

func legacyDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	mustOK(t, err)
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	execute(t, db, "PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0;")
	execute(t, db, commonSchema+legacySchema+`
CREATE UNIQUE INDEX idx_sessions_agent_account_native ON sessions(agent_id,account_id,native_id)
 WHERE native_id!='' AND deleted_at_ms=0;
CREATE UNIQUE INDEX idx_sessions_noncodex_native ON sessions(agent_id,native_id)
 WHERE agent_id!='codex' AND native_id!='' AND deleted_at_ms=0;
INSERT INTO meta VALUES('host_epoch','before'),('relay_identity','opaque');
INSERT INTO host_identity VALUES(1,'host','name',X'00FF01',X'0200',1);
INSERT INTO devices VALUES('dev','mobile','os',X'01FF00',2,3,0),('revoked','old','os',X'1234',4,5,6);
INSERT INTO pairing_tickets VALUES('ticket',X'00FF01',1,5,0,'');
INSERT INTO idempotency_keys VALUES('cmd','sid','create',X'0000FF',4);
INSERT INTO blobs VALUES('blob','sid','binary',2,X'00FF',5);
INSERT INTO blob_files VALUES('ref','sid','file','binary','file',2,'hash',4);
INSERT INTO workspaces(workspace_id,canonical_path,display_name,root_display,created_at_ms,updated_at_ms)
 VALUES('ws','path','ws','ws',1,2);
INSERT INTO transcript_cursors VALUES('sid','relative',99,3,7);
INSERT INTO session_annotations VALUES('sid','USER','personal',1,1,0,1);
INSERT INTO session_lineage(session_id,root_session_id) VALUES('sid','root');
INSERT INTO drafts(session_id,text,rev,updated_at_ms) VALUES('sid','draft',8,1);
INSERT INTO approvals VALUES('ap','sid',1,2,3,4,0,'',X'FF00');
INSERT INTO runs(run_id,session_id,kind,state,opened_at_ms,last_seen_at_ms) VALUES('r','sid',1,2,3,4);
INSERT INTO projection_log VALUES('before',10,11,'accounts',X'01');
INSERT INTO events VALUES('sid',19,21,'','i','item_upsert',
 CAST('{"Seq":19,"TsMs":21,"ItemUpsert":{"Kind":10,"ItemID":"i","Text":"old","LastSeq":19,"StartedAtMs":20,"UpdatedAtMs":21,"AccountSwitched":{}}}' AS BLOB));
INSERT INTO session_snapshots VALUES('sid',18,20,CAST('{"SnapshotSeq":18,"Items":[{"ItemID":"k","LastSeq":18,"Kind":10,"UpdatedAtMs":20}]}' AS BLOB));
INSERT INTO notifications(notif_id,kind,title,body,suggestion_json,created_at_ms) VALUES('n',7,'old','old','{}',1);
INSERT INTO accounts(account_id,agent_id,label,kind,secret_ref,is_default,created_at_ms,updated_at_ms) VALUES
 ('codex/default','codex','seed',1,X'ff',0,1,2),
 ('alias','codex','alias',3,X'ff',0,1,2),
 ('codex/acc_0123456789abcdef','codex','private',1,X'ff',1,1,2);
INSERT INTO sessions(session_id,agent_id,account_id,native_id,created_at_ms,updated_at_ms,remote_archived,detached_at_ms,deleted_at_ms) VALUES
 ('seed','codex','codex/default','same',1,2,0,0,0),
 ('other','codex','alias','same',1,2,0,0,0),
 ('sid','codex','codex/acc_0123456789abcdef','same',1,2,1,0,0),
 ('tombstone','codex','codex/default','same',1,2,0,0,42),
 ('orphan','codex','missing','lost',1,2,1,7,0);
INSERT INTO session_bindings(session_id,ordinal,account_id,native_id,created_at_ms) VALUES('sid',0,'codex/default','old',4);
INSERT INTO queue_items(item_id,session_id,position,state,pinned_account_id,client_turn_token,created_at_ms,updated_at_ms) VALUES
 ('pin','seed',0,1,'old','token',1,2),('inflight','seed',1,2,'','inflight',3,4),('ordinary','sid',0,1,'','',4,5);
INSERT INTO queue_meta VALUES('seed',1,'system',1,1,8),('sid',1,'manual',0,0,6);
INSERT INTO usage_ledger(id,agent_id,account_id,session_id,ts_ms,input_tokens) VALUES
 ('usg_1','codex','codex/acc_0123456789abcdef','sid',12,11),('bf_2','codex','unknown','',12,22);
PRAGMA user_version=6;`)
	return db
}

// Compare all columns including blobs, NULLs and revoked records.
func preserved(t *testing.T, db *sql.DB) map[string][][]any {
	t.Helper()
	out := map[string][][]any{}
	for _, table := range strings.Fields("host_identity devices pairing_tickets idempotency_keys blobs blob_files workspaces transcript_cursors session_annotations session_lineage drafts approvals runs events session_snapshots") {
		columns := "*"
		if table == "drafts" && scalar[int](t, db, "PRAGMA user_version") == 6 {
			// Expect the new pull watermark to default to zero on every v6 row.
			columns = "*, 0 AS last_pull_rev"
		}
		rows, err := db.Query("SELECT " + columns + " FROM " + table + " ORDER BY 1")
		mustOK(t, err)
		cols, err := rows.Columns()
		mustOK(t, err)
		for rows.Next() {
			values := make([]any, len(cols))
			refs := make([]any, len(cols))
			for i := range refs {
				refs[i] = &values[i]
			}
			mustOK(t, rows.Scan(refs...))
			out[table] = append(out[table], values)
		}
		mustOK(t, rows.Err())
		mustOK(t, rows.Close())
		if len(out[table]) == 0 {
			t.Fatal(table)
		}
	}
	return out
}

func TestMigrateV6WAL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test's.db")
	std := t.TempDir()
	home := filepath.Join(dir, "accounts", "codex", "acc_0123456789abcdef")
	mustOK(t, os.MkdirAll(home, 0700))
	db := legacyDB(t, path)
	execute(t, db, "UPDATE accounts SET home_dir=? WHERE is_default=1", home)
	before := preserved(t, db)
	info, err := os.Stat(path + "-wal")
	mustOK(t, err)
	if info.Size() == 0 {
		t.Fatal("expected outstanding WAL commits")
	}
	s, err := Open(path, WithStandardRoots(map[string]string{"codex": std}))
	mustOK(t, err)
	defer s.Close()
	if !reflect.DeepEqual(before, preserved(t, s.readDB)) {
		t.Fatal("protected rows changed")
	}
	backups, err := filepath.Glob(path + ".v6-*.bak")
	mustOK(t, err)
	if len(backups) != 1 {
		t.Fatal(backups)
	}
	info, err = os.Stat(backups[0])
	mustOK(t, err)
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Fatal(info.Mode())
	}
	backup, err := sql.Open("sqlite", backups[0])
	mustOK(t, err)
	defer backup.Close()
	if scalar[int](t, backup, "PRAGMA user_version") != 6 || !reflect.DeepEqual(before, preserved(t, backup)) ||
		scalar[string](t, backup, "SELECT home_dir FROM accounts WHERE is_default=1") != home {
		t.Fatal("backup missed WAL commits")
	}
	if scalar[int](t, s.readDB, "PRAGMA user_version") != 7 || scalar[int](t, s.readDB, "SELECT count(*) FROM sessions") != 5 {
		t.Fatal("lost sessions")
	}
	if scalar[int](t, s.readDB, "SELECT count(*) FROM projection_log") != 0 || scalar[string](t, s.readDB, "SELECT value FROM meta WHERE key='relay_identity'") != "opaque" {
		t.Fatal("incorrect epoch cleanup")
	}
	for _, name := range []string{"accounts", "usage_daily", "session_bindings", "sessions_v6", "ledger_v6"} {
		if s.tableExists(name) {
			t.Fatalf("retired table %s", name)
		}
	}
	if scalar[int](t, s.readDB, "SELECT sum(input_tokens) FROM usage_legacy_archive") != 33 || scalar[int](t, s.readDB, "SELECT count(*) FROM usage_ledger") != 0 {
		t.Fatal("archive")
	}
	seed, err := s.GetSession("seed")
	mustOK(t, err)
	alias, err := s.GetSession("other")
	mustOK(t, err)
	history, err := s.GetSession("sid")
	mustOK(t, err)
	if seed.SourceID != SourceID("codex", pathKey(std)) || !strings.HasPrefix(alias.SourceID, "history_") || !history.RemoteArchived || history.SourceID == alias.SourceID {
		t.Fatal(seed, alias, history)
	}
	if scalar[int](t, s.readDB, "SELECT count(*) FROM sessions WHERE detached_at_ms=7 OR deleted_at_ms=42") != 2 {
		t.Fatal("lost tombstones")
	}
	loc, err := s.GetHistoryLocator("sid", "same")
	mustOK(t, err)
	if loc.HomeLeaf != filepath.Base(home) || loc.RootIdentity == "" {
		t.Fatal(loc)
	}
	if _, err := s.GetHistoryLocator("sid", "old"); err != ErrNotFound {
		t.Fatal(err)
	}
	if scalar[int](t, s.readDB, "SELECT count(*) FROM history_locators") != 1 {
		t.Fatal("unexpected locators")
	}
	q, err := s.LoadQueueState("seed")
	mustOK(t, err)
	if !q.Paused || q.PausedBySystem || q.PausedForQuota || q.Version != 9 || len(q.Items) != 2 || q.Items[0].ClientTurnToken != "token" || q.Items[0].State != model.QueueItemStateNeedsConfirm || q.Items[1].State != model.QueueItemStateNeedsConfirm {
		t.Fatal(q)
	}
	q, err = s.LoadQueueState("sid")
	mustOK(t, err)
	if !q.Paused || q.PausedReason != "manual" || q.Version != 7 || q.Items[0].State != model.QueueItemStateQueued {
		t.Fatal(q)
	}
	if err = s.SaveQueueState(q); err != nil {
		t.Fatal(err)
	}
	events, err := s.ListEventsAfter("sid", 18, 1)
	mustOK(t, err)
	if len(events) != 1 || events[0].Seq != 19 || events[0].TsMs != 21 {
		t.Fatal(events)
	}
	item := events[0].ItemUpsert
	if item.Kind != model.ItemKindSystemNotice || item.ItemID != "i" || item.LastSeq != 19 || item.UpdatedAtMs != 21 || item.StartedAtMs != 20 || item.Text == "old" {
		t.Fatal(item)
	}
	snap, err := s.GetSessionSnapshot("sid")
	mustOK(t, err)
	if snap.Items[0].Kind != model.ItemKindSystemNotice || snap.Items[0].LastSeq != 18 || snap.Items[0].ItemID != "k" || snap.Items[0].UpdatedAtMs != 20 {
		t.Fatal(snap)
	}
	epoch, err := s.HostEpoch()
	mustOK(t, err)
	if epoch == "before" || epoch == "" {
		t.Fatal(epoch)
	}
	mustOK(t, s.AppendProjectionDelta(&model.HostDelta{HostEpoch: epoch, Rev: 9}))
	mustOK(t, s.Close())
	s2, err := Open(path)
	mustOK(t, err)
	defer s2.Close()
	again, err := s2.HostEpoch()
	mustOK(t, err)
	files, err := filepath.Glob(path + ".v6-*.bak")
	mustOK(t, err)
	if again != epoch || len(files) != 1 || scalar[int](t, s2.readDB, "SELECT count(*) FROM projection_log") != 1 {
		t.Fatal("second open changed v7")
	}
}

func TestMigrateV6Failures(t *testing.T) {
	for _, mode := range []string{"backup", "transaction", "foreign-key"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.db")
			db := legacyDB(t, path)
			s := &Store{writeDB: db, dbPath: path}
			switch mode {
			case "backup":
				s.dbPath = filepath.Join(t.TempDir(), "absent", "test.db")
			case "transaction":
				execute(t, db, "CREATE TRIGGER stop BEFORE DELETE ON projection_log BEGIN SELECT RAISE(ABORT,'rollback'); END")
			case "foreign-key":
				execute(t, db, "PRAGMA foreign_keys=OFF; CREATE TABLE bad(id TEXT REFERENCES devices(device_id)); INSERT INTO bad VALUES('missing'); PRAGMA foreign_keys=ON;")
			}
			err := s.migrate()
			if err == nil || mode == "backup" && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			if scalar[int](t, db, "PRAGMA user_version") != 6 || s.tableExists("data_sources") || scalar[int](t, db, "SELECT count(*) FROM accounts") != 3 || scalar[string](t, db, "SELECT pinned_account_id FROM queue_items WHERE item_id='pin'") != "old" || scalar[string](t, db, "SELECT value FROM meta WHERE key='host_epoch'") != "before" {
				t.Fatal("partial upgrade")
			}
		})
	}
}

func TestUnverifiedHistoryIsInert(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.db")
	db := legacyDB(t, path)
	other := t.TempDir()
	execute(t, db, "UPDATE accounts SET home_dir=?", other)
	execute(t, db, `UPDATE sessions SET workspace_id='ws',workspace_root='old',authorized_roots_json='["old"]',capabilities_json='{"SendMessage":true}'`)
	s, err := Open(path, WithStandardRoots(map[string]string{"codex": t.TempDir()}))
	mustOK(t, err)
	defer s.Close()
	for _, sid := range []string{"seed", "sid", "other", "orphan"} {
		rec, err := s.GetSession(sid)
		mustOK(t, err)
		if !rec.SourceReadOnly || rec.Capabilities.SendMessage || !rec.Capabilities.HistoryPagination || rec.WorkspaceRoot != "" || rec.WorkspaceID != "" || len(rec.AuthorizedRoots) != 0 {
			t.Fatal(rec)
		}
		if _, err := s.GetHistoryLocator(sid, rec.NativeID); err != ErrNotFound {
			t.Fatal(err)
		}
	}
	state, err := s.ListDataSources("codex")
	mustOK(t, err)
	for _, d := range state.Sources {
		if d.Kind != model.SourceKindHistory {
			continue
		}
		if d.UsageEnabled || d.SupportsUsage || d.RootPath != "" || d.PathKey != "" {
			t.Fatal(d)
		}
		if _, err := s.ApplyDataSourceUpdate(DataSourceUpdate{AgentID: "codex", ExpectedConfigRev: state.ConfigRev, Selections: []model.SourceSelection{{SourceID: d.SourceID, UsageEnabled: true}}}); err != ErrInvalidSource {
			t.Fatal(err)
		}
	}
}

func TestHistoryLocatorRejectsAliases(t *testing.T) {
	dir := t.TempDir()
	s := &Store{dataDir: dir}
	const leaf = "acc_0123456789abcdef"
	home := filepath.Join(dir, "accounts", "agent", leaf)
	mustOK(t, os.MkdirAll(home, 0700))
	for _, p := range []string{home + "-other", filepath.Dir(home), home + string(filepath.Separator) + ".." + string(filepath.Separator) + leaf, "relative"} {
		if got, _ := s.verifyHome("agent", "agent/"+leaf, p); got != "" {
			t.Fatal("noncanonical home")
		}
	}
	if got, _ := s.verifyHome("agent", "agent/acc_abcdef0123456789", home); got != "" {
		t.Fatal("mismatched owner")
	}
	if err := os.Symlink(home, filepath.Join(dir, "accounts", "agent", "acc_abcdef0123456789")); err == nil {
		if got, _ := s.verifyHome("agent", "agent/acc_abcdef0123456789", filepath.Join(dir, "accounts", "agent", "acc_abcdef0123456789")); got != "" {
			t.Fatal("linked home")
		}
	}
}
