package core

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type Manager struct {
	RootDir      string
	Username     string
	Password     string
	SessionTTL   time.Duration
	TokenTTL     time.Duration
	secretKey    string
	Access       *AccessControl
	mu           sync.Mutex
	sessions     map[string]sessionInfo
	downloads    map[string]downloadInfo
	sessionToken map[string]string
}

type sessionInfo struct {
	User    string
	Expires time.Time
}

type downloadInfo struct {
	Session string
	Expires time.Time
}

type TextFile struct {
	Path         string
	Name         string
	Content      string
	Size         int64
	SizeFmt      string
	ModTime      time.Time
	TimeFmt      string
	Encoding     string
	LineCount    int
	Editable     bool
	LastModified time.Time
	Checksum     string
}

type Item struct {
	Name    string
	Path    string
	IsDir   bool
	Size    int64
	SizeFmt string
	ModTime time.Time
	TimeFmt string
}

type Listing struct {
	Items      []Item
	CurrentDir string
	ParentDir  string
	HasParent  bool
}

type UploadSource struct {
	Name string
	Open func() (io.ReadCloser, error)
}

// TreeNode is a single node in the directory tree.
// Directories expose their children; files have no children.
type TreeNode struct {
	Name     string
	Path     string
	IsDir    bool
	Children []TreeNode
}

// SearchResult is a fuzzy filename match.
type SearchResult struct {
	Name  string
	Path  string
	IsDir bool
}

func NewManager(rootDir, username, password, secretKey string, sessionTTL, tokenTTL time.Duration) (*Manager, error) {
	if rootDir == "" {
		return nil, fmt.Errorf("root dir is required")
	}
	if err := os.MkdirAll(rootDir, 0755); err != nil {
		return nil, err
	}
	if tokenTTL <= 0 {
		tokenTTL = sessionTTL
	}
	return &Manager{
		RootDir:      rootDir,
		Username:     username,
		Password:     password,
		SessionTTL:   sessionTTL,
		TokenTTL:     tokenTTL,
		secretKey:    secretKey,
		Access:       NewAccessControl(),
		sessions:     make(map[string]sessionInfo),
		downloads:    make(map[string]downloadInfo),
		sessionToken: make(map[string]string),
	}, nil
}

func (m *Manager) Login(username, password string) (string, time.Time, error) {
	if username != m.Username || password != m.Password {
		return "", time.Time{}, fmt.Errorf("invalid credentials")
	}
	token := randomToken()
	expires := time.Now().Add(m.SessionTTL)
	m.mu.Lock()
	m.sessions[token] = sessionInfo{User: username, Expires: expires}
	m.mu.Unlock()
	return token, expires, nil
}

func (m *Manager) ValidateSession(token string) bool {
	if token == "" {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupLocked(time.Now())
	_, ok := m.sessions[token]
	return ok
}

func (m *Manager) SessionExpires(token string) (time.Time, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupLocked(time.Now())
	s, ok := m.sessions[token]
	return s.Expires, ok
}

func (m *Manager) Logout(sessionToken string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, sessionToken)
	if dt, ok := m.sessionToken[sessionToken]; ok {
		delete(m.downloads, dt)
		delete(m.sessionToken, sessionToken)
	}
}

