package services

import "fmt"

type HotelBooking struct{}

func (h *HotelBooking) Name() string {
	return "Reserva de Hotel"
}

func (h *HotelBooking) Execute() error {
	fmt.Println("🏨 Reservando hotel...")
	return nil
}

func (h *HotelBooking) Compensate() error {
	fmt.Println("↩️ Cancelando hotel...")
	return nil
}
