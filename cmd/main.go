package main

import (
	"golang-saga-example/internal/handler"
	"golang-saga-example/pkg/logger"
	"time"

	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
)

func main() {
	zapLogger, _ := logger.NewLogger()
	defer zapLogger.Sync()

	r := gin.New()
	r.Use(ginzap.Ginzap(zapLogger, time.RFC3339, true))
	r.Use(ginzap.RecoveryWithZap(zapLogger, true))

	r.POST("/book/flight", handler.BookFlight)
	r.POST("/book/hotel", handler.BookHotel)
	r.POST("/pay", handler.Pay)
	r.POST("/rollback", handler.Rollback)

	r.Run(":8080")
}
