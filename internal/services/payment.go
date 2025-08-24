package services

import "fmt"

type Payment struct {
	ShouldFail bool
}

func (p *Payment) Name() string {
	return "Processamento de Pagamento"
}

func (p *Payment) Execute() error {
	fmt.Println("💳 Processando pagamento...")
	if p.ShouldFail {
		return fmt.Errorf("erro ao processar pagamento")
	}
	return nil
}

func (p *Payment) Compensate() error {
	fmt.Println("↩️ Estornando pagamento...")
	return nil
}
