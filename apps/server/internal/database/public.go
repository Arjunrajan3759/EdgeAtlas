package database

import (
	"context"
	"time"

	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	"github.com/jackc/pgx/v5"
)

type PublicProduct struct {
	Product
	Memory           []*uint64
	Currency, Amount string
	Observed         time.Time
}

// Read the release, revision, capacities and offer under one statement snapshot.
func (s Store) PublicVariant(ctx context.Context, id ID) (PublicProduct, error) {
	rows, err := db.New(s.pool).PublicVariant(ctx, uuid(id))
	if err != nil {
		return PublicProduct{}, err
	}
	if len(rows) == 0 {
		return PublicProduct{}, pgx.ErrNoRows
	}
	r := rows[0]
	result := PublicProduct{Product: Product{r.ReleaseID.Bytes, r.VariantID.Bytes, r.RevisionID.Bytes, r.Model}, Currency: r.Currency, Amount: r.Amount, Observed: r.Observed.Time}
	for _, row := range rows {
		if !row.MemoryID.Valid {
			continue
		}
		var value *uint64
		if row.CapacityBytes.Valid {
			n := uint64(row.CapacityBytes.Int64)
			value = &n
		}
		result.Memory = append(result.Memory, value)
	}
	return result, nil
}
