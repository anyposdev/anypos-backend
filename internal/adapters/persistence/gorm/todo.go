package gorm

import (
	"context"

	"github.com/anyposdev/anypos-backend/internal/adapters/persistence/model"
	"github.com/anyposdev/anypos-backend/internal/domain"
	"github.com/anyposdev/anypos-backend/internal/ports/driven"
	"github.com/anyposdev/anypos-backend/pkg/errors"

	"gorm.io/gorm"
)

type todoRepository struct {
	db *gorm.DB
}

func NewTodoRepository(db *gorm.DB) driven.TodoRepository {
	return &todoRepository{db: db}
}

func (r *todoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	m := &model.Todo{
		Title:       todo.Title,
		Description: todo.Description,
		Completed:   todo.Completed,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	todo.ID = m.ID.String()
	todo.CreatedAt = m.CreatedAt
	todo.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *todoRepository) GetByID(ctx context.Context, id string) (*domain.Todo, error) {
	var m model.Todo
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrNotFound
		}
		return nil, err
	}
	return modelToDomain(m), nil
}

func (r *todoRepository) List(ctx context.Context) ([]domain.Todo, error) {
	var models []model.Todo
	if err := r.db.WithContext(ctx).Find(&models).Error; err != nil {
		return nil, err
	}

	todos := make([]domain.Todo, len(models))
	for i, m := range models {
		todos[i] = *modelToDomain(m)
	}
	return todos, nil
}

func (r *todoRepository) Update(ctx context.Context, todo *domain.Todo) error {
	var m model.Todo
	if err := r.db.WithContext(ctx).First(&m, "id = ?", todo.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.ErrNotFound
		}
		return err
	}

	m.Title = todo.Title
	m.Description = todo.Description
	m.Completed = todo.Completed

	if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
		return err
	}

	todo.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *todoRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&model.Todo{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.ErrNotFound
	}
	return nil
}

func modelToDomain(m model.Todo) *domain.Todo {
	return &domain.Todo{
		ID:          m.ID.String(),
		Title:       m.Title,
		Description: m.Description,
		Completed:   m.Completed,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
