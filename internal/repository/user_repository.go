package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
	commonErr "github.com/valenrio66/try-grpc/internal/common/errors"
	"github.com/valenrio66/try-grpc/internal/model"
)

type UserRepository interface {
	GetByID(ctx context.Context, id string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
}

type userRepositoryImpl struct {
	db *bun.DB
}

func NewUserRepository(db *bun.DB) UserRepository {
	return &userRepositoryImpl{db: db}
}

func (r *userRepositoryImpl) GetByID(ctx context.Context, id string) (*model.User, error) {
	user := new(model.User)

	err := r.db.NewSelect().
		Model(user).
		Where("id = ?", id).
		Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, commonErr.ErrNotFound
		}
		return nil, err
	}

	return user, nil
}

func (r *userRepositoryImpl) Create(ctx context.Context, user *model.User) error {
	_, err := r.db.NewInsert().
		Model(user).
		Returning("id, role, created_at, updated_at").
		Exec(ctx)

	if err != nil {
		if pgErr, ok := errors.AsType[pgdriver.Error](err); ok {
			if pgErr.IntegrityViolation() {
				return commonErr.ErrDuplicateEmail
			}
		}
		return err
	}

	return nil
}

func (r *userRepositoryImpl) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	user := new(model.User)

	err := r.db.NewSelect().
		Model(user).
		Where("email = ?", email).
		Scan(ctx)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, commonErr.ErrNotFound
		}
		return nil, err
	}

	return user, nil
}
