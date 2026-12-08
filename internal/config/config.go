package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
)

var flagConfigPath = pflag.String("config", "", "Path to TOML config file (default: ~/.config/taproom/config.toml)")

// Maps normalized config keys (snake_case or kebab-case) to pflag names.
var keyToFlag = map[string]string{
	"theme":        "theme",
	"hide-columns": "hide-columns",
	"sort-column":  "sort-column",
	"filters":      "filters",
	"hide-help":    "hide-help",
	"load-timer":   "load-timer",
}

// DefaultPath returns $XDG_CONFIG_HOME/taproom/config.toml or ~/.config/taproom/config.toml.
func DefaultPath() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "taproom", "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "taproom", "config.toml"), nil
}

// Apply loads the TOML config file (if present) and sets any pflag flags that
// were not explicitly overridden on the command line.
func Apply(fs *pflag.FlagSet) error {
	path := *flagConfigPath
	explicit := path != ""
	if !explicit {
		var err error
		path, err = DefaultPath()
		if err != nil {
			return nil
		}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		if !explicit && errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	entries, err := parseTOML(string(raw))
	if err != nil {
		return fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	return applyEntries(fs, entries)
}

func applyEntries(fs *pflag.FlagSet, entries map[string]string) error {
	for rawKey, val := range entries {
		normKey := strings.ReplaceAll(strings.ToLower(rawKey), "_", "-")
		flagName, ok := keyToFlag[normKey]
		if !ok {
			return fmt.Errorf("unknown config key: %q", rawKey)
		}
		if fs.Changed(flagName) {
			continue
		}
		if err := fs.Set(flagName, val); err != nil {
			return fmt.Errorf("invalid value for %q: %w", rawKey, err)
		}
	}
	return nil
}

// parseTOML parses a flat TOML configuration file supporting strings, booleans,
// string arrays (single- or multi-line), and '#' comments.
func parseTOML(content string) (map[string]string, error) {
	result := make(map[string]string)
	lines := strings.Split(content, "\n")

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(stripComment(lines[i]))
		if line == "" {
			continue
		}

		eqIdx := strings.IndexByte(line, '=')
		if eqIdx < 0 {
			return nil, fmt.Errorf("line %d: expected key = value", i+1)
		}

		key := strings.TrimSpace(line[:eqIdx])
		val := strings.TrimSpace(line[eqIdx+1:])
		if key == "" {
			return nil, fmt.Errorf("line %d: empty key", i+1)
		}

		// Accumulate multi-line arrays until closing ']'
		if strings.HasPrefix(val, "[") && !hasClosingBracket(val) {
			var b strings.Builder
			b.WriteString(val)
			for i+1 < len(lines) {
				i++
				next := strings.TrimSpace(stripComment(lines[i]))
				b.WriteByte(' ')
				b.WriteString(next)
				if hasClosingBracket(next) {
					break
				}
			}
			val = b.String()
		}

		parsed, err := parseValue(val)
		if err != nil {
			return nil, fmt.Errorf("line %d (%s): %w", i+1, key, err)
		}
		result[key] = parsed
	}

	return result, nil
}

func stripComment(line string) string {
	var quote byte
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if quote == '"' && c == '\\' {
				escaped = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
		} else if c == '#' {
			return line[:i]
		}
	}
	return line
}

func hasClosingBracket(s string) bool {
	var quote byte
	escaped := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if quote == '"' && c == '\\' {
				escaped = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
		} else if c == ']' {
			return true
		}
	}
	return false
}

func parseValue(val string) (string, error) {
	val = strings.TrimSpace(val)
	if val == "" {
		return "", fmt.Errorf("empty value")
	}

	switch val[0] {
	case '"':
		s, err := strconv.Unquote(val)
		if err != nil {
			return "", fmt.Errorf("invalid string %s: %w", val, err)
		}
		return s, nil
	case '\'':
		if len(val) < 2 || val[len(val)-1] != '\'' {
			return "", fmt.Errorf("unterminated string %s", val)
		}
		return val[1 : len(val)-1], nil
	case '[':
		if val[len(val)-1] != ']' {
			return "", fmt.Errorf("unterminated array %s", val)
		}
		inner := strings.TrimSpace(val[1 : len(val)-1])
		if inner == "" {
			return "", nil
		}
		parts, err := splitArrayElements(inner)
		if err != nil {
			return "", err
		}
		elems := make([]string, 0, len(parts))
		for _, p := range parts {
			elem, err := parseValue(p)
			if err != nil {
				return "", err
			}
			elems = append(elems, elem)
		}
		return strings.Join(elems, ","), nil
	default:
		if val == "true" || val == "false" {
			return val, nil
		}
		return "", fmt.Errorf("unsupported value %q", val)
	}
}

func splitArrayElements(s string) ([]string, error) {
	var parts []string
	var quote byte
	escaped := false
	start := 0

	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			if quote == '"' && c == '\\' {
				escaped = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
		} else if c == ',' {
			part := strings.TrimSpace(s[start:i])
			if part != "" {
				parts = append(parts, part)
			}
			start = i + 1
		}
	}

	if quote != 0 {
		return nil, fmt.Errorf("unterminated string in array")
	}
	if tail := strings.TrimSpace(s[start:]); tail != "" {
		parts = append(parts, tail)
	}
	return parts, nil
}
