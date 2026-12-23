package transport

import (
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	"testing"
	"time"
)

func TestOfferWindow(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	for delta, want := range map[time.Duration]bool{720 * time.Hour: true, 720*time.Hour + time.Second: false, -time.Second: false} {
		if fresh(now.Add(-delta), now) != want {
			t.Fatal(delta)
		}
	}
	b := &v1.Board{Maker: "Fixture", Family: "Test", Model: "A", Category: "sbc", Host: "false", Lifecycle: "unknown", Profile: "Base", Ai: "Inference", Url: "https://fixture.invalid", Title: "Test", Section: "Table", Retrieved: "2026-12-01T00:00:00Z", Amount: "1", Country: "IN", Currency: "INR", Stock: "in", Seller: "Test", OfferUrl: "https://seller.invalid", Bundle: "board", Observed: now.Format(time.RFC3339)}
	if len(boardIssues(b, now)) != 0 {
		t.Fatal(boardIssues(b, now))
	}
	b.Observed = now.Add(time.Second).Format(time.RFC3339)
	if len(boardIssues(b, now)) != 1 {
		t.Fatal("future observation accepted")
	}
}
