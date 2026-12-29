package config

import (
	"fmt"
	"regexp"
	"strings"
)

var snowflakePattern = regexp.MustCompile(`^\d{17,20}$`)

// ParseIDList splits a comma-separated list of Discord IDs, trimming spaces,
// dropping empty entries and duplicates. Any entry that is not a snowflake is
// an error, so a typo in the env file fails at startup instead of silently
// leaving a bot ignored.
func ParseIDList(raw string) ([]string, error) {
	var ids []string
	seen := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		id := strings.TrimSpace(part)
		if id == "" {
			continue
		}
		if !snowflakePattern.MatchString(id) {
			return nil, fmt.Errorf("%q is not a Discord ID", id)
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}
