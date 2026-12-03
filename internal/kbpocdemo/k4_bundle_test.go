package kbpocdemo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/kbpoc"
)

type k4Measurement struct {
	ID, Identity                                 string
	Expected, Returned, Hit, Miss, FalsePositive int
	Coordinates                                  []string
}

// Test-only reopening: no new server endpoint, production resolver or Build bypass.
func k4OpenExisting(root, auditName string) (*Demo, error) {
	real, err := filepath.EvalSymlinks(root)
	st, statErr := os.Stat(root)
	if err != nil || statErr != nil || real != root || !strings.HasPrefix(root, "/tmp/") || st.Mode().Perm() != 0700 {
		return nil, fmt.Errorf("private fixture root required")
	}
	now := func() time.Time { return time.Date(2026, 12, 2, 16, 0, 0, 0, time.UTC) }
	b, err := kbpoc.NewBuilder(root, filepath.Join(root, "index"), "fixture-enterprise", "k3-fixture-repo", kbpoc.DefaultBudget(), now)
	if err != nil {
		return nil, err
	}
	var pins map[string]string
	raw, _ := fixtures.ReadFile("fixtures/pins.json")
	if err = json.Unmarshal(raw, &pins); err != nil {
		return nil, err
	}
	policy, err := kbpoc.NewSandboxPolicy("fixture-enterprise", "k3-synthetic-v1", map[string][]kbpoc.Grant{
		"alpha": {{OwnerKey: "fixture-owner", DomainLevel: "D1", Visibility: "restricted"}},
		"beta":  {{OwnerKey: "fixture-owner", DomainLevel: "D1", Visibility: "restricted"}, {OwnerKey: "private-owner", DomainLevel: "D2", Visibility: "restricted"}},
	})
	if err != nil {
		return nil, err
	}
	audit, err := openAudit(filepath.Join(root, auditName))
	if err != nil {
		return nil, err
	}
	d := &Demo{providers: map[string]*kbpoc.Provider{}, sessions: map[string]session{}, audit: audit}
	ok := false
	defer func() {
		if !ok {
			audit.Close()
		}
	}()
	for _, ref := range []string{kbpoc.RefMain, kbpoc.RefPreprod, kbpoc.RefRulings, kbpoc.RefTasks} {
		g, state, e := b.LoadCurrent(ref)
		if e != nil || state != "active" || g.Snapshot.Commit != pins[ref] {
			return nil, fmt.Errorf("fixed active generation required")
		}
		p, e := kbpoc.NewProvider(b, ref, policy.Resolve, audit, now)
		if e != nil {
			return nil, e
		}
		d.providers[ref] = p
	}
	for _, name := range []string{"alpha", "beta"} {
		ctx, e := policy.Bind(context.Background(), name)
		if e != nil {
			return nil, e
		}
		token, e := randomToken()
		if e != nil {
			return nil, e
		}
		d.sessions[token] = session{name, ctx}
	}
	ok = true
	return d, nil
}

