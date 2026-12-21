package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/database"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	rpc "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1/edgeatlasv1connect"
)

const fixtureID = "b139ac7f-ac97-920b-692f-8c70f5ab8753"

type faulty struct{}

func (faulty) PublicVariant(context.Context, database.ID) (database.PublicProduct, error) {
	panic("P3_CANARY")
}

func TestRedactedRecovery(t *testing.T) {
	var logs bytes.Buffer
	r := chi.NewRouter()
	Mount(r, faulty{}, func(context.Context) bool { return true }, slog.New(slog.NewJSONHandler(&logs, nil)))
	ts := httptest.NewServer(r)
	defer ts.Close()
	cl := rpc.NewCatalogueServiceClient(ts.Client(), ts.URL)
	for _, tc := range []struct {
		id   string
		code connect.Code
	}{{fixtureID, connect.CodeInternal}, {"P3_CANARY", connect.CodeInvalidArgument}, {strings.Repeat("x", 70000), connect.CodeResourceExhausted}} {
		_, e := cl.GetVariant(context.Background(), connect.NewRequest(&v1.GetVariantRequest{Id: tc.id}))
		if connect.CodeOf(e) != tc.code || strings.Contains(e.Error(), "CANARY") {
			t.Fatalf("wrong response: %v", e)
		}
	}
	if strings.Contains(logs.String(), "CANARY") {
		t.Fatal("private marker in logs")
	}
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) < 2 {
		t.Fatal("missing logs")
	}
	for _, line := range lines {
		var row map[string]any
		if json.Unmarshal([]byte(line), &row) != nil || row["request_id"] == nil || row["duration_us"] == nil || row["outcome"] == nil {
			t.Fatal("missing diagnostic")
		}
		t.Log(line)
	}
}

func TestCancelBlockedRead(t *testing.T) {
	if os.Getenv("P2_TEST") != "1" {
		t.Skip("requires isolated P2 databases")
	}
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	cfg, e := pgxpool.ParseConfig("postgres://postgres@pg/p2_clean?sslmode=disable")
	if e != nil {
		t.Fatal(e)
	}
	pool, e := database.Open(ctx, cfg, 2)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	tx, e := pool.Begin(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback(context.Background())
	if _, e = tx.Exec(ctx, "LOCK TABLE listing IN ACCESS EXCLUSIVE MODE"); e != nil {
		t.Fatal(e)
	}
	r := chi.NewRouter()
	Mount(r, database.New(pool), func(context.Context) bool { return true }, slog.Default())
	ts := httptest.NewServer(r)
	defer ts.Close()
	cl := rpc.NewCatalogueServiceClient(ts.Client(), ts.URL)
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, e := cl.GetVariant(request, connect.NewRequest(&v1.GetVariantRequest{Id: fixtureID}))
		done <- e
	}()
	for {
		var waiting bool
		e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_locks WHERE NOT granted AND relation='listing'::regclass)").Scan(&waiting)
		if e != nil {
			t.Fatal(e)
		}
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	started := time.Now()
	cancel()
	e = <-done
	if !errors.Is(e, context.Canceled) && connect.CodeOf(e) != connect.CodeCanceled {
		t.Fatal(e)
	}
	for pool.Stat().AcquiredConns() != 1 && time.Since(started) < 3*time.Second {
		time.Sleep(time.Millisecond)
	}
	if pool.Stat().AcquiredConns() != 1 || time.Since(started) >= 3*time.Second {
		t.Fatal("blocked connection retained")
	}
	t.Log("blocked lookup released after", time.Since(started))
}
