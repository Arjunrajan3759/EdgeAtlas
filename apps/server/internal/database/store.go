package database

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ID [16]byte

func uuid(id ID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

var ErrConflict = errors.New("stale catalogue release")

type Store struct{ pool *pgxpool.Pool }

func New(p *pgxpool.Pool) Store { return Store{p} }
func Open(ctx context.Context, cfg *pgxpool.Config, limit int32) (*pgxpool.Pool, error) {
	if limit < 1 || limit > 64 {
		return nil, errors.New("invalid pool limit")
	}
	cfg.MaxConns = limit
	cfg.ConnConfig.ConnectTimeout = 3 * time.Second
	return pgxpool.NewWithConfig(ctx, cfg)
}
func (s Store) write(ctx context.Context, fn func(context.Context, *db.Queries) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(ctx, db.New(tx)) })
}

type Product struct {
	Release, Variant, Revision ID
	Model                      string
}

func (s Store) Lookup(ctx context.Context, id ID) (Product, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	r, e := db.New(s.pool).Lookup(ctx, uuid(id))
	return Product{r.ReleaseID.Bytes, r.VariantID.Bytes, r.RevisionID.Bytes, r.Model}, e
}

// Publish links a previously reviewed revision. A nil revision archives the
// listing in the next release. Historical releases are never rewritten.
func (s Store) Publish(ctx context.Context, expected, actor, variant ID, revision *ID, reason string) error {
	return s.write(ctx, func(c context.Context, q *db.Queries) error {
		next, e := q.CreateRelease(c, uuid(actor))
		if e != nil {
			return e
		}
		rows, e := q.Advance(c, db.AdvanceParams{Expected: uuid(expected), NextID: next})
		if e != nil {
			return e
		}
		if rows != 1 {
			return ErrConflict
		}
		if e = q.CarryForward(c, db.CarryForwardParams{NextID: next, PriorID: uuid(expected), Changed: uuid(variant)}); e != nil {
			return e
		}
		action := "archive"
		if revision != nil {
			action = "publish"
			_, e = q.Publish(c, db.PublishParams{ID: uuid(*revision), VariantID: uuid(variant)})
			if e != nil {
				return e
			}
			if e = q.ListRevision(c, db.ListRevisionParams{ReleaseID: next, VariantID: uuid(variant), RevisionID: uuid(*revision)}); e != nil {
				return e
			}
		}
		changes, e := json.Marshal(map[string]string{"from": uuid(expected).String(), "to": next.String()})
		if e != nil {
			return e
		}
		return q.RecordAudit(c, db.RecordAuditParams{Actor: uuid(actor), Action: action, TargetID: uuid(variant), Reason: reason, Changes: changes})
	})
}
func (s Store) SaveComparison(ctx context.Context, owner, release ID, name string, inputs, display []byte, items []ID) (ID, error) {
	var id ID
	if len(items) < 2 || len(items) > 4 {
		return id, errors.New("invalid comparison size")
	}
	err := s.write(ctx, func(c context.Context, q *db.Queries) error {
		r, e := q.Save(c, db.SaveParams{OwnerID: uuid(owner), ReleaseID: uuid(release), Name: name, Inputs: inputs, Display: display})
		if e != nil {
			return e
		}
		for i, v := range items {
			if e = q.SelectItem(c, db.SelectItemParams{SnapshotID: r, ReleaseID: uuid(release), RevisionID: uuid(v), Position: int32(i + 1)}); e != nil {
				return e
			}
		}
		id = r.Bytes
		return nil
	})
	if err != nil {
		return ID{}, err
	}
	return id, nil
}
func (s Store) History(ctx context.Context, owner ID) ([][]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, e := db.New(s.pool).History(ctx, db.HistoryParams{OwnerID: uuid(owner), Limit: 100})
	if e != nil {
		return nil, e
	}
	out := make([][]byte, len(rows))
	for i, row := range rows {
		out[i] = row.Display
	}
	return out, nil
}
func (s Store) Rename(ctx context.Context, owner, id ID, name string) error {
	return s.write(ctx, func(c context.Context, q *db.Queries) error {
		n, e := q.Rename(c, db.RenameParams{OwnerID: uuid(owner), ID: uuid(id), Name: name})
		if e != nil {
			return e
		}
		if n == 0 {
			return pgx.ErrNoRows
		}
		return nil
	})
}
func (s Store) Queue(ctx context.Context, owner ID, action, key string, digest, payload []byte) error {
	return s.write(ctx, func(c context.Context, q *db.Queries) error {
		id, e := q.Enqueue(c, db.EnqueueParams{OwnerID: uuid(owner), Action: action, OperationKey: key, RequestDigest: digest, Payload: payload})
		if e != nil {
			return e
		}
		return q.Dispatch(c, id)
	})
}
