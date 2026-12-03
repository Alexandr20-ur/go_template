package template_module

import (
	"ecommerce/internal/transport"
)

type Module struct {
	handler *Handler
}

func NewModule(handler *Handler) *Module {
	return &Module{
		handler: handler,
	}
}

// RegisterRoutes — регистрация защищенных маршрутов (требуют авторизации).
func (m *Module) RegisterRoutes(router transport.Router) {
	router.HandleFunc("POST /entities", m.handler.CreateHandler) // TODO: замени /entities
	router.HandleFunc("PUT /entities/{id}", m.handler.UpdateHandler)
	router.HandleFunc("DELETE /entities/{id}", m.handler.DeleteHandler)
	router.HandleFunc("GET /entities", m.handler.GetAllHandler)
	router.HandleFunc("GET /entities/{id}", m.handler.ShowHandler)
}

// RegisterPublicRoutes — регистрация публичных маршрутов (без авторизации).
func (m *Module) RegisterPublicRoutes(router transport.Router) {
	// Например: router.HandleFunc("GET /entities/public", m.handler.PublicHandler)
}
