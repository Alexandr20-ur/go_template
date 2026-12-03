package template_module // TODO: замени package на имя твоего модуля (например, `order`)

import (
	"context"
	"ecommerce/internal/template_module/domain" // TODO: поправь путь импорта
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r Repository) Create(ctx context.Context, entity *domain.Entity) error {
	query := `INSERT INTO table_name (id, field1, field2, field3, created_at, updated_at) 
				values ($1, $2, $3, $4, $5, $6)` // TODO: замени table_name и колонки

	_, err := r.pool.Exec(
		ctx,
		query,
		entity.ID,
		entity.Field1,
		entity.Field2,
		entity.Field3,
		entity.CreatedAt,
		entity.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

// TODO: реализовать остальные методы (Update, Delete, GetAll, GetByID)
func (r Repository) Update(ctx context.Context, entity *domain.Entity) error {
	return errors.New("not implemented")
}
