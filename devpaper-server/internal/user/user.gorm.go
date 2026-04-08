package user

import (
	"context"
	"devpaper/models"
	"devpaper/repository"

	"gorm.io/gorm"
)

type GormUserRepository struct {
	*repository.GormRepository[models.User]
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &GormUserRepository{
		GormRepository: repository.NewGormRepository[models.User](db),
	}
}

func (r *GormUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	err := r.DB().WithContext(ctx).
		Where("email = ?", email).
		Find(&user).
		Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *GormUserRepository) ExistsByEmail(
	ctx context.Context,
	email string,
) (bool, error) {
	var exists bool

	err := r.DB().
		WithContext(ctx).
		Model(&models.User{}).
		Select("count(*) > 0").
		Where("email = ?", email).
		Scan(&exists).
		Error

	if err != nil {
		return false, err
	}

	return exists, nil
}
