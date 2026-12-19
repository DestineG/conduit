package account

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/fsx"
	"github.com/conduit-dev/conduit/gateway/internal/platform/ids"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
	"github.com/conduit-dev/conduit/gateway/internal/store"
)

type LoginUpdateCallback func(ch model.AccountLoginChallenge)
type AccountsChangedCallback func(upserted []model.Account, removed []string)

// Service manages multi-account profiles, encrypted API key storage, interactive login flows,
// default account selection, quota refreshes, and RuntimePool acquisition.
type Service struct {
	st      *store.Store
	pool    *RuntimePool
	ledger  *QuotaLedger
	box     *secrets.Box
	dataDir string

	quotaLocks       sync.Map // account ID -> *sync.Mutex
	refreshing       map[string]chan struct{}
	refreshSlots     chan struct{}
	mu               sync.Mutex
	homeMu           sync.Mutex
	activeLogins     map[string]driver.LoginSession
	onLoginUpdate    LoginUpdateCallback
	onAccountsChg    AccountsChangedCallback
	onQuotaRecovered func(string, string)
	autoFailover     map[string]bool
}

func NewService(st *store.Store, pool *RuntimePool, ledger *QuotaLedger, box *secrets.Box, dataDir string) *Service {
	if box == nil {
		box = secrets.NewBox("")
	}
	if dataDir == "" {
		dataDir = fsx.DefaultConduitDir()
	}
	if ledger != nil {
		ledger.pool = pool
	}
	return &Service{
		st:         st,
		pool:       pool,
		ledger:     ledger,
		box:        box,
		dataDir:    dataDir,
		refreshing: make(map[string]chan struct{}), refreshSlots: make(chan struct{}, 3),
		activeLogins: make(map[string]driver.LoginSession),
		autoFailover: make(map[string]bool),
	}
}

func (s *Service) SetCallbacks(onLogin LoginUpdateCallback, onAccounts AccountsChangedCallback) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onLoginUpdate = onLogin
	s.onAccountsChg = onAccounts
}

