package store

import (
	"context"
	"errors"
	"time"
)

var ErrDeviceLimitReached = errors.New("active device limit reached")

// ConsumePairingTicketAndUpsertDevice commits both changes or neither.
func (s *Store) ConsumePairingTicketAndUpsertDevice(ctx context.Context, ticketID string, d *Device) (bool, error) {
	return s.ConsumePairingTicketAndUpsertDeviceWithLimit(ctx, ticketID, d, 0)
}

// ConsumePairingTicketAndUpsertDeviceWithLimit excludes the pairing device
// from the active count so re-pairing does not require a spare slot.
func (s *Store) ConsumePairingTicketAndUpsertDeviceWithLimit(ctx context.Context, ticketID string, d *Device, maxActiveDevices int) (bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if maxActiveDevices > 0 {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices WHERE revoked_at_ms = 0 AND device_id != ?`, d.DeviceID).Scan(&count); err != nil {
			return false, err
		}
		if count >= maxActiveDevices {
			return false, ErrDeviceLimitReached
		}
	}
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
