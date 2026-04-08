package router

import (
	"devpaper/internal/user"
	"devpaper/middleware"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var r *gin.Engine

func InitRouter(
	userHandler *user.Handler,
) {
	r = gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return origin == "http://localhost:5173" ||
				origin == "https://www.briefiq.in" ||
				origin == "https://briefiq.in"
		},

		AllowMethods: []string{
			"GET",
			"OPTIONS",
			"POST",
			"PATCH",
			"DELETE",
			"PUT",
		},

		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"Range",
		},

		ExposeHeaders: []string{
			"Content-Length",
			"Content-Range",
			"Accept-Ranges",
		},

		AllowCredentials: false,
	}))

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Welcome to meet transcriber API")
	})

	userRouter := r.Group("/user")
	{
		userRouter.POST("/sign-up", userHandler.SignUp)
		userRouter.POST("/sign-in", userHandler.Login)
		userRouter.GET("/me", middleware.RequireAuth, userHandler.Me)
	}
}

func Start(addr string) error {
	return r.Run(addr)
}
