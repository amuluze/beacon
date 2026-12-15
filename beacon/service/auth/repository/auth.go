// Package repository
// Date: 2024/3/27 16:39
// Author: Amu
// Description:
package repository

import (
	"context"

	"beacon/pkg/errors"
	"beacon/pkg/utils/hash"
	"beacon/service/model"
	"beacon/service/schema"
	"common/database"

	"github.com/google/wire"
	"gorm.io/gorm"
)

var AuthRepoSet = wire.NewSet(NewAuthRepo, wire.Bind(new(IAuthRepository), new(*AuthRepo)))

var _ IAuthRepository = (*AuthRepo)(nil)

type IAuthRepository interface {
	Login(ctx context.Context, args schema.LoginArgs) (model.User, error)
	PassUpdate(ctx context.Context, args schema.PasswordUpdateArgs) error
	UserInfo(ctx context.Context, userID string) (model.User, error)
	MustChangePassword(ctx context.Context, userID string) (bool, error)
}

type AuthRepo struct {
	DB *database.DB
}

func NewAuthRepo(db *database.DB) *AuthRepo {
	return &AuthRepo{DB: db}
}

func (a *AuthRepo) Login(ctx context.Context, args schema.LoginArgs) (model.User, error) {
	var user model.User
	err := a.DB.RunInTransaction(func(tx *gorm.DB) error {
		if err := tx.Where("username = ?", args.Username).Where("status = ?", 1).First(&user).Error; err != nil {
			return errors.New401Error("invalid username or password")
		}
		if err := hash.BcryptVerify(args.Password, user.Password); err != nil {
			return errors.New401Error("invalid username or password")
		}

		return nil
	})
	return user, err
}

func (a *AuthRepo) PassUpdate(ctx context.Context, args schema.PasswordUpdateArgs) error {
	return a.DB.RunInTransaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Where("username = ?", args.Username).First(&user).Error; err != nil {
			return err
		}

		if err := hash.BcryptVerify(args.OldPassword, user.Password); err != nil {
			return errors.New400Error("invalid password")
		}

		hashed, err := hash.BcryptHash(args.NewPassword)
		if err != nil {
			return err
		}

		if err := tx.Model(&model.User{}).Where("username = ?", args.Username).Updates(map[string]any{
			"password":             hashed,
			"must_change_password": false,
			"token_version":        gorm.Expr("token_version + 1"),
		}).Error; err != nil {
			return err
		}
		return nil
	})
}

func (a *AuthRepo) MustChangePassword(ctx context.Context, userID string) (bool, error) {
	var user model.User
	if err := a.DB.WithContext(ctx).Select("must_change_password").Where("id = ?", userID).First(&user).Error; err != nil {
		return false, err
	}
	return user.MustChangePassword, nil
}

func (a *AuthRepo) UserInfo(ctx context.Context, userID string) (model.User, error) {
	var user model.User
	if err := a.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		return user, err
	}
	return user, nil
}
