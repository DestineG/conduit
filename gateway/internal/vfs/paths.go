package vfs

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/conduit-dev/conduit/gateway/internal/model"
)

var (
	angleFileURIRe = regexp.MustCompile(`(?i)<(file://[^<>]+)>`)
	bareFileURIRe  = regexp.MustCompile("(?i)file://[^\\s<>()\\[\\]\"'`]+")
)

func isASCIIAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// NormalizeFileURI normalizes a local file:// URI or local absolute filesystem path into a cleaned
// absolute path. It strips #fragment (e.g. #L10-L20) and ?query, decodes percent-escapes (%20, c%3A, UTF-8),
// and strictly rejects non-localhost file:// hosts, UNC network paths (\\server\share), and relative paths.
func NormalizeFileURI(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false
	}
	// Strip #fragment (e.g. #L10-L20) and ?query
	if idx := strings.IndexByte(s, '#'); idx >= 0 {
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, '?'); idx >= 0 {
		s = s[:idx]
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", false
	}

	low := strings.ToLower(s)
	if strings.HasPrefix(low, "file://") {
		rest := s[len("file://"):]
		var pathPart string
		if strings.HasPrefix(rest, "/") {
			pathPart = rest
		} else if strings.HasPrefix(strings.ToLower(rest), "localhost/") {
			pathPart = rest[len("localhost"):]
		} else {
			// Reject remote/non-localhost host (e.g. file://server/share/file) to prevent SMB/NTLM leaks.
			return "", false
		}
		unescaped, err := url.PathUnescape(pathPart)
		if err != nil {
			return "", false
		}
		// Reject UNC paths disguised after percent-decoding (e.g. file:////server/share or %5C%5Cserver).
		if strings.HasPrefix(unescaped, "//") || strings.HasPrefix(unescaped, `\\`) {
			return "", false
		}
		// Strip leading slash before Windows drive letter (e.g. /C:/Users/... or /c:/Users/...).
		if len(unescaped) >= 3 && unescaped[0] == '/' && isASCIIAlpha(unescaped[1]) && unescaped[2] == ':' {
			unescaped = unescaped[1:]
		}
		s = unescaped
	} else {
		// Reject other URI schemes (http://, https://, etc.) and UNC network paths.
		if strings.HasPrefix(s, `\\`) || strings.HasPrefix(s, "//") {
			return "", false
		}
		if idx := strings.Index(s, "://"); idx > 0 {
			return "", false
		}
	}

	p := filepath.FromSlash(s)
	if strings.HasPrefix(p, `\\`) || strings.HasPrefix(p, "//") {
		return "", false
	}
	cleaned := filepath.Clean(p)
	if strings.HasPrefix(cleaned, `\\`) || strings.HasPrefix(cleaned, "//") {
		return "", false
	}
	if !filepath.IsAbs(cleaned) {
		return "", false
	}
	return cleaned, true
}

