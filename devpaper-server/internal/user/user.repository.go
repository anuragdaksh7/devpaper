package user

import (
	"context"
	"devpaper/models"
	"devpaper/repository"
)

type UserRepository interface {
	repository.Repository[models.User]

	FindByEmail(ctx context.Context, email string) (*models.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}
