package main

import (
	"log"
	"os"

	"exam-assistant-backend/internal/ai"
	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/handlers"
	"exam-assistant-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 尝试加载 .env 文件，如果不存在则忽略错误
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}
	runtimeConfig := ai.LoadRuntimeConfig()
	log.Printf("AI runtime configured: %s", runtimeConfig.Summary())
	if err := runtimeConfig.ValidateLLM(); err != nil {
		log.Printf("AI runtime warning: %v", err)
	}
	if err := runtimeConfig.ValidateOCR(); err != nil {
		log.Printf("OCR runtime warning: %v", err)
	}
	if err := runtimeConfig.ValidateTTS(); err != nil {
		log.Printf("TTS runtime warning: %v", err)
	}

	// 初始化数据库
	db.InitDB()

	// 创建 Gin 实例
	r := gin.Default()
	audioRoot, err := services.ResolveVocabularyAudioOutputRoot()
	if err != nil {
		log.Fatalf("Failed to resolve vocabulary audio root: %v", err)
	}
	r.StaticFS("/api/vocabulary/audio", gin.Dir(audioRoot, false))

	// 简单的健康检查接口
	r.GET("/api/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"code":    200,
			"message": "pong",
			"data":    nil,
		})
	})

	// API 路由
	api := r.Group("/api")
	{
		api.POST("/scan", handlers.StartScan)
		api.GET("/scan/folders", handlers.GetScanFolders)
		api.GET("/tasks/status", handlers.GetTaskStatus)
		api.GET("/papers", handlers.GetPapers)
		api.GET("/regions", handlers.GetRegions)
		api.GET("/question-types", handlers.GetQuestionTypes)
		api.GET("/questions", handlers.GetQuestions)
		api.GET("/questions/:id", handlers.GetQuestionDetail)
		api.POST("/vocabulary/import", handlers.ImportVocabulary)
		api.POST("/vocabulary/enrich", handlers.EnrichVocabulary)
		api.POST("/vocabulary/audio/generate", handlers.GenerateVocabularyAudio)
		api.GET("/vocabulary", handlers.GetVocabularyEntries)
		api.GET("/vocabulary/lookup", handlers.GetVocabularyEntryByLemma)
		api.POST("/vocabulary/:id/enrich", handlers.EnrichVocabularyEntry)
		api.DELETE("/vocabulary/:id", handlers.DeleteVocabularyEntry)
		api.GET("/vocabulary/:id", handlers.GetVocabularyEntry)
		api.POST("/practice-sessions", handlers.CreatePracticeSession)
		api.GET("/practice-sessions/:id", handlers.GetPracticeSession)
		api.POST("/practice-sessions/:id/submit", handlers.SubmitPracticeSession)
	}

	// 获取端口，默认 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 启动服务器
	log.Printf("Starting server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
