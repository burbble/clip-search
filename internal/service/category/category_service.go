package category

import (
	"context"
	"fmt"

	"github.com/burbble/clip-search/internal/domain/entity"
	categoryRepo "github.com/burbble/clip-search/internal/infrastructure/repository/category"
	"github.com/burbble/clip-search/pkg/logger"
)

type categoryService struct {
	categoryRepo categoryRepo.Repository
	logger       logger.Interface
}


func NewCategoryService(
	categoryRepo categoryRepo.Repository,
	logger logger.Interface,
) Service {
	return &categoryService{
		categoryRepo: categoryRepo,
		logger:       logger,
	}
}


func (s *categoryService) GetByID(ctx context.Context, id int) (*entity.Category, error) {
	category, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get category by ID: %w", err)
	}
	return category, nil
}


func (s *categoryService) List(ctx context.Context) ([]*entity.Category, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	return categories, nil
}


func (s *categoryService) Create(ctx context.Context, category *entity.Category) error {
	err := s.categoryRepo.Create(ctx, category)
	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}
	return nil
}


func (s *categoryService) Update(ctx context.Context, category *entity.Category) error {
	err := s.categoryRepo.Update(ctx, category)
	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}
	return nil
}


func (s *categoryService) Delete(ctx context.Context, id int) error {
	err := s.categoryRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}
	return nil
}


func (s *categoryService) GetBySlug(ctx context.Context, slug string) (*entity.Category, error) {
	category, err := s.categoryRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to get category by slug: %w", err)
	}
	return category, nil
}