// ExtractReferencedFilePaths extracts ONLY explicit file:// links (Markdown links and bare file:// URIs)
// from text and returns deduplicated normalized absolute local file paths.
// Plain non-URI text paths are intentionally NOT extracted to avoid false-positive authorization.
func ExtractReferencedFilePaths(text string) []string {
	if !strings.Contains(strings.ToLower(text), "file://") {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	add := func(candidate string) {
		candidate = strings.TrimRight(candidate, ".,;")
		norm, ok := NormalizeFileURI(candidate)
		if !ok {
			return
		}
		key := norm
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		out = append(out, norm)
	}
	for _, m := range angleFileURIRe.FindAllStringSubmatch(text, -1) {
		if len(m) == 2 {
			add(m[1])
		}
	}
	for _, m := range bareFileURIRe.FindAllString(text, -1) {
		add(m)
	}
	return out
}

// IsSensitivePath blocks secret/credential/system paths even inside authorized workspace roots (#375 P0-B, #557).
func IsSensitivePath(p string) bool {
	slashed := strings.ToLower(filepath.ToSlash(filepath.Clean(p)))
	base := strings.ToLower(filepath.Base(p))

	for _, name := range []string{"SystemRoot", "WINDIR"} {
		if root := os.Getenv(name); root != "" {
			prefix := strings.TrimRight(strings.ToLower(filepath.ToSlash(filepath.Clean(root))), "/")
			if slashed == prefix || strings.HasPrefix(slashed, prefix+"/") {
				return true
			}
		}
	}

	// OS directories are sensitive only at the filesystem root.
	for _, root := range []string{"c:/windows", "/system", "/private/etc", "/var/run/secrets", "/etc", "/proc", "/sys"} {
		if slashed == root || strings.HasPrefix(slashed, root+"/") {
			return true
		}
	}

	// Credential and browser directories may occur anywhere.
	for _, seg := range []string{
		"/.ssh/",
		"/.aws/",
		"/.gnupg/",
		"/.kube/",
		"/.config/gcloud/",
		"/appdata/roaming/gcloud/",
		"/.azure/",
		"/appdata/local/google/chrome/user data/",
		"/appdata/local/microsoft/edge/user data/",
		"/appdata/roaming/mozilla/firefox/profiles/",
		"/library/keychains/",
		"/library/application support/google/chrome/",
		"/library/application support/microsoft edge/",
		"/library/application support/bravesoftware/brave-browser/",
		"/library/application support/firefox/profiles/",
		"/library/application support/chromium/",
		"/library/safari/",
		"/.config/google-chrome/",
		"/.config/chromium/",
		"/.mozilla/firefox/",
	} {
		if strings.HasSuffix(slashed, strings.TrimSuffix(seg, "/")) || strings.Contains(slashed, seg) || strings.HasPrefix(slashed, strings.TrimPrefix(seg, "/")) {
			return true
		}
	}

	// Block ~/.conduit/ (master.key, gateway.db, accounts, etc.) EXCEPT ~/.conduit/inbox/.
	if (strings.Contains(slashed, "/.conduit/") && !strings.Contains(slashed, "/.conduit/inbox/")) ||
		(strings.HasPrefix(slashed, ".conduit/") && !strings.HasPrefix(slashed, ".conduit/inbox/")) {
		return true
	}

	// Specific nested credential files.
	if strings.HasSuffix(slashed, "/.codex/auth.json") || strings.HasSuffix(slashed, "/.docker/config.json") {
		return true
	}

	// Sensitive filenames & extensions.
	if base == ".env" || strings.HasPrefix(base, ".env.") ||
		base == "auth.json" || base == "credentials.json" || base == "secrets.json" ||
		base == "master.key" || base == "runtime.json" ||
		base == "key.properties" || base == "credentials.db" ||
		base == "application_default_credentials.json" ||
		base == "token.json" || base == "tokens.json" ||
		base == ".npmrc" || base == ".pypirc" || base == ".netrc" || base == ".git-credentials" ||
		strings.HasPrefix(base, "gateway.db") ||
		strings.HasPrefix(base, "id_rsa") || strings.HasPrefix(base, "id_ed25519") ||
		strings.HasPrefix(base, "id_ecdsa") || strings.HasPrefix(base, "id_dsa") ||
		strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") ||
		strings.HasSuffix(base, ".p12") || strings.HasSuffix(base, ".pfx") ||
		strings.HasSuffix(base, ".jks") || strings.HasSuffix(base, ".keystore") ||
		strings.HasSuffix(base, ".kdbx") || strings.HasSuffix(base, ".ppk") {
		return true
	}
	return false
}

func sameLocalPath(a, b string) bool {
	ca := filepath.Clean(a)
	cb := filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

// ResolveAuthorizedPath validates that rawPath lies inside WorkspaceRoot, AuthorizedRoots, inboxDir,
// optional operator extraRoots, OR matches an exact regular file in allowedFiles (session-referenced single-file whitelist).
// It enforces IsSensitivePath on both the source path and EvalSymlinks target, and distinguishes NOT_FOUND from FORBIDDEN.
func (s *Service) ResolveAuthorizedPath(sessionID, rawPath string, wsRoot string, authRoots []string, allowedFiles []string) (string, error) {
	rawPath = strings.TrimSpace(rawPath)
	if rawPath == "" {
		return "", model.NewError(model.ErrorCodeInvalidArgument, "empty file path")
	}
	if strings.HasPrefix(strings.ToLower(rawPath), "file://") {
		norm, ok := NormalizeFileURI(rawPath)
		if !ok {
			return "", model.NewError(model.ErrorCodeForbidden, "invalid or remote file URI is blocked")
		}
		rawPath = norm
	} else {
		if strings.HasPrefix(rawPath, `\\`) || strings.HasPrefix(rawPath, "//") {
			return "", model.NewError(model.ErrorCodeForbidden, "UNC network path is blocked")
		}
		rawPath = filepath.FromSlash(rawPath)
	}

	extraRoots := s.ExtraRoots()
	roots := make([]string, 0, len(authRoots)+len(extraRoots)+2)
	if wsRoot != "" && isFilesystemRootCandidate(wsRoot) {
		roots = append(roots, wsRoot)
	}
	for _, r := range authRoots {
		if isFilesystemRootCandidate(r) {
			roots = append(roots, r)
		}
	}
	roots = append(roots, s.uploadDir(sessionID))
	roots = append(roots, extraRoots...)

	var resolvedRoots []string
	for _, r := range roots {
		rAbs, err := filepath.Abs(r)
		if err != nil {
			continue
		}
		if rReal, err := filepath.EvalSymlinks(rAbs); err == nil {
			resolvedRoots = append(resolvedRoots, rReal)
		} else {
			resolvedRoots = append(resolvedRoots, rAbs)
		}
	}

	var candidates []string
	if filepath.IsAbs(rawPath) {
		candidates = append(candidates, rawPath)
	} else {
		for _, r := range resolvedRoots {
			candidates = append(candidates, filepath.Join(r, rawPath))
		}
	}

	inbox, _ := filepath.EvalSymlinks(s.inboxDir)
	inRootButMissing := false
	for _, cand := range candidates {
		abs, err := filepath.Abs(cand)
		if err != nil {
			continue
		}
		realPath, err := filepath.EvalSymlinks(abs)
		if err != nil {
			if os.IsNotExist(err) {
				// Check whether the parent directory (or cleaned abs path) lies inside an authorized root.
				parentReal, pErr := filepath.EvalSymlinks(filepath.Dir(abs))
				checkPath := abs
				if pErr == nil {
					checkPath = filepath.Join(parentReal, filepath.Base(abs))
				}
				for _, rr := range resolvedRoots {
					if isWithinRoot(checkPath, rr) {
						if IsSensitivePath(abs) || IsSensitivePath(checkPath) {
							return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
						}
						inRootButMissing = true
						break
					}
				}
			}
			continue
		}
		if inbox != "" && isWithinRoot(realPath, inbox) {
			id, _, ok := strings.Cut(strings.TrimPrefix(filepath.Base(realPath), "att_"), "_")
			if ok {
				if att, err := s.ResolveUpload(sessionID, "att_"+id); err == nil {
					actual, e := filepath.EvalSymlinks(att.FilePath)
					if e == nil && sameLocalPath(actual, realPath) {
						return realPath, nil
					}
				}
			}
			return "", model.NewError(model.ErrorCodeForbidden, "unowned inbox path")
		}
		for _, rr := range resolvedRoots {
			if isWithinRoot(realPath, rr) {
				if IsSensitivePath(abs) || IsSensitivePath(realPath) {
					return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
				}
				return realPath, nil
			}
		}
	}

	// Single-file exact whitelist matching (NEVER merges into directory roots; regular files only; dual IsSensitivePath check).
	if filepath.IsAbs(rawPath) && len(allowedFiles) > 0 {
		if abs, err := filepath.Abs(rawPath); err == nil {
			if realPath, rErr := filepath.EvalSymlinks(abs); rErr == nil {
				info, sErr := os.Stat(realPath)
				if sErr == nil && info.Mode().IsRegular() {
					for _, af := range allowedFiles {
						afNorm, ok := NormalizeFileURI(af)
						if !ok {
							continue
						}
						afReal, afErr := filepath.EvalSymlinks(afNorm)
						if afErr != nil {
							continue
						}
						if sameLocalPath(realPath, afReal) {
							if IsSensitivePath(abs) || IsSensitivePath(realPath) {
								return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
							}
							return realPath, nil
						}
					}
				}
			} else if os.IsNotExist(rErr) {
				for _, af := range allowedFiles {
					if afNorm, ok := NormalizeFileURI(af); ok && sameLocalPath(abs, afNorm) {
						if IsSensitivePath(abs) {
							return "", model.NewError(model.ErrorCodeForbidden, "access to sensitive file is blocked")
						}
						inRootButMissing = true
						break
					}
				}
			}
		}
	}

	if inRootButMissing {
		return "", model.NewError(model.ErrorCodeNotFound, "file not found")
	}
	return "", model.NewError(model.ErrorCodeForbidden, "path is outside authorized workspace/artifact/inbox roots")
}

func isWithinRoot(target, root string) bool {
	t := filepath.Clean(target)
	r := filepath.Clean(root)
	if runtime.GOOS == "windows" {
		t = strings.ToLower(t)
		r = strings.ToLower(r)
	}
	if t == r {
		return true
	}
	if !strings.HasSuffix(r, string(filepath.Separator)) {
		r += string(filepath.Separator)
	}
	return strings.HasPrefix(t, r)
}

// isFilesystemRootCandidate rejects virtual workspace IDs like "agy-project:<id>"
// so they never interfere with ResolveAuthorizedPath on Windows (#415).
func isFilesystemRootCandidate(r string) bool {
	r = strings.TrimSpace(r)
	if r == "" || strings.HasPrefix(r, "agy-project:") {
		return false
	}
	if !filepath.IsAbs(r) && strings.Contains(r, ":") {
		return false
	}
	return true
}
