package todo

import (
	"context"
	"time"

	"github.com/anyposdev/anypos-backend/internal/domain"
	"github.com/anyposdev/anypos-backend/internal/ports/driven"
)

type Service struct {
	todoRepo driven.TodoRepository
}

func NewService(todoRepo driven.TodoRepository) *Service {
	return &Service{
		todoRepo: todoRepo,
	}
}

func (s *Service) Create(ctx context.Context, todo *domain.Todo) error {
	todo.CreatedAt = time.Now()
	todo.UpdatedAt = time.Now()

	if err := s.todoRepo.Create(ctx, todo); err != nil {
		return err
	}

	return nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*domain.Todo, error) {
	todo, err := s.todoRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *Service) List(ctx context.Context) ([]domain.Todo, error) {
	return s.todoRepo.List(ctx)
}

func (s *Service) Update(ctx context.Context, todo *domain.Todo) error {
	_, err := s.todoRepo.GetByID(ctx, todo.ID)
	if err != nil {
		return err
	}

	todo.UpdatedAt = time.Now()

	if err := s.todoRepo.Update(ctx, todo); err != nil {
		return err
	}

	return nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	_, err := s.todoRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.todoRepo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}
