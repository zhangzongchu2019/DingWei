package consenttargets

import (
	"encoding/json"
	"io"
	"strings"
)

// ParseSeed accepts the existing tenant -> canonical names configuration.
// Missing configuration seeds nothing; an explicit tenant:[] initializes that
// tenant to empty. Reject duplicate tenant keys instead of last-value-wins.
func ParseSeed(raw string) (map[string][]string, error) {
	out := map[string][]string{}
	if strings.TrimSpace(raw) == "" {
		return out, nil
	}
	d := json.NewDecoder(strings.NewReader(raw))
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return nil, ErrInvalid
	}
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return nil, ErrInvalid
		}
		tenant, ok := token.(string)
		if !ok || !validText(tenant, 256) {
			return nil, ErrInvalid
		}
		if _, exists := out[tenant]; exists {
			return nil, ErrInvalid
		}
		var names []string
		if err = d.Decode(&names); err != nil || names == nil {
			return nil, ErrInvalid
		}
		if len(names) > MaxTargets {
			return nil, ErrCapacity
		}
		out[tenant] = names
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') {
		return nil, ErrInvalid
	}
	if _, err = d.Token(); err != io.EOF {
		return nil, ErrInvalid
	}
	return out, nil
}
