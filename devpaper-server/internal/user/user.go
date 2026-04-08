package user

import (
	"context"
	userDto "devpaper/dto/user"
	"devpaper/models"
)

type Service interface {
	SignUp(c context.Context, req *userDto.SignUpReq) (*userDto.SignUpRes, error)
	Login(c context.Context, req *userDto.LoginReq) (*userDto.LoginRes, error)
	Me(c context.Context, user *models.User) (*userDto.GetMeRes, error)
}
