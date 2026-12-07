package consenttargets

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestLiveTargetsSeedParserDistinguishesAbsentEmptyAndMalformed(t *testing.T) {
	for _, raw := range []string{"", "  ", "{}"} {
		p, err := ParseSeed(raw)
		if err != nil || len(p) != 0 {
			t.Fatalf("missing seed invalid: %q %v", raw, err)
		}
	}
	p, err := ParseSeed(`{"tenant":[]}`)
	if err != nil || p["tenant"] == nil || len(p) != 1 {
		t.Fatalf("explicit empty seed lost: %v %v", p, err)
	}
	for _, raw := range []string{`null`, `[]`, `{"tenant":null}`, `{"tenant":[],"tenant":[]}`, `{"tenant":[],"other":null}`, `{"tenant":[1]}`, `{"tenant":[]} {}`, `{"tenant":[]}true`, `{"tenant":[]} false`, `{"tenant":[]`, `{" tenant":[]}`} {
		if _, err = ParseSeed(raw); !errors.Is(err, ErrInvalid) {
			t.Fatalf("malformed seed not rejected: %q %v", raw, err)
		}
	}
	names := make([]string, 65)
	for i := range names {
		names[i] = "helper.owner"
	}
	raw, _ := json.Marshal(map[string][]string{"tenant": names})
	if _, err = ParseSeed(string(raw)); !errors.Is(err, ErrCapacity) {
		t.Fatalf("seed parser did not enforce 64 cap: %v", err)
	}
}
