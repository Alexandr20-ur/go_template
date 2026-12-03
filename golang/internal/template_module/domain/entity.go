package domain

import (
	"time"

	"github.com/google/uuid"
)

// Entity — базовая бизнес-сущность (замени Entity на нужное: Client, Order, Car)
type Entity struct {
	ID        uuid.UUID `json:"id"`
	Field1    string    `json:"field1"`           // TODO: замени на реальное поле
	Field2    *string   `json:"field2,omitempty"` // Пример опционального поля (NULL в БД)
	Field3    float64   `json:"field3"`           // TODO: замени на реальное поле
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewEntity — конструктор сущности. Здесь задаются дефолтные значения.
func NewEntity(form *EntityForm) *Entity {
	now := time.Now()
	return &Entity{
		ID:        uuid.New(),
		Field1:    form.Field1,
		Field2:    &form.Field2,
		Field3:    form.Field3,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
