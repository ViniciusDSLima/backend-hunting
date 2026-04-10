package console

import (
	"context"
	"log"
)

type Sender struct{}

func (Sender) SendPasswordReset(_ context.Context, email, token string) error {
	log.Printf("[EMAIL_SIMULATION] to=%s subject=Recuperacao de senha token=%s\n", email, token)
	return nil
}
