package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadEnv reads a .env file from the given path and sets any variables that are
// not already defined in the process environment. Existing environment
// variables always win so production deployments can override file values.
//
// The format matches the common .env convention: one KEY=VALUE per line, lines
// starting with '#' are comments, and surrounding whitespace is trimmed. Values
// may optionally be wrapped in single or double quotes.
func LoadEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		value := strings.TrimSpace(line[eq+1:])
		value = strings.Trim(value, `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
	return scanner.Err()
}
