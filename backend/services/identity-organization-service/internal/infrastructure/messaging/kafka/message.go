package kafka

import (
	"context"

	domainevent "github.com/Sanjay-khandelwal/NEXOPS/backend/services/identity-organization-service/internal/domain/event"
)

func (p *Producer) PublishEmailVerification(ctx context.Context, message domainevent.EmailVerificationRequested) error {
	return p.Publish(ctx, TopicEmailVerificationRequested, message.UserID, message)
}
