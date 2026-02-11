package rotation

import (
	"testing"
	"time"
)

func TestEvaluateOverdue(t *testing.T) {
	now := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	l := Lease{
		SecretName:   "s1",
		LastRotated:  now.AddDate(0, 0, -120),
		MaxAgeDays:   60,
		GraceDays:    5,
		Criticality:  5,
		PublicFacing: true,
	}
	d := Evaluate(now, l)
	if !d.Due {
		t.Fatalf("expected due")
	}
	if d.UrgencyScore < 70 {
		t.Fatalf("expected high urgency, got %d", d.UrgencyScore)
	}
}
