package domain

// EntityForm — DTO для входящего запроса (создание/обновление).
// Валидация должна происходить здесь или на уровне хендлера.
type EntityForm struct {
	Field1 string  `json:"field1"` // TODO: добавь тэги валидации, например `validate:"required"`
	Field2 string  `json:"field2"`
	Field3 float64 `json:"field3"`
}
