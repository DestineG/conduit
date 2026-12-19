package store

import (
	"database/sql"
	"net/url"
	"path/filepath"
	"strings"
)

// ReadHostID verifies a profile without creating or migrating its database.
func ReadHostID(path string) (string, error) {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return "", err
	}
	defer db.Close()
	var id string
	err = db.QueryRow("SELECT host_id FROM host_identity WHERE id=1").Scan(&id)
	return id, err
}
