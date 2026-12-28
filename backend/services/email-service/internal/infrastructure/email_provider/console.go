package email_provider

import (
	"context"
	"log"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/email-service/internal/domain/email"
)

type ConsoleSender struct{}

var _ email.Sender = (*ConsoleSender)(nil)

func NewConsoleSender() *ConsoleSender {
	return &ConsoleSender{}
}

func (*ConsoleSender) Send(ctx context.Context, _ email.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	log.Print("development console sender: email delivery skipped")
	return nil
}
