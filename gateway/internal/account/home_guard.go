package account

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (s *Service) ResolveAccountEnv(accountID string) (driver.AccountEnv, error) {
	acc, err := s.st.GetAccount(accountID)
	if err != nil {
		return driver.AccountEnv{}, model.NewError(model.ErrorCodeNotFound, "account not found: "+accountID)
	}
	if acc.AgentID == "codex" {
		if err := s.CheckCodexHome(acc.AccountID, acc.HomeDir); err != nil {
			return driver.AccountEnv{}, err
		}
	}
	var apiKey string
	if acc.SecretRef != "" {
		apiKey, err = s.box.Open(acc.SecretRef)
		if err != nil {
			return driver.AccountEnv{}, fmt.Errorf("decrypt account secret: %w", err)
		}
	}
	return driver.AccountEnv{
		AccountID: acc.AccountID,
		AgentID:   acc.AgentID,
		Label:     acc.Label,
		Kind:      acc.Kind,
		HomeDir:   acc.HomeDir,
		APIKey:    apiKey,
		BaseURL:   acc.BaseURL,
		Resident:  acc.Kind == model.AccountKindHostManaged || acc.IsDefault,
	}, nil
}

func canonicalHome(path string) string {
	if path == "" {
		return ""
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}
	return filepath.Clean(path)
}

func (s *Service) CheckCodexHome(accountID, home string) error {
	key := canonicalHome(home)
	if key == "" {
		return nil
	}
	accounts, err := s.st.ListAccounts("codex")
	if err != nil {
		return err
	}
	for _, a := range accounts {
		if a.AccountID != accountID && canonicalHome(a.HomeDir) == key {
			return model.NewError(model.ErrorCodeInvalidArgument, "CODEX_HOME already used by "+a.AccountID)
		}
	}
	return nil
}

func (s *Service) saveAccount(a *model.Account) error {
	if a.AgentID == "codex" {
		s.homeMu.Lock()
		defer s.homeMu.Unlock()
		if err := s.CheckCodexHome(a.AccountID, a.HomeDir); err != nil {
			return err
		}
	}
	return s.st.UpsertAccount(a)
}

func (s *Service) UpdateAccountIdentity(accountID, identityHint, plan string) error {
	mu := s.quotaLock(accountID)
	mu.Lock()
	a, err := s.st.GetAccount(accountID)
	if err != nil || (a.IdentityHint == identityHint && a.Plan == plan) {
		mu.Unlock()
		return err
	}
	a.IdentityHint, a.Plan = identityHint, plan
	a.UpdatedAtMs = time.Now().UnixMilli()
	err = s.st.UpdateAccountHealthState(a)
	mu.Unlock()
	if err != nil {
		return err
	}
	a, err = s.GetAccount(accountID)
	if err == nil {
		s.notifyAccountsChanged([]model.Account{*a}, nil)
	}
	return err
}
