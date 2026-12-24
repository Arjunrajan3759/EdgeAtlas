package transport

import (
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	"testing"
)

func TestDefaultRequest(t *testing.T) {
	r := requirements(&v1.EvaluateRequest{Version: 1})
	if !r.Valid() || r.Weights != [5]float64{30, 25, 20, 15, 10} || r.Country != "IN" || r.Currency != "INR" || r.Size != 20 {
		t.Fatal(r)
	}
}