func k4IndexHashes(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, e := entry.Info()
		if e != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected index entry")
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		sum := sha256.Sum256(b)
		out[strings.TrimPrefix(path, root+"/")] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func k4Measure(t *testing.T, d *Demo, phase string) []k4Measurement {
	t.Helper()
	var set struct {
		Questions []struct {
			ID, Identity, Query, Kind string
			Expected                  []struct{ Ref, Commit, Path, Chunk string }
		}
	}
	if json.Unmarshal(FrozenAnswers(), &set) != nil || len(set.Questions) != 20 {
		t.Fatal("K4_FROZEN_TWENTY")
	}
	rows := []k4Measurement{}
	hitQuestions, missQuestions, negativeQuestions, falsePositive := 0, 0, 0, 0
	for _, q := range set.Questions {
		hits, e := d.Search(actor(d, q.Identity), q.Query)
		if e != nil || len(hits) > 5 {
			t.Fatal("K4_SEARCH_REPLAY", q.ID, e)
		}
		expected := map[string]bool{}
		for _, a := range q.Expected {
			expected[a.Ref+"@"+a.Commit+":"+a.Path+"#"+a.Chunk] = true
		}
		row := k4Measurement{ID: q.ID, Identity: q.Identity, Expected: len(expected), Returned: len(hits), Coordinates: []string{}}
		for _, h := range hits {
			c := coordinate(h)
			row.Coordinates = append(row.Coordinates, c)
			if expected[c] {
				row.Hit++
			} else {
				row.FalsePositive++
			}
		}
		sort.Strings(row.Coordinates)
		row.Miss = row.Expected - row.Hit
		if row.Hit > 0 {
			hitQuestions++
		}
		if row.Miss > 0 {
			missQuestions++
		}
		if q.Kind == "must_not_hit" {
			negativeQuestions++
			if row.Returned != 0 {
				t.Fatal("K4_NEGATIVE_LEAK", q.ID)
			}
		}
		falsePositive += row.FalsePositive
		if row.FalsePositive != 0 {
			t.Fatal("K4_FALSE_POSITIVE", q.ID)
		}
		b, _ := json.Marshal(row)
		t.Logf("K4_TWENTY phase=%s %s", phase, b)
		rows = append(rows, row)
	}
	// Preserve the independently reviewed K3 measurement; do not redefine misses as hits.
	if hitQuestions != 14 || missQuestions != 4 || negativeQuestions != 2 || falsePositive != 0 {
		t.Fatalf("K4_RETRIEVAL_DRIFT hit=%d miss=%d negative=%d false=%d", hitQuestions, missQuestions, negativeQuestions, falsePositive)
	}
	t.Logf("K4_METRICS phase=%s top5_positive=14/18 hit=14 miss=4 false=0 correct_negative=2", phase)
	return rows
}

func k4IdentityMatrix(t *testing.T, d *Demo, phase string) {
	t.Helper()
	h, e := d.Search(actor(d, "beta"), "私有金丝雀")
	if e != nil || len(h) != 1 {
		t.Fatal("K4_BETA_POSITIVE", e)
	}
	a, e := d.Search(actor(d, "alpha"), "私有金丝雀")
	if e != nil || len(a) != 0 {
		t.Fatal("K4_ALPHA_PRIVATE_LEAK", e)
	}
	_, e = d.providers[kbpoc.RefMain].Fetch(actor(d, "alpha"), h[0].Reference)
	if e != kbpoc.ErrHidden {
		t.Fatal("K4_CROSS_IDENTITY_FETCH", e)
	}
	path := d.SessionPaths()["alpha"]
	denied := request(d, "GET", path+"fetch?ref=main&source="+h[0].Reference)
	missing := request(d, "GET", path+"fetch?ref=main&source=missing")
	if denied.Code != 404 || missing.Code != 404 || denied.Body.String() != missing.Body.String() {
		t.Fatal("K4_UNIFORM_IDENTITY_DENIAL")
	}
	spoof := request(d, "GET", path+"?identity=beta&q=私有金丝雀")
	if strings.Contains(spoof.Body.String(), "<pre class=\"snippet\"># 私有") {
		t.Fatal("K4_IDENTITY_SPOOF")
	}
	if request(d, "GET", "/s/not-a-session/").Code != 404 {
		t.Fatal("K4_UNKNOWN_SESSION")
	}
	t.Logf("K4_IDENTITY phase=%s beta_hit=1 alpha_hit=0 cross_fetch=hidden hidden_equals_missing=true query_identity_ignored=true unknown_session=404", phase)
}

func TestK4FreshExistingAndRestoredSandbox(t *testing.T) {
	root, e := os.MkdirTemp("/tmp", "kb4-replay-")
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		os.RemoveAll(root)
		if _, e := os.Stat(root); !os.IsNotExist(e) {
			t.Error("K4_SANDBOX_CLEANUP")
		}
	}()
	d, e := Build(root)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	fresh := k4Measure(t, d, "fresh")
	k4IdentityMatrix(t, d, "fresh")
	before := k4IndexHashes(t, filepath.Join(root, "index"))
	sourceBefore := k4IndexHashes(t, filepath.Join(root, "reader.git"))
	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := k4OpenExisting(root, "audit-k4-reopen.jsonl")
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	if old := k4Measure(t, reopened, "existing"); !reflect.DeepEqual(fresh, old) {
		t.Fatal("K4_EXISTING_REPLAY_DRIFT")
	}
	k4IdentityMatrix(t, reopened, "existing")
	if !reflect.DeepEqual(before, k4IndexHashes(t, filepath.Join(root, "index"))) || !reflect.DeepEqual(sourceBefore, k4IndexHashes(t, filepath.Join(root, "reader.git"))) {
		t.Fatal("K4_REPLAY_MODIFIED_SOURCE_OR_INDEX")
	}
	if e = reopened.Close(); e != nil {
		t.Fatal(e)
	}
	current := filepath.Join(root, "index", "CURRENT.json")
	original, e := os.ReadFile(current)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(current, []byte("{broken"), 0600); e != nil {
		t.Fatal(e)
	}
	broken, e := k4OpenExisting(root, "audit-k4-broken.jsonl")
	if e == nil {
		broken.Close()
		t.Fatal("K4_CORRUPT_INDEX_FALLBACK")
	}
	if e = os.WriteFile(current, original, 0600); e != nil {
		t.Fatal(e)
	}
	restored, e := k4OpenExisting(root, "audit-k4-restored.jsonl")
	if e != nil {
		t.Fatal(e)
	}
	defer restored.Close()
	if got := k4Measure(t, restored, "restored"); !reflect.DeepEqual(fresh, got) {
		t.Fatal("K4_RESTORED_REPLAY_DRIFT")
	}
	k4IdentityMatrix(t, restored, "restored")
	if !reflect.DeepEqual(before, k4IndexHashes(t, filepath.Join(root, "index"))) {
		t.Fatal("K4_RESTORE_CHANGED_INDEX")
	}
	t.Log("K4_RECOVERY corrupt_index_rejected=true trusted_snapshot_restored=true source_unchanged=true")
}
