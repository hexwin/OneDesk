package core

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// AccessLevel defines the access control level for a path.
type AccessLevel int

const (
	AccessDefault   AccessLevel = iota // readonly, requires login
	AccessPublic                       // no login required
	AccessPrivate                      // completely hidden
	AccessWriteable                    // allows upload/delete
)

func (l AccessLevel) String() string {
	switch l {
	case AccessPublic:
		return "public"
	case AccessPrivate:
		return "private"
	case AccessWriteable:
		return "writeable"
	default:
		return "default"
	}
}

// AccessRule represents a single access control rule.
type AccessRule struct {
	Level   AccessLevel
	Pattern string // glob pattern
}

// AccessControl manages access control rules.
type AccessControl struct {
	Rules []AccessRule
}

// NewAccessControl creates an empty AccessControl.
func NewAccessControl() *AccessControl {
	return &AccessControl{}
}

// LoadAccessConfig loads rules from a config file.
// Format: <mode> <pattern> per line, # comments supported.
func LoadAccessConfig(path string) (*AccessControl, error) {
	ac := NewAccessControl()

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ac, nil
		}
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		level := parseAccessLevel(parts[0])
		pattern := parts[1]
		ac.Rules = append(ac.Rules, AccessRule{Level: level, Pattern: pattern})
	}

	return ac, scanner.Err()
}

func parseAccessLevel(s string) AccessLevel {
	switch strings.ToLower(s) {
	case "public":
		return AccessPublic
	case "private":
		return AccessPrivate
	case "writeable":
		return AccessWriteable
	default:
		return AccessDefault
	}
}

// Check returns the access level for a given relative path.
// Rules are checked in reverse order (last matching rule wins).
// Returns AccessDefault if no rules match.
func (ac *AccessControl) Check(relPath string) AccessLevel {
	if ac == nil {
		return AccessDefault
	}

	// Normalize path
	relPath = filepath.ToSlash(relPath)
	if relPath == "" || relPath == "." {
		relPath = ""
	}

	// Check rules in reverse order (last match wins)
	for i := len(ac.Rules) - 1; i >= 0; i-- {
		rule := ac.Rules[i]
		if matchPattern(rule.Pattern, relPath) {
			return rule.Level
		}
	}

	return AccessDefault
}

// IsPublic returns true if the path is publicly accessible.
func (ac *AccessControl) IsPublic(relPath string) bool {
	return ac.Check(relPath) == AccessPublic
}

// IsPrivate returns true if the path should be completely hidden.
func (ac *AccessControl) IsPrivate(relPath string) bool {
	return ac.Check(relPath) == AccessPrivate
}

// IsWriteable returns true if the path allows modifications.
func (ac *AccessControl) IsWriteable(relPath string) bool {
	return ac.Check(relPath) == AccessWriteable
}

// FilterPrivate removes private items from a list.
func (ac *AccessControl) FilterPrivate(items []Item) []Item {
	if ac == nil {
		return items
	}
	result := make([]Item, 0, len(items))
	for _, item := range items {
		if !ac.IsPrivate(item.Path) {
			result = append(result, item)
		}
	}
	return result
}

// FilterPrivateTree removes private nodes from a tree.
func (ac *AccessControl) FilterPrivateTree(nodes []TreeNode) []TreeNode {
	if ac == nil {
		return nodes
	}
	result := make([]TreeNode, 0, len(nodes))
	for _, node := range nodes {
		if ac.IsPrivate(node.Path) {
			continue
		}
		if node.Children != nil {
			node.Children = ac.FilterPrivateTree(node.Children)
		}
		result = append(result, node)
	}
	return result
}

// matchPattern checks if a path matches a glob pattern.
// Supported: *, **, *.ext, directory prefix.
// Patterns may be written with or without a leading slash.
func matchPattern(pattern, path string) bool {
	// Normalize; relative paths in this app never use a leading slash.
	pattern = strings.TrimPrefix(filepath.ToSlash(pattern), "/")
	path = strings.TrimPrefix(filepath.ToSlash(path), "/")

	// Exact match
	if pattern == path {
		return true
	}

	// Root match
	if pattern == "" && path == "" {
		return true
	}

	// Directory prefix match: shared matches shared/foo
	if pattern != "" && strings.HasPrefix(path, strings.TrimSuffix(pattern, "/")+"/") {
		return true
	}

	// Extension match: *.md matches foo.md
	if strings.HasPrefix(pattern, "*.") {
		ext := pattern[1:] // .md
		return strings.HasSuffix(path, ext)
	}

	// Use filepath.Match for single * patterns
	matched, err := filepath.Match(pattern, path)
	if err == nil && matched {
		return true
	}

	// Match against base name for patterns like *.secret
	base := filepath.Base(path)
	matched, err = filepath.Match(pattern, base)
	if err == nil && matched {
		return true
	}

	return false
}
