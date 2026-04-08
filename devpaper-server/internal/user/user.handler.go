package user

import (
	userDto "devpaper/dto/user"
	"devpaper/logger"
	"devpaper/middleware"
	"devpaper/response"
	"errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s}
}

func (h *Handler) SignUp(c *gin.Context) {
	var req userDto.SignUpReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Logger.Error("Failed to bind json", zap.Error(err))
		response.BadRequest(c, err)
		return
	}

	res, err := h.Service.SignUp(c, &req)
	if err != nil {
		logger.Logger.Error("Failed to sign up", zap.Error(err))
		response.BadRequest(c, err)
		return
	}

	response.Created(c, res)
}

func (h *Handler) Login(c *gin.Context) {
	var req userDto.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Logger.Error("Failed to bind json", zap.Error(err))
		response.BadRequest(c, err)
	}

	res, err := h.Service.Login(c, &req)
	if err != nil {
		logger.Logger.Error("Failed to login", zap.Error(err))
		response.BadRequest(c, err)
		return
	}

	response.OK(c, res)
}

func (h *Handler) Me(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err == false {
		response.Unauthorized(c, errors.New("unauthorized2"))
		return
	}

	me, err2 := h.Service.Me(c, &user)
	if err2 != nil {
		return
	}

	response.OK(c, me)
}
