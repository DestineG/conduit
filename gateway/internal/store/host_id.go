package store

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func openReadOnly(path string) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	path = filepath.ToSlash(abs)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
	return sql.Open("sqlite", uri.String())
}

// ReadDevices lists a profile without creating or migrating its database.
func ReadDevices(path string) ([]*Device, error) {
	if err := ValidateDBPath(path); err != nil {
		return nil, err
	}
	if path == ":memory:" {
		return nil, nil
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil
	}
	db, err := openReadOnly(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return (&Store{readDB: db}).ListDevices()
}

// ReadHostID verifies a profile without creating or migrating its database.
func ReadHostID(path string) (string, error) {
	if path == ":memory:" {
		return "", ErrNotFound
	}
	if err := ValidateDBPath(path); err != nil {
		return "", err
	}
	db, err := openReadOnly(path)
	if err != nil {
		return "", err
	}
	defer db.Close()
	var id string
	err = db.QueryRow("SELECT host_id FROM host_identity WHERE id=1").Scan(&id)
	return id, err
}
