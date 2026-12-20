package api

import (
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
	"github.com/conduit-dev/conduit/gateway/internal/platform/secrets"
)

type receipts struct{ box *secrets.Box }

func (s receipts) SealReceipt(raw []byte) (string, error) {
	return s.box.Seal("receipt:" + string(raw))
}

func (s receipts) OpenReceipt(ciphertext string) ([]byte, error) {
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
