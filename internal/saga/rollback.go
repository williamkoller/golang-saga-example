package saga

import (
	"fmt"
	"golang-saga-example/internal/services"
)

func ExecuteRollback(stepNames []string) {
	for i := len(stepNames) - 1; i >= 0; i-- {
		switch stepNames[i] {
		case "Reserva de Voo":
			(&services.FlightBooking{}).Compensate()
		case "Reserva de Hotel":
			(&services.HotelBooking{}).Compensate()
		case "Processamento de Pagamento":
			(&services.Payment{}).Compensate()
		default:
			fmt.Printf("⚠️ Step desconhecido: %s\n", stepNames[i])
		}
	}
}
