package store

import (
	"context"
	"time"
)

// ConsumePairingTicketAndUpsertDevice commits both changes or neither.
func (s *Store) ConsumePairingTicketAndUpsertDevice(ctx context.Context, ticketID string, d *Device) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	res, err := tx.ExecContext(ctx, `UPDATE pairing_tickets SET consumed_at_ms=?, consumed_by_device_id=? WHERE ticket_id=? AND consumed_at_ms=0 AND expires_at_ms>?`, now, d.DeviceID, ticketID, now)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, upsertDeviceSQL, deviceArgs(d)...); err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
