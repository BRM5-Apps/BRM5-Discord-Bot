package routes

import (
	_ "github.com/barekit/golang-boilerplate/docs"
	"github.com/barekit/golang-boilerplate/internal/handler"
	"github.com/barekit/golang-boilerplate/internal/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RegisterRoutes(
	r *gin.Engine,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	mw *middleware.Middleware,
) {
	r.Use(mw.CORSMiddleware())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.PersistAuthorization(true),
	))

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/register", authHandler.Register)
			auth.POST("/logout", authHandler.Logout)
		}

		users := api.Group("/users")
		users.Use(mw.AuthMiddleware())
		{
			users.GET("/me", userHandler.GetMe)
			users.GET("/:id", mw.RBACMiddleware("Admin"), userHandler.GetUser)
		}
	}
}
