package main

import (
	"context"
	"log"

	"ocr_go/internal/api"
	"ocr_go/internal/config"
	"ocr_go/internal/models"
	"ocr_go/internal/ocr"
	"ocr_go/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// OCR Cupom Fiscal API - Microserviço para processamento de imagens e OCR
func main() {
	// Carregar variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Println("Arquivo .env não encontrado, usando variáveis de ambiente do sistema")
	}

	// Configurar logger
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	// Carregar configurações
	cfg := config.Load()

	// Inicializar serviço OCR (produção ou mock)
	var ocrService interface {
		ProcessarCupom(ctx context.Context, arquivo []byte, nomeArquivo string) (*models.ResponseOCR, error)
		ObterStatus(processID string) (*models.StatusResponse, error)
	}
	
	// Tentar usar serviço de produção, fallback para mock
	prodService, err := ocr.NewService(logger)
	if err != nil {
		logger.Warnf("Erro ao inicializar serviço de produção: %v", err)
		logger.Info("Usando serviço mock para desenvolvimento")
		ocrService = ocr.NewMockService(logger)
	} else {
		logger.Info("Serviço de produção (OpenCV + Tesseract) inicializado com sucesso")
		ocrService = prodService
	}

	// Inicializar storage
	storageService := storage.NewService(cfg.UploadDir, logger)

	// Configurar Gin
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Criar router
	router := gin.Default()

	// Configurar CORS
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	// Configurar rotas da API
	api.SetupRoutes(router, ocrService, storageService, logger)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "ocr-cupom-fiscal",
			"version": "1.0.0",
		})
	})

	logger.Infof("Servidor iniciando na porta %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		logger.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
