package kafka

import (
	"context"
	"fmt"

	messageDAO "DocMind/dao/message"
	kafkaGo "github.com/segmentio/kafka-go"
)

// HandleMessage persists one Kafka payload after it has been decoded and validated.
// Returning an error keeps the offset uncommitted so the consumer retries it.
func HandleMessage(ctx context.Context, message kafkaGo.Message) error {
	newMessage, err := DecodeMessage(message.Value)
	if err != nil {
		return err
	}
	if _, err := messageDAO.CreateMessageContext(ctx, newMessage); err != nil {
		return fmt.Errorf("persist chat message: %w", err)
	}
	return nil
}
