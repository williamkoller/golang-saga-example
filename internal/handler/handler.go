package handler

import (
	"golang-saga-example/internal/saga"
	"golang-saga-example/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BookFlight(c *gin.Context) {
	step := &services.FlightBooking{}
	if err := step.Execute(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao reservar voo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"next": "/book/hotel", "step": step.Name()})
}

func BookHotel(c *gin.Context) {
	step := &services.HotelBooking{}
	if err := step.Execute(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao reservar hotel"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"next": "/pay", "step": step.Name()})
}

type PaymentRequest struct {
	ShouldFail bool `json:"should_fail"`
}

func Pay(c *gin.Context) {
	var req PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body inválido"})
		return
	}
	step := &services.Payment{ShouldFail: req.ShouldFail}
	if err := step.Execute(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "falha no pagamento"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "pagamento ok"})
}

type RollbackRequest struct {
	Steps []string `json:"steps"`
}

func Rollback(c *gin.Context) {
	var req RollbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "body inválido"})
		return
	}
	saga.ExecuteRollback(req.Steps)
	c.JSON(http.StatusOK, gin.H{"status": "rollback executado"})
}
