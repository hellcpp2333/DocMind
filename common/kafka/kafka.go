package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"DocMind/config"
	"DocMind/model"

	kafkaGo "github.com/segmentio/kafka-go"
)

const (
	defaultMinBytes = 1
	defaultMaxBytes = 10 * 1024 * 1024
)

// MessagePayload is the stable wire format used for persisted chat messages.
type MessagePayload struct {
	SessionID string `json:"session_id"`
	Content   string `json:"content"`
	UserName  string `json:"user_name"`
	IsUser    bool   `json:"is_user"`
}

func EncodeMessage(message *model.Message) ([]byte, error) {
	if message == nil {
		return nil, errors.New("message is nil")
	}
	if strings.TrimSpace(message.SessionID) == "" {
		return nil, errors.New("message session_id is required")
	}
	if strings.TrimSpace(message.UserName) == "" {
		return nil, errors.New("message user_name is required")
	}
	if strings.TrimSpace(message.Content) == "" {
		return nil, errors.New("message content is required")
	}
	return json.Marshal(MessagePayload{
		SessionID: message.SessionID,
		Content:   message.Content,
		UserName:  message.UserName,
		IsUser:    message.IsUser,
	})
}

func DecodeMessage(data []byte) (*model.Message, error) {
	var payload MessagePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("decode kafka message: %w", err)
	}
	if strings.TrimSpace(payload.SessionID) == "" {
		return nil, errors.New("kafka message session_id is required")
	}
	if strings.TrimSpace(payload.UserName) == "" {
		return nil, errors.New("kafka message user_name is required")
	}
	if strings.TrimSpace(payload.Content) == "" {
		return nil, errors.New("kafka message content is required")
	}
	return &model.Message{
		SessionID: payload.SessionID,
		Content:   payload.Content,
		UserName:  payload.UserName,
		IsUser:    payload.IsUser,
	}, nil
}

// Publisher writes chat messages synchronously and waits for Kafka acknowledgements.
type Publisher struct {
	writer    *kafkaGo.Writer
	brokers   []string
	closeOnce sync.Once
	closeErr  error
}

func NewPublisher(cfg config.KafkaConfig) (*Publisher, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	maxBytes := cfg.MaxBytes
	if maxBytes == 0 {
		maxBytes = defaultMaxBytes
	}
	transport := &kafkaGo.Transport{ClientID: cfg.ClientID}
	return &Publisher{
		brokers: append([]string(nil), cfg.Brokers...),
		writer: &kafkaGo.Writer{
			Addr:                   kafkaGo.TCP(cfg.Brokers...),
			Topic:                  cfg.Topic,
			Balancer:               &kafkaGo.Hash{},
			RequiredAcks:           kafkaGo.RequireAll,
			Async:                  false,
			AllowAutoTopicCreation: cfg.AllowAutoTopicCreate,
			ReadTimeout:            10 * time.Second,
			WriteTimeout:           10 * time.Second,
			BatchTimeout:           10 * time.Millisecond,
			Transport:              transport,
			BatchBytes:             int64(maxBytes),
		},
	}, nil
}

// Ping verifies that at least one configured broker accepts a connection.
func (p *Publisher) Ping(ctx context.Context) error {
	if p == nil || p.writer == nil {
		return errors.New("kafka publisher is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	var lastErr error
	for _, broker := range p.brokers {
		conn, err := kafkaGo.DialContext(ctx, "tcp", broker)
		if err == nil {
			return conn.Close()
		}
		lastErr = err
	}
	return fmt.Errorf("kafka brokers are unavailable: %w", lastErr)
}

func (p *Publisher) Publish(ctx context.Context, message *model.Message) error {
	if p == nil || p.writer == nil {
		return errors.New("kafka publisher is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	data, err := EncodeMessage(message)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafkaGo.Message{
		Key:   []byte(message.SessionID),
		Value: data,
	})
}

func (p *Publisher) Close() error {
	if p == nil || p.writer == nil {
		return nil
	}
	p.closeOnce.Do(func() {
		p.closeErr = p.writer.Close()
	})
	return p.closeErr
}

// Consumer reads messages without auto-committing offsets. The handler must
// succeed before the message offset is committed.
type Consumer struct {
	reader    *kafkaGo.Reader
	handler   func(context.Context, kafkaGo.Message) error
	closeOnce sync.Once
	closeErr  error
}

func NewConsumer(cfg config.KafkaConfig, handler func(context.Context, kafkaGo.Message) error) (*Consumer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if handler == nil {
		return nil, errors.New("kafka consumer handler is nil")
	}
	minBytes := cfg.MinBytes
	if minBytes == 0 {
		minBytes = defaultMinBytes
	}
	maxBytes := cfg.MaxBytes
	if maxBytes == 0 {
		maxBytes = defaultMaxBytes
	}
	return &Consumer{
		reader: kafkaGo.NewReader(kafkaGo.ReaderConfig{
			Brokers:        cfg.Brokers,
			Topic:          cfg.Topic,
			GroupID:        cfg.ConsumerGroup,
			MinBytes:       minBytes,
			MaxBytes:       maxBytes,
			CommitInterval: 0,
			Dialer: &kafkaGo.Dialer{
				Timeout:  10 * time.Second,
				ClientID: cfg.ClientID,
			},
		}),
		handler: handler,
	}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	if c == nil || c.reader == nil {
		return errors.New("kafka consumer is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			return fmt.Errorf("fetch kafka message: %w", err)
		}
		if err := c.handleAndCommit(ctx, message); err != nil {
			return err
		}
	}
}

func (c *Consumer) handleAndCommit(ctx context.Context, message kafkaGo.Message) error {
	for {
		if err := c.handler(ctx, message); err == nil {
			if err := c.reader.CommitMessages(ctx, message); err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return nil
				}
				return fmt.Errorf("commit kafka message offset %d: %w", message.Offset, err)
			}
			return nil
		} else {
			log.Printf("kafka message processing failed topic=%s partition=%d offset=%d: %v", message.Topic, message.Partition, message.Offset, err)
		}

		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return nil
		case <-timer.C:
		}
	}
}

func (c *Consumer) Close() error {
	if c == nil || c.reader == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		c.closeErr = c.reader.Close()
	})
	return c.closeErr
}
