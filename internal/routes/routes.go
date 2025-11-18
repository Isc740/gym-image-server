package routes

import (
	"github.com/Isc740/gym-image-server/internal/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterImageRoutes(rg *gin.RouterGroup, h handlers.ImageHandlerInterface) {
	rg.POST("/:category", h.Upload)
	rg.GET("/:category/:id", h.GetMetadata)
	rg.GET("/:category/:id/download", h.Download)
	rg.DELETE("/:category/:id", h.Delete)
}
