package api

import (
	"context"
	"ocr_go/internal/models"
	"ocr_go/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// SetupRoutes configura todas as rotas da API
func SetupRoutes(router *gin.Engine, ocrService interface {
	ProcessarCupom(ctx context.Context, arquivo []byte, nomeArquivo string) (*models.ResponseOCR, error)
	ObterStatus(processID string) (*models.StatusResponse, error)
}, storageService *storage.Service, logger *logrus.Logger) {
	// Criar handlers
	handlers := NewHandlers(ocrService, storageService, logger)
	
	// Grupo de rotas da API v1
	v1 := router.Group("/api/v1")
	{
		// Rotas OCR
		ocr := v1.Group("/ocr")
		{
			ocr.POST("/cupom", handlers.ProcessarCupom)
			ocr.GET("/status/:id", handlers.ObterStatus)
		}
		
		// Rotas Storage
		storage := v1.Group("/storage")
		{
			storage.GET("/arquivos", handlers.ListarArquivos)
			storage.GET("/arquivos/:nome", handlers.ObterInformacoesArquivo)
			storage.DELETE("/arquivos/:nome", handlers.ExcluirArquivo)
			storage.GET("/arquivos/:nome/download", handlers.DownloadArquivo)
		}
	}
	
	// Endpoint de documentação simples
	router.GET("/docs", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"api": "OCR Cupom Fiscal",
			"version": "1.0.0",
			"endpoints": gin.H{
				"POST /api/v1/ocr/cupom": "Processar cupom fiscal",
				"GET /api/v1/ocr/status/:id": "Consultar status do processamento",
				"GET /api/v1/storage/arquivos": "Listar arquivos",
				"GET /health": "Health check",
			},
		})
	})
	
	// Middleware de logging para todas as rotas
	router.Use(func(c *gin.Context) {
		logger.Infof("%s %s %s", c.ClientIP(), c.Request.Method, c.Request.URL.Path)
		c.Next()
	})
	
	// Middleware de recuperação de panics
	router.Use(gin.Recovery())
}