func (m *Manager) DownloadToken(sessionToken string) (string, error) {
	if !m.ValidateSession(sessionToken) {
		return "", fmt.Errorf("invalid session")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if token, ok := m.sessionToken[sessionToken]; ok {
		if di, ok := m.downloads[token]; ok && time.Now().Before(di.Expires) {
			return token, nil
		}
		delete(m.downloads, token)
		delete(m.sessionToken, sessionToken)
	}
	token := randomToken()
	expires := time.Now().Add(m.TokenTTL)
	if s, ok := m.sessions[sessionToken]; ok && s.Expires.Before(expires) {
		expires = s.Expires
	}
	m.downloads[token] = downloadInfo{Session: sessionToken, Expires: expires}
	m.sessionToken[sessionToken] = token
	return token, nil
}

func (m *Manager) ValidateDownloadToken(token string) bool {
	if token == "" {
		return false
	}
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupLocked(now)
	_, ok := m.downloads[token]
	return ok
}

func (m *Manager) SessionByDownloadToken(token string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupLocked(time.Now())
	di, ok := m.downloads[token]
	return di.Session, ok
}

func (m *Manager) List(relDir, sortBy, order string) (Listing, error) {
	relDir, ok := CleanRelPath(relDir)
	if !ok {
		return Listing{}, fmt.Errorf("invalid path")
	}
	if m.Access.IsPrivate(relDir) {
		return Listing{}, fmt.Errorf("access denied")
	}
	dirPath, err := m.resolveDir(relDir)
	if err != nil {
		return Listing{}, err
	}
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return Listing{}, err
	}
	items := make([]Item, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		itemPath := JoinRelPath(relDir, entry.Name())
		// Filter private items
		if m.Access.IsPrivate(itemPath) {
			continue
		}
		items = append(items, Item{
			Name:    entry.Name(),
			Path:    itemPath,
			IsDir:   entry.IsDir(),
			Size:    info.Size(),
			SizeFmt: formatSize(info.Size()),
			ModTime: info.ModTime(),
			TimeFmt: info.ModTime().Format("2006-01-02 15:04:05"),
		})
	}
	sortBy = normalizeSort(sortBy)
	order = normalizeOrder(order)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		less := false
		switch sortBy {
		case "time":
			less = items[i].ModTime.Before(items[j].ModTime)
		case "size":
			less = items[i].Size < items[j].Size
		default:
			less = strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
		}
		if order == "desc" {
			return !less
		}
		return less
	})
	return Listing{
		Items:      items,
		CurrentDir: relDir,
		ParentDir:  ParentRelPath(relDir),
		HasParent:  relDir != "",
	}, nil
}

// Tree returns the full directory tree under the root, directories first
// then files, each group sorted case-insensitively by name.
func (m *Manager) Tree() ([]TreeNode, error) {
	rootAbs, err := filepath.Abs(m.RootDir)
	if err != nil {
		return nil, err
	}
	nodes, err := buildTree(rootAbs, "")
	if err != nil {
		return nil, err
	}
	// Filter private nodes
	return m.Access.FilterPrivateTree(nodes), nil
}

func buildTree(dirAbs, rel string) ([]TreeNode, error) {
	entries, err := os.ReadDir(dirAbs)
	if err != nil {
		return nil, err
	}
	var dirs, files []os.DirEntry
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e)
		} else {
			files = append(files, e)
		}
	}
	less := func(s []os.DirEntry, i, j int) bool {
		return strings.ToLower(s[i].Name()) < strings.ToLower(s[j].Name())
	}
	sort.Slice(dirs, func(i, j int) bool { return less(dirs, i, j) })
	sort.Slice(files, func(i, j int) bool { return less(files, i, j) })

	nodes := make([]TreeNode, 0, len(dirs)+len(files))
	appendNode := func(e os.DirEntry) {
		childRel := JoinRelPath(rel, e.Name())
		node := TreeNode{Name: e.Name(), Path: childRel, IsDir: e.IsDir()}
		if e.IsDir() {
			if children, err := buildTree(filepath.Join(dirAbs, e.Name()), childRel); err == nil {
				node.Children = children
			}
		}
		nodes = append(nodes, node)
	}
	for _, d := range dirs {
		appendNode(d)
	}
	for _, f := range files {
		appendNode(f)
	}
	return nodes, nil
}

