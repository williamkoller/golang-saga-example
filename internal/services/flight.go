package services

import "fmt"

type FlightBooking struct{}

func (f *FlightBooking) Name() string {
	return "Reserva de Voo"
}

func (f *FlightBooking) Execute() error {
	fmt.Println("✈️ Reservando voo...")
	return nil
}

func (f *FlightBooking) Compensate() error {
	fmt.Println("↩️ Cancelando voo...")
	return nil
}
