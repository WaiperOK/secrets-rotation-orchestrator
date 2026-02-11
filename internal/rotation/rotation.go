package rotation

import "time"

type Lease struct {
	SecretName   string
	LastRotated  time.Time
	MaxAgeDays   int
	GraceDays    int
	Criticality  int // 1..5
	PublicFacing bool
}

type Decision struct {
	SecretName   string
	Due          bool
	DaysOverdue  int
	UrgencyScore int
}

func Evaluate(now time.Time, l Lease) Decision {
	nextDue := l.LastRotated.AddDate(0, 0, l.MaxAgeDays)
	graceEnd := nextDue.AddDate(0, 0, l.GraceDays)
	daysOverdue := 0
	if now.After(graceEnd) {
		daysOverdue = int(now.Sub(graceEnd).Hours() / 24)
	}
	score := l.Criticality * 15
	if l.PublicFacing {
		score += 20
	}
	if daysOverdue > 0 {
		score += min(daysOverdue, 30)
	}
	return Decision{
		SecretName:   l.SecretName,
		Due:          now.After(nextDue),
		DaysOverdue:  daysOverdue,
		UrgencyScore: min(score, 100),
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
