package defaultrules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/zhangzongchu2019/dingwei/internal/repo"
)

func TestReportForgetReleasesTransportAdmissionBudget(t *testing.T) {
	a, e := repo.NewAccessCtx("tenant-test", "peer")
	if e != nil {
		t.Fatal(e)
	}
	s := NewService(nil)
	binding := "authenticated-binding"
	key := reportKey{a.Org(), a.Principal(), strings.Repeat("c", 16), binding}
	attempt := key
	attempt.instance = ""
	s.reports[key] = Observation{}
	s.attempts[attempt] = time.Now()
	s.validators[key] = func(context.Context) error { return nil }
	s.Forget(a, binding)
	if len(s.reports) != 0 || len(s.validators) != 0 || len(s.attempts) != 0 {
		t.Fatal("DRD_FORGET_BUDGET: disconnected binding retained admission or observation state")
	}
}

func TestReportValidationCannotOverrunObservationCapacity(t *testing.T) {
	st, admin := pgStore(t)
	peer := seedPeer(t, st, admin)
	now := time.Now()
	calls := 0
	r, e := NewResolver(st, "https://fixture.invalid", admin.Org(), nil)
	if e != nil {
		t.Fatal(e)
	}
	s := NewService(r)
	r.Now = func() time.Time {
		calls++
		if calls == 2 {
			// Accept has reserved its transport budget. Other validated writers fill
			// the observation capacity before this request's own validation completes.
			s.mu.Lock()
			for i := 0; i < 4096; i++ {
				s.reports[reportKey{admin.Org(), fmt.Sprintf("peer-%d", i), "existing", "other"}] = Observation{ReceivedAt: now}
			}
			s.mu.Unlock()
		}
		return now
	}
	report := Report{ClientInstance: strings.Repeat("c", 16), HelperBoot: strings.Repeat("b", 16), CLIGeneration: "1", State: "blocked", Confidence: "none", Reason: "awaiting_rules"}
	raw, _ := json.Marshal(report)
	_, e = s.Accept(context.Background(), peer, "inflight-binding", "helper", raw)
	if !errors.Is(e, ErrUnavailable) || len(s.reports) > 4096 {
		t.Fatalf("DRD_REPORT_CAPACITY: validation raced with bounded observations: count=%d error=%v", len(s.reports), e)
	}
}
