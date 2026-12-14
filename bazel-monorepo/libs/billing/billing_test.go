package billing

import "testing"

func TestCanAddSeat(t *testing.T) {
	if CanAddSeat(Free, 5) {
		t.Fatal("free plan is full at 5 seats")
	}
	if !CanAddSeat(Team, 5) {
		t.Fatal("team plan has room")
	}
}
