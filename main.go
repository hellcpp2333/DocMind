package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"DocMind/common/aihelper"
	"DocMind/common/alioss"
	"DocMind/common/kafka"
	"DocMind/common/milvus"
	"DocMind/common/mysql"
	"DocMind/common/redis"
	"DocMind/config"

	"DocMind/dao/message"
	sessionDAO "DocMind/dao/session"
	"DocMind/router"
	"DocMind/service/file"
	kafkaGo "github.com/segmentio/kafka-go"
)

// NewHTTPServer 创建带超时限制的 HTTP 服务器，防止慢连接占用资源。
func NewHTTPServer(addr string, port int) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf("%s:%d", addr, port),
		Handler:           router.NewRouter(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

// readDataFromDB 启动时从数据库恢复所有历史消息到内存 AI 上下文。
func readDataFromDB() error {
	manager := aihelper.GetGlobalManager()
	msgs, err := message.GetAllMessages()
	if err != nil {
		return fmt.Errorf("load messages from database: %w", err)
	}

	// 会话的 modelType 持久化在会话表；缺失时回退普通模型，与历史行为一致。
	modelTypes := make(map[string]string)
	sessions, err := sessionDAO.GetAllSessions()
	if err != nil {
		log.Printf("load session model types failed, fallback to plain model: %v", err)
	} else {
		for i := range sessions {
			if sessions[i].ModelType != "" {
				modelTypes[sessions[i].ID] = sessions[i].ModelType
			}
		}
	}

	for i := range msgs {
		m := &msgs[i]
		modelType := modelTypes[m.SessionID]
		if modelType == "" {
			modelType = "1"
		}
		// RAG 等模型创建时需要用户名；单会话失败只记录并跳过，不中断启动。
		helper, err := manager.GetOrCreateAIHelper(m.UserName, m.SessionID, modelType, map[string]interface{}{"username": m.UserName})
		if err != nil {
			log.Printf("restore helper skipped for user=%s session=%s model=%s: %v", m.UserName, m.SessionID, modelType, err)
			continue
		}
		if err := helper.AddMessage(m.Content, m.UserName, m.IsUser, false); err != nil {
			return fmt.Errorf("restore message for user=%s session=%s: %w", m.UserName, m.SessionID, err)
		}
	}

	log.Printf("AIHelperManager initialized, restored_messages=%d", len(msgs))
	return nil
}

// run 初始化所有基础设施并启动 HTTP 服务和 Kafka 消费者。
func run() error {
	conf, err := config.Load(config.DefaultPath)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	if err := mysql.InitMysql(); err != nil {
		return fmt.Errorf("initialize mysql: %w", err)
	}
	defer func() {
		if err := mysql.Close(); err != nil {
			log.Printf("close mysql failed: %v", err)
		}
	}()

	if err := redis.Init(); err != nil {
		return fmt.Errorf("initialize redis: %w", err)
	}
	defer func() {
		if err := redis.Close(); err != nil {
			log.Printf("close redis failed: %v", err)
		}
	}()

	if conf.MilvusConfig.Address != "" {
		if err := milvus.Init(conf.MilvusConfig); err != nil {
			return fmt.Errorf("initialize milvus: %w", err)
		}
		defer func() {
			if err := milvus.Close(); err != nil {
				log.Printf("close milvus failed: %v", err)
			}
		}()
	}

	if err := alioss.Init(conf.OSSConfig); err != nil {
		return fmt.Errorf("initialize oss: %w", err)
	}

	publisher, err := kafka.NewPublisher(conf.KafkaConfig)
	if err != nil {
		return fmt.Errorf("initialize kafka publisher: %w", err)
	}
	defer func() {
		if err := publisher.Close(); err != nil {
			log.Printf("close kafka publisher failed: %v", err)
		}
	}()
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = publisher.Ping(pingCtx)
	pingCancel()
	if err != nil {
		return fmt.Errorf("connect kafka: %w", err)
	}

	consumer, err := kafka.NewConsumer(conf.KafkaConfig, kafka.HandleMessage)
	if err != nil {
		return fmt.Errorf("initialize kafka consumer: %w", err)
	}
	defer func() {
		if err := consumer.Close(); err != nil {
			log.Printf("close kafka consumer failed: %v", err)
		}
	}()

	docPublisher, err := kafka.NewDocumentPublisher(conf.RAGDocumentKafkaConfig)
	if err != nil {
		return fmt.Errorf("initialize document kafka publisher: %w", err)
	}
	defer func() {
		if err := docPublisher.Close(); err != nil {
			log.Printf("close document kafka publisher failed: %v", err)
		}
	}()
	file.SetDocumentPublisher(docPublisher)

	docConsumer, err := kafka.NewDocumentConsumer(conf.RAGDocumentKafkaConfig, func(ctx context.Context, msg kafkaGo.Message) error {
		payload, err := kafka.DecodeDocumentPayload(msg.Value)
		if err != nil {
			log.Printf("decode document kafka message: %v", err)
			return nil
		}
		return file.IngestRagDocument(ctx, payload.UserName, payload.DocumentID)
	})
	if err != nil {
		return fmt.Errorf("initialize document kafka consumer: %w", err)
	}
	defer func() {
		if err := docConsumer.Close(); err != nil {
			log.Printf("close document kafka consumer failed: %v", err)
		}
	}()

	manager := aihelper.GetGlobalManager()
	manager.SetMessageSaver(publisher.Publish)
	if err := readDataFromDB(); err != nil {
		return fmt.Errorf("restore message history: %w", err)
	}

	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	defer cancelConsumer()
	consumerErr := make(chan error, 2)
	go func() {
		consumerErr <- consumer.Run(consumerCtx)
	}()
	go func() {
		consumerErr <- docConsumer.Run(consumerCtx)
	}()

	server := NewHTTPServer(conf.MainConfig.Host, conf.MainConfig.Port)
	serverErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		return fmt.Errorf("http server failed: %w", err)
	case err := <-consumerErr:
		if err != nil {
			return fmt.Errorf("kafka consumer failed: %w", err)
		}
		return errors.New("kafka consumer stopped unexpectedly")
	case <-stopCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("http server shutdown: %w", err)
		}
		cancelConsumer()
		return nil
	}
}

func main() {
	if err := run(); err != nil {
		log.Printf("application stopped: %v", err)
	}
}
