package category

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/burbble/clip-search/internal/domain/entity"
	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	"github.com/burbble/clip-search/pkg/postgres"
)

type postgresRepository struct {
	pg *postgres.Postgres
}


func NewPostgresRepository(pg *postgres.Postgres) Repository {
	return &postgresRepository{
		pg: pg,
	}
}


func (r *postgresRepository) GetByID(ctx context.Context, id int) (*entity.Category, error) {
	query := `
		SELECT id, name, slug, description, created_at, updated_at
		FROM categories
		WHERE id = $1`

	row := r.pg.Pool.QueryRow(ctx, query, id)

	category := &entity.Category{}
	err := row.Scan(
		&category.ID, &category.Name, &category.Slug, &category.Description,
		&category.CreatedAt, &category.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.NewNotFoundError("category", fmt.Sprintf("%d", id))
		}
		return nil, fmt.Errorf("failed to get category by ID: %w", err)
	}

	return category, nil
}


func (r *postgresRepository) List(ctx context.Context) ([]*entity.Category, error) {
	query := `
		SELECT id, name, slug, description, created_at, updated_at
		FROM categories
		ORDER BY name ASC`

	rows, err := r.pg.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}
	defer rows.Close()

	var categories []*entity.Category
	for rows.Next() {
		category := &entity.Category{}
		err := rows.Scan(
			&category.ID, &category.Name, &category.Slug, &category.Description,
			&category.CreatedAt, &category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating categories: %w", err)
	}

	return categories, nil
}


func (r *postgresRepository) Create(ctx context.Context, category *entity.Category) error {
	query := `
		INSERT INTO categories (name, slug, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err := r.pg.Pool.QueryRow(ctx, query,
		category.Name, category.Slug, category.Description,
		category.CreatedAt, category.UpdatedAt).Scan(&category.ID)
	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}

	return nil
}


func (r *postgresRepository) Update(ctx context.Context, category *entity.Category) error {
	query := `
		UPDATE categories
		SET name = $1, slug = $2, description = $3, updated_at = $4
		WHERE id = $6`

	_, err := r.pg.Pool.Exec(ctx, query,
		category.Name, category.Slug, category.Description,
		category.UpdatedAt, category.ID)
	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}

	return nil
}


func (r *postgresRepository) Delete(ctx context.Context, id int) error {
	query := `
		DELETE FROM categories
		WHERE id = $1`

	_, err := r.pg.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	return nil
}


func (r *postgresRepository) GetBySlug(ctx context.Context, slug string) (*entity.Category, error) {
	query := `
		SELECT id, name, slug, description, created_at, updated_at
		FROM categories
		WHERE slug = $1`

	row := r.pg.Pool.QueryRow(ctx, query, slug)

	category := &entity.Category{}
	err := row.Scan(
		&category.ID, &category.Name, &category.Slug, &category.Description,
		&category.CreatedAt, &category.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.NewNotFoundError("category", slug)
		}
		return nil, fmt.Errorf("failed to get category by slug: %w", err)
	}

	return category, nil
}
