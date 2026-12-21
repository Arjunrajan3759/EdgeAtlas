package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestStorage(t *testing.T) {
	if os.Getenv("P2_TEST") != "1" {
		t.Skip("run bash scripts/p2")
	}
	c := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cfg, e := pgxpool.ParseConfig("postgres://postgres@pg/p2_test?sslmode=disable")
	must(e)
	pool, e := Open(c, cfg, 2)
	must(e)
	defer pool.Close()
	s := New(pool)
	id := func(label string) ID {
		var v pgtype.UUID
		must(pool.QueryRow(c, "select md5($1::text)::uuid", label).Scan(&v))
		return v.Bytes
	}
	a, b, v := id("owner1"), id("owner2"), id("variant1")
	check := func(query, want string) {
		t.Helper()
		var got string
		must(pool.QueryRow(c, query).Scan(&got))
		if got != want {
			t.Fatalf("%s got %s want %s", query, got, want)
		}
		t.Log(got)
	}
	reject := func(sql, code string) {
		t.Helper()
		_, e := pool.Exec(c, sql)
		var p *pgconn.PgError
		if !errors.As(e, &p) || p.Code != code {
			t.Fatalf("expected %s got %v", code, e)
		}
	}
	t.Log("P2-T02")
	check("select count(distinct variant_id)||'/'||count(distinct seller) from listing cross join offer where variant_id in (md5('variant1')::uuid,md5('variant2')::uuid)", "2/2")
	reject("insert into variant(maker,family_id,edition,part,hardware_rev) select maker,family_id,'another',part,hardware_rev from variant where edition='Edition 1'", "23505")
	reject("insert into profile(revision_id,mode) values(gen_random_uuid(),'orphan')", "23503")
	reject("update memory set capacity_bytes=-1", "23514")
	check("select count(*)::text from variant", "5")
	t.Log("P2-T03")
	check("select string_agg(state||'='||coalesce(capacity_bytes::text,'null'),',' order by path) from memory join fact on fact.id=memory.fact_id", "unknown=null,disputed=null,na=null,known=0,known=8000000000,known=8589934592")
	check("select min(currency||amount::text) from offer", "INR19999.9901")
	check("select count(*)::text from evidence where fact_id=md5('fact2')::uuid", "2")
	t.Log("P2-T04")
	old, e := s.Lookup(c, v)
	must(e)
	params := db.CreateRevisionParams{VariantID: uuid(v), Version: 2, Model: "Updated", Class: "sbc", Reviewer: uuid(a), HostRequired: pgtype.Bool{Valid: true}}
	fault := errors.New("after revision")
	e = s.write(c, func(ctx context.Context, q *db.Queries) error {
		if _, e := q.CreateRevision(ctx, params); e != nil {
			return e
		}
		return fault
	})
	if !errors.Is(e, fault) {
		t.Fatal(e)
	}
	check("select count(*)::text from revision", "5")
	newRev, e := db.New(pool).CreateRevision(c, params)
	must(e)
	next := ID(newRev.Bytes)
	if s.Publish(c, old.Release, a, v, &next, "") == nil {
		t.Fatal("empty audit reason accepted")
	}
	check("select count(*)::text from audit", "0")
	check("select count(*)::text from catalogue_release", "1")
	view, e := s.Lookup(c, v)
	must(e)
	if view != old {
		t.Fatal(view)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() { <-start; results <- s.Publish(c, old.Release, a, v, &next, "fixture") }()
	}
	close(start)
	wins, conflicts := 0, 0
	for range 2 {
		e = <-results
		if e == nil {
			wins++
		} else if errors.Is(e, ErrConflict) {
			conflicts++
		} else {
			t.Fatal(e)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatal(wins, conflicts)
	}
	view, e = s.Lookup(c, v)
	must(e)
	if view.Revision != next || view.Release == old.Release || view.Model != "Updated" {
		t.Fatal(view)
	}
	check("select string_agg(n::text,',') from (select count(*) n from listing group by release_id) x", "5,5")
	check("select count(*)::text from audit", "1")
	t.Log("P2-T05")
	payload := []byte(`{"value": 42}`)
	_, e = s.SaveComparison(c, a, old.Release, "bad", payload, payload, []ID{old.Revision, old.Revision})
	if e == nil {
		t.Fatal("duplicate selection")
	}
	check("select count(*)::text from snapshot", "0")
	snap, e := s.SaveComparison(c, a, old.Release, "saved", payload, payload, []ID{old.Revision, id("rev2")})
	must(e)
	rows, e := s.History(c, b)
	must(e)
	if len(rows) != 0 || !errors.Is(s.Rename(c, b, snap, "leak"), pgx.ErrNoRows) {
		t.Fatal("ownership")
	}
	must(s.Publish(c, view.Release, a, v, nil, "archive"))
	_, e = s.Lookup(c, v)
	if !errors.Is(e, pgx.ErrNoRows) {
		t.Fatal(e)
	}
	rows, e = s.History(c, a)
	must(e)
	if len(rows) != 1 || string(rows[0]) != string(payload) {
		t.Fatal(rows)
	}
	check("select name from snapshot", "saved")
	check("select count(*)::text from selection", "2")
	bookmark := "insert into bookmark(owner_id,variant_id) values(md5('owner1')::uuid,md5('variant1')::uuid)"
	_, e = pool.Exec(c, bookmark)
	must(e)
	reject(bookmark, "23505")
	check("select count(*)::text from bookmark", "1")
	must(s.Queue(c, a, "pdf", "one", []byte{1}, payload))
	if s.Queue(c, a, "pdf", "one", []byte{1}, payload) == nil {
		t.Fatal("duplicate intent")
	}
	check("select count(*)::text from job join outbox on job.id=outbox.job_id", "1")
	t.Log("P2-T06")
	baseline := pool.Stat().AcquiredConns()
	first, e := pool.Acquire(c)
	must(e)
	second, e := pool.Acquire(c)
	must(e)
	defer first.Release()
	defer second.Release()
	ctx, cancel := context.WithTimeout(c, 200*time.Millisecond)
	defer cancel()
	done := make(chan error, 6)
	for range 6 {
		go func() { _, e := s.Lookup(ctx, v); done <- e }()
	}
	for range 6 {
		if e := <-done; !errors.Is(e, context.DeadlineExceeded) {
			t.Fatal(e)
		}
	}
	first.Release()
	second.Release()
	if baseline != 0 || pool.Stat().AcquiredConns() != baseline || pool.Stat().CanceledAcquireCount() < 6 {
		t.Fatal("pool leak")
	}
	t.Log("limit 2, canceled", pool.Stat().CanceledAcquireCount(), "baseline and final", baseline)
}
