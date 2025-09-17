package category

import (
	"context"

	"github.com/burbble/clip-search/internal/domain/entity"
)


type Repository interface {
	GetByID(ctx context.Context, id int) (*entity.Category, error)
	List(ctx context.Context) ([]*entity.Category, error)
	Create(ctx context.Context, category *entity.Category) error
	Update(ctx context.Context, category *entity.Category) error
	Delete(ctx context.Context, id int) error
	GetBySlug(ctx context.Context, slug string) (*entity.Category, error)
}
