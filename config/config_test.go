package config

import (
	"strings"
	"testing"
)

func TestMinerUConfigValidateMode(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		baseURL string
		token   string
		valid   bool
	}{
		{name: "default empty is online", mode: "", baseURL: "https://mineru.example.com", token: "tok", valid: true},
		{name: "online valid", mode: "online", baseURL: "https://mineru.example.com", token: "tok", valid: true},
		{name: "local valid", mode: "local", baseURL: "", token: "", valid: true},
		{name: "invalid mode", mode: "remote", baseURL: "", token: "", valid: false},
		{name: "online missing token", mode: "online", baseURL: "https://mineru.example.com", token: "", valid: false},
		{name: "online missing url", mode: "online", baseURL: "", token: "tok", valid: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := MinerUConfig{
				Mode:                  tc.mode,
				BaseURL:               tc.baseURL,
				APIToken:              tc.token,
				RequestTimeoutSeconds: 30,
				TaskTimeoutSeconds:    900,
				PollIntervalSeconds:   5,
			}
			err := cfg.Validate()
			if tc.valid && err != nil {
				t.Fatalf("expected valid but got: %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatal("expected error but got nil")
			}
		})
	}
}

func TestRAGDocumentKafkaConfigValidate(t *testing.T) {
	valid := RAGDocumentKafkaConfig{
		Brokers:       []string{"127.0.0.1:9092"},
		Topic:         "docmind.document-ingestion",
		ConsumerGroup: "docmind-document-ingestor",
		ClientID:      "docmind",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid but got: %v", err)
	}

	noBrokers := valid
	noBrokers.Brokers = nil
	if err := noBrokers.Validate(); err == nil {
		t.Fatal("expected error for empty brokers")
	}

	noTopic := valid
	noTopic.Topic = ""
	if err := noTopic.Validate(); err == nil {
		t.Fatal("expected error for empty topic")
	}

	noGroup := valid
	noGroup.ConsumerGroup = ""
	if err := noGroup.Validate(); err == nil {
		t.Fatal("expected error for empty consumer group")
	}

	badBytes := valid
	badBytes.MinBytes = 100
	badBytes.MaxBytes = 50
	if err := badBytes.Validate(); err == nil {
		t.Fatal("expected error for minBytes > maxBytes")
	}
}

func TestConfigValidateRAGDocumentKafka(t *testing.T) {
	cfg := validTestConfig()
	cfg.RAGDocumentKafkaConfig = RAGDocumentKafkaConfig{}
	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "ragDocumentKafkaConfig.brokers") {
		t.Fatalf("expected ragDocumentKafkaConfig.brokers error but got: %v", err)
	}
}

func validTestConfig() Config {
	return Config{
		MainConfig:  MainConfig{Host: "0.0.0.0", Port: 8080, AppName: "test"},
		MysqlConfig: MysqlConfig{MysqlHost: "127.0.0.1", MysqlPort: 3306, MysqlUser: "root", MysqlDatabaseName: "test", MysqlCharset: "utf8mb4"},
		RedisConfig: RedisConfig{RedisHost: "127.0.0.1", RedisPort: 6379, RedisDb: 0},
		JwtConfig:   JwtConfig{Key: "test-key"},
		KafkaConfig: KafkaConfig{Brokers: []string{"127.0.0.1:9092"}, Topic: "messages", ConsumerGroup: "test"},
		RAGDocumentKafkaConfig: RAGDocumentKafkaConfig{
			Brokers:       []string{"127.0.0.1:9092"},
			Topic:         "docmind.document-ingestion",
			ConsumerGroup: "docmind-document-ingestor",
		},
		OSSConfig: OSSConfig{Endpoint: "oss-cn.test.com", Bucket: "test", PublicEndpoint: "https://test.com", AccessKeyID: "id", AccessKeySecret: "secret"},
	}
}
