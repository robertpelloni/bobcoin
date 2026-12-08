package main

// loadDotEnv restores the centralized-config behavior the Node services have via
// dotenv. The root `.env` is the single source of truth for ports and service
// URLs (LATTICE_PORT, GAME_SERVER_PORT, SUPERNODE_PORT, ...). The Go services
// previously only read the raw process environment via os.Getenv, so when they
// were launched without those vars set they fell back to hardcoded defaults and
// silently disagreed with the rest of the stack (e.g. go-supertorrent binding
// :8000 while the frontend, built from root .env, expects :8081 -- and :8000
// may be squatted by an unrelated process). Loading .env here makes the Go
// services honor the same configuration as Node regardless of how they start.
//
// Parsing is intentionally dependency-free (no godotenv): KEY=VALUE lines, `#`
// comments, optional `export ` prefix, optional surrounding quotes, blank lines
// ignored. Values already present in the process environment always win so that
// explicit overrides (start.ps1, CI, or a shell) are never clobbered.

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// loadDotEnv walks up from the working directory (to a sane depth) looking for a
// `.env` file and applies it. Walking up lets each service find the shared root
// `.env` whether it is launched from the repo root or its own subdirectory.
func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for i := 0; i < 8; i++ {
		candidate := filepath.Join(dir, ".env")
		if data, err := os.ReadFile(candidate); err == nil {
			applyEnvBytes(data)
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func applyEnvBytes(data []byte) {
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.Index(line, "=")
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])

		// Strip an optional pair of surrounding quotes (single or double) so
		// values like `FOO="bar baz"` behave as expected; otherwise strip a
		// trailing inline comment for unquoted values (`FOO=bar # note`).
		if n := len(val); n >= 2 && (val[0] == '"' || val[0] == '\'') && val[n-1] == val[0] {
			val = val[1 : n-1]
		} else if hash := strings.Index(val, " #"); hash >= 0 {
			val = strings.TrimSpace(val[:hash])
		}

		if key == "" {
			continue
		}
		if _, alreadySet := os.LookupEnv(key); !alreadySet {
			_ = os.Setenv(key, val)
		}
	}
}
