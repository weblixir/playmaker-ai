package config

import (
	"bufio"
	"errors"
	"io/fs"
	"os"
	"strings"
)

// I was too lazy to write this method and, at the same time, didn't want to
// add an external package dependency. So, I asked Google Search to find an
// implementation.
// Credit: Google Search and those Google copied it from.
func loadEnv(filename string) error {
	file, err := os.Open(filename)
	if err != nil && errors.Is(err, fs.ErrNotExist) {
		return err
	}

	defer file.Close()
	scanner := bufio.NewScanner(file)

	// First, collect all environment variables from .env file
	mappings := map[string]string{}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Optional: strip "export " prefix (e.g., export KEY=VALUE)
		line = strings.TrimPrefix(line, "export ")

		// Split on the first "=" so values containing "=" stay intact
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		// Strip any trailing comment.
		// TODO: it handles just the very basic! needs to improve it; but, for now,
		// it's good enough.
		if idx := strings.Index(value, " #"); idx != -1 {
			value = strings.TrimSpace(value[:idx])
		}

		// Remove surrounding single or double quotes if present
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}

		mappings[key] = value
	}

	// Finally, load all of the environment variables found.
	// Note:
	//   Do not overwrite variables already set in the OS environment
	for key, value := range mappings {
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}
