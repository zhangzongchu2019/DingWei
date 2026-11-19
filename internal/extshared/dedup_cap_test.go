package extshared

import "testing"

func TestMaxLiveTokensPerSeatConstantPin(t *testing.T) {
	if MaxLiveTokensPerSeat != 4 {
		t.Fatalf("MaxLiveTokensPerSeat=%d want 4 (leader 2026-11-19T14:49:11Z ruling; must not be env/config driven)", MaxLiveTokensPerSeat)
	}
}
