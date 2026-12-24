package database

import (
	"context"
	"errors"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	"github.com/jackc/pgx/v5"
)

func (s Store) Discovery(ctx context.Context, params db.DiscoverParams) (string, []db.DiscoverRow, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return "", nil, err
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	if params.IncludeRules {
		if err := q.RankingPlan(ctx); err != nil {
			return "", nil, err
		}
	}
	head, err := q.HeadRelease(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	rows, err := q.Discover(ctx, params)
	return head.String(), rows, err
}
