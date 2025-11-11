package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(u *UserHandler) *gin.Engine {
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, Healthcheck())
	})

	userGroup := router.Group("/users")
	{
		userGroup.GET("/", u.GetAllUsers)
		userGroup.POST("/", u.CreateUser)
	}
	return router
}
