// Package kafka 提供文档摄取消息的发布和消费能力，与聊天消息 Topic 独立。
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

	kafkaGo "github.com/segmentio/kafka-go"
)

// DocumentPayload 是文档摄取消息的稳定线路格式；消费端凭 user_name 和 document_id 查库取原始内容。
type DocumentPayload struct {
	UserName   string `json:"user_name"`
	DocumentID string `json:"document_id"`
}

// EncodeDocumentPayload 校验字段并序列化为 JSON，防止空值进入 Kafka。
func EncodeDocumentPayload(username, documentID string) ([]byte, error) {
	if strings.TrimSpace(username) == "" {
		return nil, errors.New("document user_name is required")
	}
	if strings.TrimSpace(documentID) == "" {
		return nil, errors.New("document document_id is required")
	}
	return json.Marshal(DocumentPayload{UserName: username, DocumentID: documentID})
}

// DecodeDocumentPayload 反序列化并校验必填字段，拒绝损坏消息进入业务流程。
func DecodeDocumentPayload(data []byte) (*DocumentPayload, error) {
	var payload DocumentPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("decode document kafka message: %w", err)
	}
	if strings.TrimSpace(payload.UserName) == "" {
		return nil, errors.New("document kafka user_name is required")
	}
	if strings.TrimSpace(payload.DocumentID) == "" {
		return nil, errors.New("document kafka document_id is required")
	}
	return &payload, nil
}

// DocumentPublisher 将文档摄取消息同步写入独立 Topic，等待 Kafka 确认后才返回。
type DocumentPublisher struct {
	writer    *kafkaGo.Writer
	closeOnce sync.Once
	closeErr  error
}

// NewDocumentPublisher 按 RAGDocumentKafkaConfig 创建发布器，不建立网络连接。
func NewDocumentPublisher(cfg config.RAGDocumentKafkaConfig) (*DocumentPublisher, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	maxBytes := cfg.MaxBytes
	if maxBytes == 0 {
		maxBytes = defaultMaxBytes
	}
	transport := &kafkaGo.Transport{ClientID: cfg.ClientID}
	return &DocumentPublisher{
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

// PublishDocument 序列化并写入单条文档摄取消息；Key 使用 documentID 保证同文档消息有序。
func (p *DocumentPublisher) PublishDocument(ctx context.Context, username, documentID string) error {
	if p == nil || p.writer == nil {
		return errors.New("document kafka publisher is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	data, err := EncodeDocumentPayload(username, documentID)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafkaGo.Message{
		Key:   []byte(documentID),
		Value: data,
	})
}

// Close 幂等关闭底层 Writer。
func (p *DocumentPublisher) Close() error {
	if p == nil || p.writer == nil {
		return nil
	}
	p.closeOnce.Do(func() {
		p.closeErr = p.writer.Close()
	})
	return p.closeErr
}

// DocumentConsumer 按独立消费组拉取文档摄取消息并交给 Handler 处理。
type DocumentConsumer struct {
	reader    *kafkaGo.Reader
	handler   func(context.Context, kafkaGo.Message) error
	closeOnce sync.Once
	closeErr  error
}

// NewDocumentConsumer 校验配置并创建消费者；handler 为空时拒绝启动。
func NewDocumentConsumer(cfg config.RAGDocumentKafkaConfig, handler func(context.Context, kafkaGo.Message) error) (*DocumentConsumer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if handler == nil {
		return nil, errors.New("document kafka consumer handler is nil")
	}
	minBytes := cfg.MinBytes
	if minBytes == 0 {
		minBytes = defaultMinBytes
	}
	maxBytes := cfg.MaxBytes
	if maxBytes == 0 {
		maxBytes = defaultMaxBytes
	}
	return &DocumentConsumer{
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

// Run 循环拉取消息并在 Handler 成功后提交偏移量；上下文取消时优雅退出。
func (c *DocumentConsumer) Run(ctx context.Context) error {
	if c == nil || c.reader == nil {
		return errors.New("document kafka consumer is not initialized")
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
			return fmt.Errorf("fetch document kafka message: %w", err)
		}
		if err := c.handleAndCommit(ctx, message); err != nil {
			return err
		}
	}
}

// handleAndCommit 对业务失败只记录日志并提交偏移量，避免失败文档阻塞分区。
func (c *DocumentConsumer) handleAndCommit(ctx context.Context, message kafkaGo.Message) error {
	if err := c.handler(ctx, message); err != nil {
		log.Printf("document kafka message processing failed topic=%s partition=%d offset=%d: %v", message.Topic, message.Partition, message.Offset, err)
	}
	if err := c.reader.CommitMessages(ctx, message); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil
		}
		return fmt.Errorf("commit document kafka message offset %d: %w", message.Offset, err)
	}
	return nil
}

// Close 幂等关闭底层 Reader。
func (c *DocumentConsumer) Close() error {
	if c == nil || c.reader == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		c.closeErr = c.reader.Close()
	})
	return c.closeErr
}
