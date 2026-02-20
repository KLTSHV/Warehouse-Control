package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"warehousecontrol/internal/domain"
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withTx(ctx context.Context, actor string, fn func(*sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// setting должен быть в той же транзакции, где сработает триггер
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.actor', $1, true)`, actor); err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repo) CreateItem(ctx context.Context, actor string, it domain.Item) (domain.Item, error) {
	var out domain.Item
	err := r.withTx(ctx, actor, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
INSERT INTO items(sku, name, quantity, location, price_rubles)
VALUES ($1,$2,$3,$4,$5)
RETURNING id, sku, name, quantity, location, price_rubles, created_at, updated_at
`, it.SKU, it.Name, it.Quantity, it.Location, it.PriceCents).Scan(
			&out.ID, &out.SKU, &out.Name, &out.Quantity, &out.Location, &out.PriceCents, &out.CreatedAt, &out.UpdatedAt,
		)
	})
	return out, err
}

func (r *Repo) ListItems(ctx context.Context) ([]domain.Item, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, sku, name, quantity, location, price_rubles, created_at, updated_at
FROM items
ORDER BY created_at DESC
LIMIT 500
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Item
	for rows.Next() {
		var it domain.Item
		if err := rows.Scan(&it.ID, &it.SKU, &it.Name, &it.Quantity, &it.Location, &it.PriceCents, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (r *Repo) UpdateItem(ctx context.Context, actor, id string, it domain.Item) (domain.Item, error) {
	var out domain.Item
	err := r.withTx(ctx, actor, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `
UPDATE items
SET sku=$2, name=$3, quantity=$4, location=$5, price_rubles=$6, updated_at=now()
WHERE id=$1
RETURNING id, sku, name, quantity, location, price_rubles, created_at, updated_at
`, id, it.SKU, it.Name, it.Quantity, it.Location, it.PriceCents).Scan(
			&out.ID, &out.SKU, &out.Name, &out.Quantity, &out.Location, &out.PriceCents, &out.CreatedAt, &out.UpdatedAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	})
	return out, err
}

func (r *Repo) DeleteItem(ctx context.Context, actor, id string) error {
	return r.withTx(ctx, actor, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM items WHERE id=$1`, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}

type HistoryFilter struct {
	From   string
	To     string
	Actor  string
	Action string
	Limit  int
}

func (r *Repo) ItemHistory(ctx context.Context, itemID string, f HistoryFilter) ([]domain.HistoryRow, error) {
	q := `
SELECT id, item_id, action, changed_at, changed_by, old_data, new_data
FROM item_history
WHERE item_id = $1
`
	args := []any{itemID}
	i := 2

	if f.From != "" {
		q += " AND changed_at >= $" + itoa(i)
		args = append(args, f.From)
		i++
	}
	if f.To != "" {
		q += " AND changed_at <= $" + itoa(i)
		args = append(args, f.To)
		i++
	}
	if f.Actor != "" {
		q += " AND changed_by = $" + itoa(i)
		args = append(args, f.Actor)
		i++
	}
	if f.Action != "" {
		q += " AND action = $" + itoa(i)
		args = append(args, f.Action)
		i++
	}

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q += " ORDER BY changed_at DESC LIMIT $" + itoa(i)
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.HistoryRow
	for rows.Next() {
		var hr domain.HistoryRow
		var oldJ, newJ []byte
		if err := rows.Scan(&hr.ID, &hr.ItemID, &hr.Action, &hr.ChangedAt, &hr.ChangedBy, &oldJ, &newJ); err != nil {
			return nil, err
		}
		if len(oldJ) > 0 {
			var v any
			_ = json.Unmarshal(oldJ, &v)
			hr.OldData = v
		}
		if len(newJ) > 0 {
			var v any
			_ = json.Unmarshal(newJ, &v)
			hr.NewData = v
		}
		out = append(out, hr)
	}
	return out, rows.Err()
}

func itoa(n int) string {
	// микропомощник без strconv, чтобы файл был компактнее
	if n == 0 {
		return "0"
	}
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	var b [16]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return sign + string(b[i:])
}