func (s *Service) SetQuotaRecoveryHook(hook func(string, string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onQuotaRecovered = hook
}

func (s *Service) Pool() *RuntimePool   { return s.pool }
func (s *Service) Ledger() *QuotaLedger { return s.ledger }

// HasActiveLogin reports whether an interactive login challenge is currently in-flight for accountID (#378 P1-B).
func (s *Service) HasActiveLogin(accountID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sess := range s.activeLogins {
		if sess.Challenge().AccountID == accountID {
			return true
		}
	}
	return false
}

// EnsureDefaultAccountsForDrivers idempotently seeds default accounts for every registered driver
// (moved out of store/migrate.go per #375 P1-3 so store has zero vendor literals).
func (s *Service) EnsureDefaultAccountsForDrivers() error {
	now := time.Now().UnixMilli()
	for _, drv := range s.pool.ListDrivers() {
		info := drv.Info()
		if info.DisplayName != "" {
			displayNames.Store(info.AgentID, info.DisplayName)
		}
		existing, err := s.st.ListAccounts(info.AgentID)
		if err != nil || len(existing) > 0 {
			continue
		}
		accID := info.DefaultAccountID
		if accID == "" {
			accID = info.AgentID + "/default"
		}
		caps := drv.Capabilities()
		kind := model.AccountKindHostManaged
		homeDir := ""
		if caps.OAuthHomeProfile {
			kind = model.AccountKindOAuthHome
			if provider, ok := drv.(driver.DefaultHomeProvider); ok {
				var err error
				homeDir, err = provider.DefaultHomeDir()
				if err != nil {
					return err
				}
			}
		} else if caps.APIKeyProfile {
			kind = model.AccountKindAPIKey
		}
		acc := &model.Account{
			AccountID:   accID,
			AgentID:     info.AgentID,
			Label:       "",
			Kind:        kind,
			State:       model.AccountStateReady,
			HomeDir:     homeDir,
			IsDefault:   true,
			SwitchMode:  caps.AccountSwitchMode,
			CreatedAtMs: now,
			UpdatedAtMs: now,
		}
		if err := s.saveAccount(acc); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ListAccounts(agentID string) ([]model.Account, error) {
	accs, err := s.st.ListAccounts(agentID)
	if err != nil {
		return nil, err
	}
	for i := range accs {
		accs[i].RuntimeActive = s.pool.IsActive(accs[i].AccountID)
		if len(accs[i].QuotaWindows) == 0 {
			accs[i].QuotaWindows = s.ledger.LocalWindows(accs[i].AgentID, accs[i].AccountID)
		}
	}
	return accs, nil
}

func (s *Service) GetAccount(accountID string) (*model.Account, error) {
	acc, err := s.st.GetAccount(accountID)
	if err != nil {
		return nil, err
	}
	acc.RuntimeActive = s.pool.IsActive(acc.AccountID)
	if len(acc.QuotaWindows) == 0 {
		acc.QuotaWindows = s.ledger.LocalWindows(acc.AgentID, acc.AccountID)
	}
	return acc, nil
}

func (s *Service) DefaultAccountID(agentID string) string {
	accs, err := s.st.ListAccounts(agentID)
	if err != nil || len(accs) == 0 {
		return agentID + "/default"
	}
	for _, a := range accs {
		if a.IsDefault && !a.Disabled {
			return a.AccountID
		}
	}
	return accs[0].AccountID
}

func (s *Service) AcquireRuntime(ctx context.Context, accountID string) (driver.Runtime, error) {
	env, err := s.ResolveAccountEnv(accountID)
	if err != nil {
		return nil, err
	}
	return s.pool.Acquire(ctx, env)
}

type AddAccountParams struct {
	AgentID      string
	Label        string
	Kind         model.AccountKind
	APIKey       string
	BaseURL      string
	SetAsDefault bool
	BadgeColor   string
}

func (s *Service) AddAccount(ctx context.Context, p AddAccountParams) (*model.Account, error) {
	if strings.TrimSpace(p.AgentID) == "" || strings.TrimSpace(p.Label) == "" {
		return nil, model.NewError(model.ErrorCodeInvalidArgument, "agent_id and label are required")
	}
	drv, ok := s.pool.Driver(p.AgentID)
	if !ok {
		return nil, model.NewError(model.ErrorCodeNotFound, "unknown agent: "+p.AgentID)
	}
	caps := drv.Capabilities()
	if p.Kind == model.AccountKindHostManaged {
		return nil, model.NewError(model.ErrorCodeForbidden, "cannot manually create host-managed account")
	}

	now := time.Now().UnixMilli()
	accID := fmt.Sprintf("%s/%s", p.AgentID, ids.NewPrefixed("acc"))
	homeDir := filepath.Join(s.dataDir, "accounts", p.AgentID, strings.TrimPrefix(accID, p.AgentID+"/"))
	if err := os.MkdirAll(homeDir, 0o700); err != nil {
		return nil, err
	}

	var secretRef string
	state := model.AccountStateLoggedOut
	if p.Kind == model.AccountKindAPIKey {
		if strings.TrimSpace(p.APIKey) == "" {
			return nil, model.NewError(model.ErrorCodeInvalidArgument, "api_key is required for API_KEY account")
		}
		var err error
		secretRef, err = s.box.Seal(strings.TrimSpace(p.APIKey))
		if err != nil {
			return nil, err
		}
		state = model.AccountStateReady
	}

	acc := &model.Account{
		AccountID:   accID,
		AgentID:     p.AgentID,
		Label:       strings.TrimSpace(p.Label),
		Kind:        p.Kind,
		State:       state,
		HomeDir:     homeDir,
		SecretRef:   secretRef,
		BaseURL:     strings.TrimSpace(p.BaseURL),
		IsDefault:   p.SetAsDefault,
		SwitchMode:  caps.AccountSwitchMode,
		BadgeColor:  strings.TrimSpace(p.BadgeColor),
		CreatedAtMs: now,
		UpdatedAtMs: now,
	}
	if err := s.saveAccount(acc); err != nil {
		return nil, err
	}
	if p.SetAsDefault {
		_ = s.st.SetDefaultAccount(acc.AgentID, acc.AccountID)
	}
	s.notifyAccountsChanged([]model.Account{*acc}, nil)
	return acc, nil
}

type UpdateAccountParams struct {
	AccountID  string
	Label      *string
	APIKey     *string
	BaseURL    *string
	Disabled   *bool
	BadgeColor *string
}

func (s *Service) UpdateAccount(ctx context.Context, p UpdateAccountParams) (*model.Account, error) {
	mu := s.quotaLock(p.AccountID)
	mu.Lock()
	acc, evict, err := s.updateProfileLocked(p)
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	if evict {
		s.pool.Evict(acc.AccountID)
	}
	s.notifyAccountsChanged([]model.Account{*acc}, nil)
	return acc, nil
}

func (s *Service) updateProfileLocked(p UpdateAccountParams) (*model.Account, bool, error) {
	evict := false
	acc, err := s.st.GetAccount(p.AccountID)
	if err != nil {
		return nil, false, model.NewError(model.ErrorCodeNotFound, "account not found")
	}
	if p.Label != nil && strings.TrimSpace(*p.Label) != "" {
		acc.Label = strings.TrimSpace(*p.Label)
	}
	if p.BaseURL != nil {
		newURL := strings.TrimSpace(*p.BaseURL)
		if newURL != acc.BaseURL {
			acc.BaseURL = newURL
			evict = true
		}
	}
	if p.BadgeColor != nil {
		acc.BadgeColor = strings.TrimSpace(*p.BadgeColor)
	}
	if p.Disabled != nil {
		acc.Disabled = *p.Disabled
		if acc.Disabled {
			acc.State = model.AccountStateDisabled
			evict = true
		} else if acc.State == model.AccountStateDisabled {
			acc.State = model.AccountStateReady
		}
	}
	if p.APIKey != nil && strings.TrimSpace(*p.APIKey) != "" {
		ref, err := s.box.Seal(strings.TrimSpace(*p.APIKey))
		if err != nil {
			return nil, false, err
		}
		acc.SecretRef = ref
		acc.State = model.AccountStateReady
		evict = true
	}
	acc.UpdatedAtMs = time.Now().UnixMilli()
	if err := s.saveAccount(acc); err != nil {
		return nil, false, err
	}
	return acc, evict, nil
}

func (s *Service) RemoveAccount(ctx context.Context, accountID string, purgeHomeDir bool) error {
	acc, err := s.st.GetAccount(accountID)
	if err != nil {
		return model.NewError(model.ErrorCodeNotFound, "account not found")
	}
	if acc.Kind == model.AccountKindHostManaged {
		return model.NewError(model.ErrorCodeForbidden, "cannot remove host-managed account")
	}
	if strings.HasSuffix(accountID, "/default") {
		return model.NewError(model.ErrorCodeForbidden, "cannot remove default profile")
	}
	s.pool.Evict(accountID)
	if err := s.st.DeleteAccount(accountID); err != nil {
		return err
	}
	if purgeHomeDir && acc.HomeDir != "" && strings.Contains(acc.HomeDir, filepath.Join("accounts", acc.AgentID)) {
		_ = os.RemoveAll(acc.HomeDir)
	}
	s.notifyAccountsChanged(nil, []string{accountID})
	return nil
}

func (s *Service) SetDefaultAccount(agentID, accountID string, autoFailover *bool) (*model.AgentInfo, error) {
	if _, err := s.st.GetAccount(accountID); err != nil {
		return nil, model.NewError(model.ErrorCodeNotFound, "account not found")
	}
	if err := s.st.SetDefaultAccount(agentID, accountID); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if autoFailover != nil {
		s.autoFailover[agentID] = *autoFailover
	}
	af := s.autoFailover[agentID]
	s.mu.Unlock()

	accs, _ := s.ListAccounts(agentID)
	s.notifyAccountsChanged(accs, nil)

	drv, ok := s.pool.Driver(agentID)
	if !ok {
		return &model.AgentInfo{AgentID: agentID, DefaultAccountID: accountID, AutoFailover: af}, nil
	}
	info := drv.Info()
	info.DefaultAccountID = accountID
	info.AutoFailover = af
	return &info, nil
}

func (s *Service) StartLogin(ctx context.Context, accountID string, method model.AccountLoginMethod, apiKey string) (model.AccountLoginChallenge, error) {
	acc, err := s.st.GetAccount(accountID)
	if err != nil {
		return model.AccountLoginChallenge{}, model.NewError(model.ErrorCodeNotFound, "account not found")
	}
	if acc.Kind == model.AccountKindHostManaged {
		return model.AccountLoginChallenge{}, model.NewError(model.ErrorCodeUnsupported, "host-managed account does not support remote login")
	}
	if method == model.AccountLoginMethodAPIKey && strings.TrimSpace(apiKey) != "" {
		if _, err := s.UpdateAccount(ctx, UpdateAccountParams{AccountID: accountID, APIKey: &apiKey}); err != nil {
			return model.AccountLoginChallenge{}, err
		}
		return model.AccountLoginChallenge{
			LoginID:   ids.NewPrefixed("login"),
			AccountID: accountID,
			Method:    method,
			Status:    model.AccountLoginStatusCompleted,
			Message:   "API Key 已保存并加密",
		}, nil
	}

	rt, err := s.AcquireRuntime(ctx, accountID)
	if err != nil {
		return model.AccountLoginChallenge{}, err
	}
	env, err := s.ResolveAccountEnv(accountID)
	if err != nil {
		return model.AccountLoginChallenge{}, err
	}
	sess, err := rt.StartLogin(ctx, driver.LoginStartReq{
		Account: env,
		Method:  method,
		APIKey:  apiKey,
	})
	if err != nil {
		return model.AccountLoginChallenge{}, err
	}
	ch := sess.Challenge()
	s.applyLoginHealth(model.FactAccountStatusChanged{AccountID: accountID, State: model.AccountStateLoggingIn})

	s.mu.Lock()
	s.activeLogins[ch.LoginID] = sess
	s.mu.Unlock()

	go s.watchLoginSession(accountID, ch.LoginID, sess)
	return ch, nil
}

func (s *Service) watchLoginSession(accountID, loginID string, sess driver.LoginSession) {
	defer func() {
		s.mu.Lock()
		delete(s.activeLogins, loginID)
		s.mu.Unlock()
	}()
	for ch := range sess.Updates() {
		s.mu.Lock()
		cb := s.onLoginUpdate
		s.mu.Unlock()
		if cb != nil {
			cb(ch)
		}
		f := model.FactAccountStatusChanged{AccountID: accountID}
		switch ch.Status {
		case model.AccountLoginStatusCompleted:
			f.State = model.AccountStateReady
			if rt, err := s.AcquireRuntime(context.Background(), accountID); err == nil {
				f.State, f.Reason, f.Plan, f.IdentityHint = rt.Health(context.Background())
			}
		case model.AccountLoginStatusFailed:
			f.State, f.Reason = model.AccountStateError, ch.Message
		case model.AccountLoginStatusCancelled, model.AccountLoginStatusExpired:
			f.State = model.AccountStateLoggedOut
		default:
			continue
		}
		s.applyLoginHealth(f)
	}
}

func (s *Service) applyLoginHealth(f model.FactAccountStatusChanged) {
	if acc, err := s.UpdateHealth(f, time.Now().UnixMilli()); err == nil {
		s.notifyAccountsChanged([]model.Account{*acc}, nil)
	}
}

func (s *Service) quotaLock(id string) *sync.Mutex {
	lock, _ := s.quotaLocks.LoadOrStore(id, &sync.Mutex{})
	return lock.(*sync.Mutex)
}

// UpdateHealth serializes only the database transition, after the driver RPC.
func (s *Service) UpdateHealth(f model.FactAccountStatusChanged, now int64) (*model.Account, error) {
	mu := s.quotaLock(f.AccountID)
	mu.Lock()
	defer mu.Unlock()
	acc, err := s.st.GetAccount(f.AccountID)
	if err != nil {
		return nil, err
	}
	if acc.Disabled {
		acc.State = model.AccountStateDisabled
	} else if f.State != model.AccountStateReady || acc.State != model.AccountStateQuotaExhausted {
		acc.State, acc.StateReason = f.State, f.Reason
	}
	if f.Plan != "" {
		acc.Plan = f.Plan
	}
	if f.IdentityHint != "" {
		acc.IdentityHint = f.IdentityHint
	}
	acc.UpdatedAtMs = now
	return acc, s.st.UpdateAccountHealthState(acc)
}

func (s *Service) CancelLogin(ctx context.Context, accountID, loginID string) bool {
	s.mu.Lock()
	sess, ok := s.activeLogins[loginID]
	s.mu.Unlock()
	if !ok {
		return false
	}
	_ = sess.Cancel(ctx)
	return true
}

func (s *Service) RefreshQuota(ctx context.Context, accountID string) (*model.Account, error) {
	s.mu.Lock()
	if done := s.refreshing[accountID]; done != nil {
		s.mu.Unlock()
		select {
		case <-done:
			return s.GetAccount(accountID)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	done := make(chan struct{})
	s.refreshing[accountID] = done
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.refreshing, accountID); close(done); s.mu.Unlock() }()
	select {
	case s.refreshSlots <- struct{}{}:
		defer func() { <-s.refreshSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	before, err := s.st.GetAccount(accountID)
	if err != nil {
		return nil, model.NewError(model.ErrorCodeNotFound, "account not found")
	}
	var state model.AccountState
	var reason, plan, hint string
	var wins []model.QuotaWindow
	now := time.Now().UnixMilli()
	if rt, err := s.AcquireRuntime(ctx, accountID); err == nil {
		state, reason, plan, hint = rt.Health(ctx)
		if w, err := rt.RefreshQuota(ctx); err == nil {
			wins = w
		}
	}
	return s.writeQuota(accountID, func(acc *model.Account) bool {
		// A push received during the RPC supersedes this refresh, including
		// its fallback path that would otherwise mark fresh windows stale.
		if acc.AsOfMs > before.AsOfMs {
			return false
		}
		var asOf int64
		fresh := false
		for _, w := range wins {
			asOf = max(asOf, w.AsOfMs)
			fresh = fresh || !w.Stale
		}
		if fresh && asOf == 0 {
			asOf = now
		}
		if fresh && asOf < acc.AsOfMs {
			return false
		}
		if !acc.Disabled && state != model.AccountStateUnspecified && (fresh || acc.State != model.AccountStateQuotaExhausted || state != model.AccountStateReady) {
			acc.State, acc.StateReason = state, reason
		}
		if plan != "" {
			acc.Plan = plan
		}
		if hint != "" {
			acc.IdentityHint = hint
		}
		if fresh || asOf > acc.AsOfMs {
			acc.QuotaWindows, acc.AsOfMs = wins, asOf
		}
		acc.Stale = false
		if !fresh {
			for i, w := range acc.QuotaWindows {
				if w.HasOfficialQuota {
					acc.QuotaWindows[i].Stale = true
					acc.Stale = true
				}
			}
			if !acc.Stale {
				acc.QuotaWindows = s.ledger.LocalWindows(acc.AgentID, accountID)
				acc.AsOfMs = now
			}
		}
		return true
	})
}

func (s *Service) UpdateAccountQuota(f model.FactQuotaUpdated) error {
	_, err := s.writeQuota(f.AccountID, func(acc *model.Account) bool {
		if f.AsOfMs < acc.AsOfMs || (f.Stale && f.AsOfMs == acc.AsOfMs) {
			return false
		}
		acc.QuotaWindows, acc.AsOfMs, acc.Stale = f.Windows, f.AsOfMs, f.Stale
		return true
	})
	return err
}

// Serialize the cache read, comparison and write, never a driver RPC or callback.
func (s *Service) writeQuota(accountID string, apply func(*model.Account) bool) (*model.Account, error) {
	mu := s.quotaLock(accountID)
	mu.Lock()
	acc, err := s.st.GetAccount(accountID)
	if err != nil || !apply(acc) {
		mu.Unlock()
		return acc, err
	}
	if acc.Disabled {
		acc.State = model.AccountStateDisabled
	} else if state := quotaState(*acc); state != acc.State {
		acc.State, acc.StateReason = state, ""
	}
	acc.UpdatedAtMs = time.Now().UnixMilli()
	err = s.st.UpdateAccountQuota(acc)
	mu.Unlock()
	if err != nil {
		return nil, err
	}
	acc, err = s.GetAccount(accountID)
	if err != nil {
		return nil, err
	}
	s.notifyAccountsChanged([]model.Account{*acc}, nil)
	if !acc.Stale && !acc.Disabled && acc.State == model.AccountStateReady {
		if rem, ok := availableQuota(acc.QuotaWindows); ok && rem > 0 {
			s.mu.Lock()
			hook := s.onQuotaRecovered
			s.mu.Unlock()
			if hook != nil {
				hook(acc.AgentID, accountID)
			}
		}
	}
	return acc, nil
}

// FindFallbackAccount finds a healthy backup account for the same agent when quota is exhausted.
func (s *Service) FindFallbackAccount(agentID, excludeAccountID string) *model.AccountSwitchSuggestion {
	return s.FindFallbackAccountForModel(agentID, excludeAccountID, "")
}

func (s *Service) FindFallbackAccountForModel(agentID, excludeAccountID, modelID string) *model.AccountSwitchSuggestion {
	accs, err := s.st.ListAccounts(agentID)
	if err != nil {
		return nil
	}
	var best *model.Account
	bestRem := -1.0
	for i := range accs {
		a := &accs[i]
		if a.AgentID != agentID || a.AccountID == excludeAccountID || !a.EligibleSwitchTarget() || a.State != model.AccountStateReady {
			continue
		}
		rem, ok := quotaForModel(a.QuotaWindows, agentID, modelID)
		if !a.Stale && ok && rem > 0 && (best == nil || rem > bestRem) {
			best = a
			bestRem = rem
		}
	}
	if best == nil {
		return nil
	}
	label := EffectiveSwitchLabel(*best, len(accs))
	summary := fmt.Sprintf("可一键切换至「%s」继续（剩余 %.0f%%）", label, bestRem)
	return &model.AccountSwitchSuggestion{
		TargetAccountID:    best.AccountID,
		TargetAccountLabel: label,
		Summary:            summary,
		RemainingPercent:   bestRem,
		AutoResumeQueue:    true,
	}
}

func (s *Service) notifyAccountsChanged(upserted []model.Account, removed []string) {
	s.mu.Lock()
	cb := s.onAccountsChg
	s.mu.Unlock()
	if cb != nil {
		cb(upserted, removed)
	}
}

// SealReceipt protects command results, including login challenges and
// potentially sensitive drafts, with the gateway's existing master key.
func (s *Service) SealReceipt(raw []byte) (string, error) {
	return s.box.Seal("receipt:" + string(raw))
}

func (s *Service) OpenReceipt(ciphertext string) ([]byte, error) {
	plain, err := s.box.Open(ciphertext)
	if err != nil {
		return nil, err
	}
	raw, ok := strings.CutPrefix(plain, "receipt:")
	if !ok {
		return nil, model.NewError(model.ErrorCodeInternal, "invalid receipt")
	}
	return []byte(raw), nil
}
