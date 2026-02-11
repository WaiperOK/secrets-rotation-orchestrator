package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/WaiperOK/secrets-rotation-orchestrator/internal/rotation"
)

func main() {
	now := time.Now().UTC()
	lease := rotation.Lease{
		SecretName:   "payments/prod/db-password",
		LastRotated:  now.AddDate(0, 0, -95),
		MaxAgeDays:   60,
		GraceDays:    7,
		Criticality:  5,
		PublicFacing: true,
	}
	decision := rotation.Evaluate(now, lease)
	b, _ := json.MarshalIndent(decision, "", "  ")
	fmt.Println(string(b))
}
