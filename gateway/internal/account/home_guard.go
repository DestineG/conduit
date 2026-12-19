package account

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/driver"
	"github.com/conduit-dev/conduit/gateway/internal/model"
)

func (s *Service) ResolveAccountEnv(accountID string) (driver.AccountEnv, error) {
	acc, err := s.st.GetAccount(accountID)
	if err != nil {
		return driver.AccountEnv{}, model.NewError(model.ErrorCodeNotFound, "account not found: "+accountID)
	}
	if acc.HomeDir != "" || s.homeProvider(acc.AgentID) != nil {
		if err := s.checkHome(acc.AgentID, acc.AccountID, acc.HomeDir); err != nil {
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
		CacheDir:  filepath.Join(s.dataDir, "cache"),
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

func (s *Service) homeProvider(id string) driver.DefaultHomeProvider {
	if s.pool == nil {
		return nil
	}
	d, _ := s.pool.Driver(id)
	p, _ := d.(driver.DefaultHomeProvider)
	return p
}
func (s *Service) checkHome(agentID, accountID, home string) error {
	if provider := s.homeProvider(agentID); provider != nil && home == "" {
		var err error
		home, err = provider.DefaultHomeDir()
		if err != nil {
			return err
		}
	}
	key := canonicalHome(home)
	if key == "" {
		return nil
	}
	accounts, err := s.st.ListAccounts(agentID)
	if err != nil {
		return err
	}
	for _, a := range accounts {
		if p := s.homeProvider(agentID); p != nil && a.HomeDir == "" {
			a.HomeDir, err = p.DefaultHomeDir()
			if err != nil {
				return err
			}
		}
		if a.AccountID != accountID && canonicalHome(a.HomeDir) == key {
			return model.NewError(model.ErrorCodeInvalidArgument, "account home already used by "+a.AccountID)
		}
	}
	return nil
}

func (s *Service) saveAccount(a *model.Account) error {
	if a.HomeDir != "" || s.homeProvider(a.AgentID) != nil {
		s.homeMu.Lock()
		defer s.homeMu.Unlock()
		if err := s.checkHome(a.AgentID, a.AccountID, a.HomeDir); err != nil {
			return err
		}
	}
	return s.st.UpsertAccount(a)
}
