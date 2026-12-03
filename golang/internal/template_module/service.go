package template_module // TODO: замени package на имя твоего модуля

import (
	"context"
	"ecommerce/internal/template_module/domain" // TODO: поправь путь импорта
	"ecommerce/pkg/log"
)

// service — приватная реализация интерфейса.
type Service struct {
	repository *Repository
	logger     *log.Logger
}

func NewService(repository *Repository, logger *log.Logger) *Service {
	return &Service{
		repository: repository,
		logger:     logger,
	}
}

func (s *Service) Create(ctx context.Context, form *domain.EntityForm) error {
	entity := domain.NewEntity(form)
	err := s.repository.Create(ctx, entity)
	if err != nil {
		s.logger.Error("failed to create entity") // TODO: добавь контекст к логу
		return err
	}
	return nil
}
