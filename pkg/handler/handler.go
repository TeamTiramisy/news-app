package handler

import (
	"news/pkg/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	services *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{services: services}
}

func (h *Handler) InitRouts() *gin.Engine {
	router := gin.New()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}

	api := router.Group("/api", h.userIdentity)
	{
		news := api.Group("/news")
		{
			news.POST("/", h.roleMiddleware("ADMIN"), h.createNews)
			news.GET("/", h.getAllNews)
			news.GET("/:id", h.getById)
			news.DELETE("/:id", h.roleMiddleware("ADMIN"), h.delete)
			news.PUT("/:id", h.roleMiddleware("ADMIN"), h.update)

			comments := news.Group("/:id/comments")
			{
				comments.POST("/", h.createComment)
				comments.GET("/", h.getAllComments)
			}
		}

		comments := api.Group("/comments")
		{
			comments.GET("/:id", h.getCommentById)
			comments.PUT("/:id", h.updateComment)
			comments.DELETE("/:id", h.deleteComment)
		}
	}

	return router
}
