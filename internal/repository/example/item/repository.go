package item

import (
	"context"
	"errors"

	"template-service/internal/infrastructure/database/postgres/transaction"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type repository struct {
	qp transaction.QuerierProvider
}

// NewRepository creates the Repository implementation for example.item.
func NewRepository(qp transaction.QuerierProvider) Repository {
	return &repository{qp: qp}
}

func (r *repository) Insert(ctx context.Context, item *NewItem) error {
	if item == nil {
		return nil
	}

	_, err := r.qp.GetQuerier(ctx).Exec(ctx, insertItemQuery,
		item.ID,     // $1
		item.Name,   // $2
		item.Status, // $3
	)
	return err
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*Item, error) {
	var it Item
	err := r.qp.GetQuerier(ctx).QueryRow(ctx, getItemByIDQuery, id).Scan(
		&it.ID,
		&it.Name,
		&it.Status,
		&it.CreatedAt,
		&it.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &it, nil
}

func (r *repository) List(ctx context.Context, params ListParams) ([]*Item, error) {
	rows, err := r.qp.GetQuerier(ctx).Query(ctx, listItemsQuery,
		params.Status, // $1
		params.Limit,  // $2
		params.Offset, // $3
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*Item, 0, params.Limit)
	for rows.Next() {
		var it Item
		if err := rows.Scan(
			&it.ID,
			&it.Name,
			&it.Status,
			&it.CreatedAt,
			&it.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, &it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *repository) Count(ctx context.Context, status string) (int, error) {
	var total int
	if err := r.qp.GetQuerier(ctx).QueryRow(ctx, countItemsQuery, status).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}