// Search performs a fuzzy (subsequence) filename match across the whole root
// and returns matching files and directories, sorted by path.
func (m *Manager) Search(query string) ([]SearchResult, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return nil, nil
	}
	rootAbs, err := filepath.Abs(m.RootDir)
	if err != nil {
		return nil, err
	}
	var results []SearchResult
	err = filepath.WalkDir(rootAbs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel := m.RootRelative(p)
		if rel == "" {
			return nil
		}
		// Filter private items
		if m.Access.IsPrivate(rel) {
			return nil
		}
		if fuzzyMatch(strings.ToLower(d.Name()), query) {
			results = append(results, SearchResult{Name: d.Name(), Path: rel, IsDir: d.IsDir()})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(results, func(i, j int) bool {
		return strings.ToLower(results[i].Path) < strings.ToLower(results[j].Path)
	})
	return results, nil
}

// fuzzyMatch reports whether every character of query appears in text in
// order (subsequence match), the common "fuzzy filename" behavior.
func fuzzyMatch(text, query string) bool {
	i := 0
	for j := 0; j < len(text) && i < len(query); j++ {
		if text[j] == query[i] {
			i++
		}
	}
	return i == len(query)
}

func (m *Manager) Upload(relDir string, sources []UploadSource) ([]string, error) {
	relDir, ok := CleanRelPath(relDir)
	if !ok {
		return nil, fmt.Errorf("invalid path")
	}
	// Check write permission
	if !m.Access.IsWriteable(relDir) {
		return nil, fmt.Errorf("upload denied: directory is read-only")
	}
	dirPath, err := m.resolveDir(relDir)
	if err != nil {
		return nil, err
	}
	uploaded := make([]string, 0, len(sources))
	for _, src := range sources {
		if src.Name == "" || src.Open == nil {
			continue
		}
		name := filepath.Base(src.Name)
		rc, err := src.Open()
		if err != nil {
			return uploaded, err
		}
		func() {
			defer rc.Close()
			dst, err := os.Create(filepath.Join(dirPath, name))
			if err != nil {
				uploaded = append(uploaded, "")
				return
			}
			defer dst.Close()
			_, err = io.Copy(dst, rc)
			if err == nil {
				uploaded = append(uploaded, name)
			}
		}()
	}
	cleaned := uploaded[:0]
	for _, name := range uploaded {
		if name != "" {
			cleaned = append(cleaned, name)
		}
	}
	return cleaned, nil
}

func (m *Manager) Delete(relPath string) error {
	// Check write permission (check parent directory)
	parent := ParentRelPath(relPath)
	if !m.Access.IsWriteable(parent) {
		return fmt.Errorf("delete denied: directory is read-only")
	}
	path, err := m.resolveFile(relPath)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func (m *Manager) Detail(relPath string) (Item, error) {
	clean, ok := CleanRelPath(relPath)
	if !ok || clean == "" {
		return Item{}, fmt.Errorf("invalid path")
	}
	pathAbs, err := m.safeJoin(clean, false)
	if err != nil {
		pathAbs, err = m.safeJoin(clean, true)
	}
	if err != nil {
		return Item{}, err
	}
	info, err := os.Stat(pathAbs)
	if err != nil {
		return Item{}, err
	}
	return Item{
		Name:    filepath.Base(pathAbs),
		Path:    clean,
		IsDir:   info.IsDir(),
		Size:    info.Size(),
		SizeFmt: formatSize(info.Size()),
		ModTime: info.ModTime(),
		TimeFmt: info.ModTime().Format("2006-01-02 15:04:05"),
	}, nil
}

func (m *Manager) ReadText(relPath string) (TextFile, error) {
	pathAbs, err := m.resolveFile(relPath)
	if err != nil {
		return TextFile{}, err
	}
	info, err := os.Stat(pathAbs)
	if err != nil {
		return TextFile{}, err
	}
	if info.Size() > 1024*1024 {
		return TextFile{}, fmt.Errorf("file too large")
	}
	data, err := os.ReadFile(pathAbs)
	if err != nil {
		return TextFile{}, err
	}
	if !utf8.Valid(data) {
		return TextFile{}, fmt.Errorf("file is not utf-8 text")
	}
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	return TextFile{
		Path:         relPath,
		Name:         filepath.Base(pathAbs),
		Content:      content,
		Size:         info.Size(),
		SizeFmt:      formatSize(info.Size()),
		ModTime:      info.ModTime(),
		TimeFmt:      info.ModTime().Format("2006-01-02 15:04:05"),
		Encoding:     "utf-8",
		LineCount:    countLines(content),
		Editable:     isTextEditable(pathAbs),
		LastModified: info.ModTime(),
		Checksum:     textChecksum(content),
	}, nil
}

func (m *Manager) SaveText(relPath, content string, expectedModTime time.Time) (TextFile, error) {
	// Check write permission
	parent := ParentRelPath(relPath)
	if !m.Access.IsWriteable(parent) {
		return TextFile{}, fmt.Errorf("save denied: directory is read-only")
	}
	pathAbs, err := m.resolveFile(relPath)
	if err != nil {
		return TextFile{}, err
	}
	info, err := os.Stat(pathAbs)
	if err != nil {
		return TextFile{}, err
	}
	if !isTextEditable(pathAbs) {
		return TextFile{}, fmt.Errorf("file type is not editable")
	}
	if !expectedModTime.IsZero() && !info.ModTime().Equal(expectedModTime) {
		return TextFile{}, fmt.Errorf("file was modified by another process")
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if err := os.WriteFile(pathAbs, []byte(content), info.Mode().Perm()); err != nil {
		return TextFile{}, err
	}
	updated, err := os.Stat(pathAbs)
	if err != nil {
		return TextFile{}, err
	}
	return TextFile{
		Path:         relPath,
		Name:         filepath.Base(pathAbs),
		Content:      content,
		Size:         updated.Size(),
		SizeFmt:      formatSize(updated.Size()),
		ModTime:      updated.ModTime(),
		TimeFmt:      updated.ModTime().Format("2006-01-02 15:04:05"),
		Encoding:     "utf-8",
		LineCount:    countLines(content),
		Editable:     true,
		LastModified: updated.ModTime(),
		Checksum:     textChecksum(content),
	}, nil
}

func (m *Manager) DownloadPath(relPath string) (string, error) {
	return m.resolveFile(relPath)
}

func (m *Manager) resolveDir(relDir string) (string, error) {
	return m.safeJoin(relDir, true)
}

func (m *Manager) resolveFile(relPath string) (string, error) {
	return m.safeJoin(relPath, false)
}

func (m *Manager) safeJoin(rel string, wantDir bool) (string, error) {
	rel, ok := CleanRelPath(rel)
	if !ok {
		return "", fmt.Errorf("invalid path")
	}
	pathAbs, err := filepath.Abs(filepath.Join(m.RootDir, rel))
	if err != nil {
		return "", err
	}
	rootAbs, err := filepath.Abs(m.RootDir)
	if err != nil {
		return "", err
	}
	if pathAbs != rootAbs && !strings.HasPrefix(pathAbs, rootAbs+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid path")
	}
	info, err := os.Stat(pathAbs)
	if err != nil {
		return "", err
	}
	if wantDir && !info.IsDir() {
		return "", fmt.Errorf("not a directory")
	}
	if !wantDir && info.IsDir() {
		return "", fmt.Errorf("not a file")
	}
	return pathAbs, nil
}

func (m *Manager) cleanupLocked(now time.Time) {
	for token, s := range m.sessions {
		if now.After(s.Expires) {
			delete(m.sessions, token)
			if dt, ok := m.sessionToken[token]; ok {
				delete(m.downloads, dt)
				delete(m.sessionToken, token)
			}
		}
	}
	for token, d := range m.downloads {
		if now.After(d.Expires) {
			delete(m.downloads, token)
			if d.Session != "" {
				delete(m.sessionToken, d.Session)
			}
		}
	}
}

func randomToken() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return strings.TrimRight(strings.ReplaceAll(strings.ReplaceAll(filepath.Base(fmt.Sprintf("%x", buf)), ".", ""), "/", ""), "=")
}

func normalizeSort(sortBy string) string {
	switch sortBy {
	case "time", "size":
		return sortBy
	default:
		return "name"
	}
}

func normalizeOrder(order string) string {
	if order == "desc" {
		return "desc"
	}
	return "asc"
}

func formatSize(size int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	value := float64(size)
	for _, unit := range units {
		if value < 1024 || unit == "TB" {
			if unit == "B" {
				return fmt.Sprintf("%.0f %s", value, unit)
			}
			return fmt.Sprintf("%.1f %s", value, unit)
		}
		value /= 1024
	}
	return fmt.Sprintf("%d B", size)
}

func CleanRelPath(rel string) (string, bool) {
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	if rel == "" {
		return "", true
	}
	if strings.HasPrefix(rel, "/") {
		return "", false
	}
	cleaned := path.Clean(rel)
	if cleaned == "." {
		return "", true
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	return cleaned, true
}

func JoinRelPath(dir, name string) string {
	if dir == "" {
		return name
	}
	return path.Join(dir, name)
}

func ParentRelPath(rel string) string {
	rel, ok := CleanRelPath(rel)
	if !ok || rel == "" {
		return ""
	}
	parent := path.Dir(rel)
	if parent == "." {
		return ""
	}
	return parent
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func textChecksum(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum)
}

func isTextEditable(pathAbs string) bool {
	ext := strings.ToLower(filepath.Ext(pathAbs))
	switch ext {
	case ".md", ".txt", ".log", ".json", ".yaml", ".yml", ".ini", ".java", ".c", ".cc", ".cpp", ".cxx", ".h", ".hpp", ".hh", ".sh", ".toml", ".xml", ".html", ".css", ".js", ".ts", ".py":
		return true
	default:
		return false
	}
}

func (m *Manager) RootRelative(pathAbs string) string {
	rootAbs, _ := filepath.Abs(m.RootDir)
	abs, _ := filepath.Abs(pathAbs)
	return strings.TrimPrefix(strings.TrimPrefix(abs, rootAbs), string(filepath.Separator))
}
