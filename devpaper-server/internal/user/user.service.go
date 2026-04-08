package user

import (
	"context"
	"devpaper/config"
	userDto "devpaper/dto/user"
	"devpaper/logger"
	"devpaper/models"
	"errors"
	"log"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type service struct {
	timeout time.Duration
	repo    UserRepository
}

func NewService(repo UserRepository) Service {
	return &service{
		time.Duration(20) * time.Second,
		repo,
	}
}

func isValidEmail(email string) bool {
	var emailRegex = regexp.MustCompile(
		`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`,
	)

	return emailRegex.MatchString(email)
}

func isValidPassword(password string) bool {
	if len(password) < 8 || len(password) > 15 {
		return false
	}
	return true
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func comparePasswords(hashedPassword string, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}

func validateEmailPassword(email string, password string) bool {
	return isValidEmail(email) && isValidPassword(password)
}

func (s *service) SignUp(c context.Context, req *userDto.SignUpReq) (*userDto.SignUpRes, error) {
	if req.Name == "" || req.Email == "" || req.Password == "" {
		logger.Logger.Error("Invalid params")
		return nil, errors.New("invalid params")
	}

	if !validateEmailPassword(req.Email, req.Password) {
		logger.Logger.Error("Invalid params (email or password)")
		return nil, errors.New("invalid params")
	}

	var userExists, err = s.repo.ExistsByEmail(c, req.Email)
	if err != nil {
		logger.Logger.Error("Error checking if email exists", zap.Error(err))
		return nil, err
	}
	if userExists {
		logger.Logger.Error("Email already exists", zap.String("email", req.Email))
		return nil, errors.New("email already exists")
	}

	hashedPass, err := hashPassword(req.Password)
	if err != nil {
		logger.Logger.Error("Error hashing password", zap.Error(err))
		return nil, err
	}

	var user = &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPass,
		Role:     "user",
	}

	err = s.repo.Create(c, user)
	if err != nil {
		return nil, err
	}

	var res = &userDto.SignUpRes{
		ID: user.ID,
	}
	return res, nil
}

func (s *service) Login(c context.Context, req *userDto.LoginReq) (*userDto.LoginRes, error) {
	if req.Email == "" || req.Password == "" {
		logger.Logger.Error("Invalid params")
		return nil, errors.New("invalid params")
	}

	_config, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal(err)
	}

	if !validateEmailPassword(req.Email, req.Password) {
		logger.Logger.Error("Invalid params (email or password)")
		return nil, errors.New("invalid params")
	}

	emailUser, err := s.repo.FindByEmail(c, req.Email)
	if err != nil {
		logger.Logger.Error("Error checking if email exists", zap.Error(err))
		return nil, err
	}
	if emailUser == nil {
		logger.Logger.Error("Email does not exist", zap.String("email", req.Email))
		return nil, errors.New("email does not exist")
	}

	if !comparePasswords(emailUser.Password, req.Password) {
		logger.Logger.Error("Invalid params (email or password)")
		return nil, errors.New("invalid params")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    emailUser.ID,
		"email": emailUser.Email,
		"exp":   time.Now().Add(time.Hour * 24 * 30).Unix(),
	})

	tokenString, err := token.SignedString([]byte(_config.JwtSecret))
	if err != nil {
		logger.Logger.Error("Error signing token", zap.Error(err))
		return nil, err
	}

	res := &userDto.LoginRes{
		Token:          tokenString,
		ID:             emailUser.ID,
		Name:           emailUser.Name,
		Email:          emailUser.Email,
		Role:           emailUser.Role,
		ProfilePicture: emailUser.ProfilePicture,
	}
	return res, nil
}

func (s *service) Me(c context.Context, user *models.User) (*userDto.GetMeRes, error) {
	user, err := s.repo.FindByID(c, user.ID)
	if err != nil {
		logger.Logger.Error("Error getting user", zap.Error(err))
		return nil, err
	}

	var userRes = &userDto.GetMeRes{
		ID:             user.ID,
		Name:           user.Name,
		Email:          user.Email,
		Role:           user.Role,
		ProfilePicture: user.ProfilePicture,
	}
	return userRes, nil
}
