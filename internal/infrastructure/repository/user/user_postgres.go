package user

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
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


func (r *postgresRepository) Create(ctx context.Context, user *entity.User) error {
	query := r.pg.Builder.Insert("users").
		Columns(
			"id", "email", "password_hash", "username", "full_name",
			"role", "created_at", "updated_at",
		).
		Values(
			user.ID, user.Email, user.PasswordHash, user.Username, user.FullName,
			user.Role, user.CreatedAt, user.UpdatedAt,
		)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, sql, args...)
	if err != nil {
		
		if isUniqueViolation(err, "users_email_key") {
			return domainErrors.NewConflictError("email already exists")
		}
		if isUniqueViolation(err, "users_username_key") {
			return domainErrors.NewConflictError("username already exists")
		}
		return err
	}

	return nil
}


func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	query := r.pg.Builder.Select(
		"id", "email", "password_hash", "username", "full_name",
		"role", "created_at", "updated_at",
	).
		From("users").
		Where(squirrel.Eq{"id": id})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	user := &entity.User{}
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Username, &user.FullName,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}


func (r *postgresRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := r.pg.Builder.Select(
		"id", "email", "password_hash", "username", "full_name",
		"role", "created_at", "updated_at",
	).
		From("users").
		Where(squirrel.Eq{"email": email})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	user := &entity.User{}
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Username, &user.FullName,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}


func (r *postgresRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := r.pg.Builder.Select(
		"id", "email", "password_hash", "username", "full_name",
		"role", "created_at", "updated_at",
	).
		From("users").
		Where(squirrel.Eq{"username": username})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	user := &entity.User{}
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Username, &user.FullName,
		&user.Role, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.ErrUserNotFound
		}
		return nil, err
	}

	return user, nil
}


func (r *postgresRepository) Delete(ctx context.Context, userID uuid.UUID) error {
	query := r.pg.Builder.Delete("users").Where(squirrel.Eq{"id": userID})

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	result, err := r.pg.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return domainErrors.ErrUserNotFound
	}

	return nil
}


func (r *postgresRepository) List(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	query := r.pg.Builder.Select(
		"id", "email", "password_hash", "username", "full_name",
		"role", "created_at", "updated_at",
	).
		From("users").
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset))

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pg.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		user := &entity.User{}
		err := rows.Scan(
			&user.ID, &user.Email, &user.PasswordHash, &user.Username, &user.FullName,
			&user.Role, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}


func (r *postgresRepository) Count(ctx context.Context) (int64, error) {
	query := r.pg.Builder.Select("COUNT(*)").From("users")

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}


func (r *postgresRepository) CountByRole(ctx context.Context, role entity.UserRole) (int64, error) {
	query := r.pg.Builder.Select("COUNT(*)").From("users").Where(squirrel.Eq{"role": role})

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}


func (r *postgresRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	query := r.pg.Builder.Select("1").From("users").Where(squirrel.Eq{"email": email}).Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return false, err
	}

	var exists int
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(&exists)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}


func (r *postgresRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	query := r.pg.Builder.Select("1").From("users").Where(squirrel.Eq{"username": username}).Limit(1)

	sql, args, err := query.ToSql()
	if err != nil {
		return false, err
	}

	var exists int
	err = r.pg.Pool.QueryRow(ctx, sql, args...).Scan(&exists)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}


func isUniqueViolation(err error, constraint string) bool {
	
	
	return err != nil &&
		(err.Error() == "duplicate key value violates unique constraint \""+constraint+"\"" ||
			err.Error() == "UNIQUE constraint failed: "+constraint)
}
