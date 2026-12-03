// 连接外部服务的可用性由各基础设施初始化流程验证，不在解码阶段探测。
package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
)

// DefaultPath 是相对于进程工作目录的默认配置文件路径，不从环境变量覆盖。
const DefaultPath = "config/config.toml"

// MainConfig 配置 HTTP 监听地址、端口和应用名称；相对文件路径仍以进程工作目录为基准。
type MainConfig struct {
	Port    int    `toml:"port"`
	AppName string `toml:"appName"`
	Host    string `toml:"host"`
}

// EmailConfig 保存发件邮箱及 SMTP 授权码，不是用户登录邮箱的密码配置。
type EmailConfig struct {
	Authcode string `toml:"authcode"`
	Email    string `toml:"email"`
}

// RedisConfig 配置 Redis 连接和逻辑数据库；RAG 另要求服务端支持搜索命令。
type RedisConfig struct {
	RedisPort     int    `toml:"port"`
	RedisDb       int    `toml:"db"`
	RedisHost     string `toml:"host"`
	RedisPassword string `toml:"password"`
}

// MysqlConfig 配置 MySQL 连接参数；数据库需预先存在，启动迁移只负责创建或更新表。
type MysqlConfig struct {
	MysqlPort         int    `toml:"port"`
	MysqlHost         string `toml:"host"`
	MysqlUser         string `toml:"user"`
	MysqlPassword     string `toml:"password"`
	MysqlDatabaseName string `toml:"databaseName"`
	MysqlCharset      string `toml:"charset"`
}

// JwtConfig 配置 JWT 签名密钥、声明及有效期；ExpireDuration 的单位是小时。
type JwtConfig struct {
	// 小时数直接用于生成过期时间；基础校验当前不强制要求正值。
	ExpireDuration int    `toml:"expire_duration"`
	Issuer         string `toml:"issuer"`
	Subject        string `toml:"subject"`
	Key            string `toml:"key"`
}

// KafkaConfig 是集群发现入口，不是 Gin 地址；MinBytes、MaxBytes 的单位为字节，零值由客户端封装补默认值。
type KafkaConfig struct {
	Brokers       []string `toml:"brokers"`
	Topic         string   `toml:"topic"`
	ConsumerGroup string   `toml:"consumerGroup"`
	ClientID      string   `toml:"clientId"`
	// 拉取批次的字节阈值，不是单条消息正文长度限制。
	MinBytes int `toml:"minBytes"`
	MaxBytes int `toml:"maxBytes"`
	// 控制发布器是否请求自动建 Topic；实际是否允许仍由 Broker 配置决定。
	AllowAutoTopicCreate bool `toml:"allowAutoTopicCreate"`
}

// RAGDocumentKafkaConfig 独立配置文档摄取 Topic，避免与聊天消息共用消费组。
type RAGDocumentKafkaConfig struct {
	Brokers              []string `toml:"brokers"`
	Topic                string   `toml:"topic"`
	ConsumerGroup        string   `toml:"consumerGroup"`
	ClientID             string   `toml:"clientId"`
	MinBytes             int      `toml:"minBytes"`
	MaxBytes             int      `toml:"maxBytes"`
	AllowAutoTopicCreate bool     `toml:"allowAutoTopicCreate"`
}

// MinerUConfig 配置文档解析服务；mode 区分在线 API 和后续本地部署。
type MinerUConfig struct {
	Mode                  string `toml:"mode"`
	BaseURL               string `toml:"baseUrl"`
	APIToken              string `toml:"apiToken"`
	RequestTimeoutSeconds int    `toml:"requestTimeoutSeconds"`
	TaskTimeoutSeconds    int    `toml:"taskTimeoutSeconds"`
	PollIntervalSeconds   int    `toml:"pollIntervalSeconds"`
}

// SharedLibraryPath 为空时才使用运行库自动查找，显式错误路径不会静默回退。
type ImageConfig struct {
	ModelPath         string `toml:"modelPath"`
	LabelPath         string `toml:"labelPath"`
	SharedLibraryPath string `toml:"sharedLibraryPath"`
}

// OSSConfig 配置阿里云 OSS 文档存储。AccessKey 应属于仅有目标 Bucket 读写权限的 RAM 用户。
type OSSConfig struct {
	Endpoint        string `toml:"endpoint"`
	Bucket          string `toml:"bucket"`
	PublicEndpoint  string `toml:"publicEndpoint"`
	AccessKeyID     string `toml:"accessKeyId"`
	AccessKeySecret string `toml:"accessKeySecret"`
	ObjectPrefix    string `toml:"objectPrefix"`
}

// OpenAIConfig 配置普通聊天模型的 OpenAI 兼容接口，不能仅凭名称推断实际供应商。
type OpenAIConfig struct {
	APIKey    string `toml:"apiKey"`
	ModelName string `toml:"modelName"`
	BaseURL   string `toml:"baseUrl"`
}

// RagDocDir 当前未用于文档存储选择，用户文档实际保存在 OSS 中。
type RagModelConfig struct {
	RagAPIKey         string `toml:"apiKey"`
	RagEmbeddingModel string `toml:"embeddingModel"`
	RagChatModelName  string `toml:"chatModelName"`
	RagDocDir         string `toml:"docDir"`
	RagBaseUrl        string `toml:"baseUrl"`
	// 用于 Redis 向量索引结构，不会通过此字段改变 Embedding 模型的实际输出长度。
	RagDimension int `toml:"dimension"`
}

// MilvusConfig 配置向量库地址、Collection 和检索 TopK/TopN 参数。
type MilvusConfig struct {
	Address        string `toml:"address"`
	Username       string `toml:"username"`
	Password       string `toml:"password"`
	Token          string `toml:"token"`
	Database       string `toml:"database"`
	Collection     string `toml:"collection"`
	Dimension      int    `toml:"dimension"`
	MetricType     string `toml:"metricType"`
	CandidateTopK  int    `toml:"candidateTopK"`
	TopN           int    `toml:"topN"`
	TimeoutSeconds int    `toml:"timeoutSeconds"`
}

// RAGRerankConfig 配置百炼重排模型接口和候选集参数。
type RAGRerankConfig struct {
	Enabled        bool   `toml:"enabled"`
	BaseURL        string `toml:"baseUrl"`
	APIKey         string `toml:"apiKey"`
	Model          string `toml:"model"`
	CandidateTopK  int    `toml:"candidateTopK"`
	TopN           int    `toml:"topN"`
	TimeoutSeconds int    `toml:"timeoutSeconds"`
	MaxRetries     int    `toml:"maxRetries"`
	FailurePolicy  string `toml:"failurePolicy"`
}

// DocumentChunkConfig 配置文档切片长度和重叠参数。
type DocumentChunkConfig struct {
	MaxCharacters   int  `toml:"maxCharacters"`
	OverlapChars    int  `toml:"overlapChars"`
	MinCharacters   int  `toml:"minCharacters"`
	PreserveHeading bool `toml:"preserveHeading"`
}

// VoiceServiceConfig 保存百度语音服务的应用凭据，用于换取 Access Token。
type VoiceServiceConfig struct {
	VoiceServiceApiKey    string `toml:"voiceServiceApiKey"`
	VoiceServiceSecretKey string `toml:"voiceServiceSecretKey"`
}

// 加载后应只读使用，当前不会对调用方返回深拷贝或阻止字段被直接修改。
type Config struct {
	EmailConfig            `toml:"emailConfig"`
	RedisConfig            `toml:"redisConfig"`
	MysqlConfig            `toml:"mysqlConfig"`
	JwtConfig              `toml:"jwtConfig"`
	MainConfig             `toml:"mainConfig"`
	KafkaConfig            `toml:"kafkaConfig"`
	RAGDocumentKafkaConfig RAGDocumentKafkaConfig `toml:"ragDocumentKafkaConfig"`
	ImageConfig            ImageConfig            `toml:"imageConfig"`
	OSSConfig              OSSConfig              `toml:"ossConfig"`
	OpenAIConfig           `toml:"openaiConfig"`
	RagModelConfig         `toml:"ragModelConfig"`
	VoiceServiceConfig     `toml:"voiceServiceConfig"`
	MinerUConfig           MinerUConfig        `toml:"mineru"`
	MilvusConfig           MilvusConfig        `toml:"milvus"`
	RAGRerankConfig        RAGRerankConfig     `toml:"ragRerank"`
	DocumentChunkConfig    DocumentChunkConfig `toml:"documentChunk"`
}

// RedisKeyConfig 统一验证码键、向量索引名和文档前缀模板，所有读写方必须保持一致。
type RedisKeyConfig struct {
	CaptchaPrefix string
}

// DefaultRedisKeyConfig 为当前部署的键命名约定，运行中修改会使旧数据无法按新规则找到。
var DefaultRedisKeyConfig = RedisKeyConfig{CaptchaPrefix: "captcha:%s"}

var (
	configMu      sync.RWMutex
	currentConfig *Config
)

// 失败保留上一次配置；不会自动重建已经初始化的数据库或模型客户端，不是完整热重载入口。
func Load(path string) (*Config, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("configuration path is empty")
	}

	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, fmt.Errorf("decode configuration %q: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate configuration %q: %w", path, err)
	}

	configMu.Lock()
	currentConfig = &cfg
	configMu.Unlock()

	return &cfg, nil
}

// InitConfig 从默认相对路径加载配置；启动目录必须能解析 config/config.toml。
func InitConfig() error {
	_, err := Load(DefaultPath)
	return err
}

// 锁只保护指针读取，不保护返回对象字段的并发修改，调用方必须将配置视为只读。
func GetConfig() *Config {
	configMu.RLock()
	cfg := currentConfig
	configMu.RUnlock()
	if cfg == nil {
		panic("configuration is not loaded; call config.Load or config.InitConfig first")
	}
	return cfg
}

// Validate 校验 MinerU 部署模式、服务地址和超时配置。
func (c MinerUConfig) Validate() error {
	mode := strings.ToLower(strings.TrimSpace(c.Mode))
	if mode == "" {
		mode = "online"
	}
	if mode != "online" && mode != "local" {
		return fmt.Errorf("mineru.mode must be online or local")
	}
	if mode == "local" {
		return nil
	}
	if strings.TrimSpace(c.BaseURL) == "" && strings.TrimSpace(c.APIToken) == "" {
		return nil
	}
	if strings.TrimSpace(c.BaseURL) == "" || strings.TrimSpace(c.APIToken) == "" {
		return fmt.Errorf("mineru.baseUrl and mineru.apiToken must be configured together")
	}
	if err := validateServiceURL("mineru.baseUrl", c.BaseURL); err != nil {
		return err
	}
	if c.RequestTimeoutSeconds <= 0 || c.TaskTimeoutSeconds <= 0 || c.PollIntervalSeconds <= 0 {
		return fmt.Errorf("mineru timeouts and poll interval must be positive")
	}
	return nil
}

// Validate 校验 Milvus 地址、Collection 和检索 TopK/TopN 参数。
func (c MilvusConfig) Validate() error {
	if strings.TrimSpace(c.Address) == "" {
		return fmt.Errorf("milvus.address is required")
	}
	if err := validateServiceURL("milvus.address", c.Address); err != nil {
		return err
	}
	if strings.TrimSpace(c.Collection) == "" {
		return fmt.Errorf("milvus.collection is required")
	}
	if c.Dimension <= 0 {
		return fmt.Errorf("milvus.dimension must be positive")
	}
	if c.CandidateTopK <= 0 || c.TopN <= 0 || c.TopN > c.CandidateTopK {
		return fmt.Errorf("milvus topN and candidateTopK are invalid")
	}
	if c.TimeoutSeconds <= 0 {
		return fmt.Errorf("milvus.timeoutSeconds must be positive")
	}
	metric := strings.ToUpper(strings.TrimSpace(c.MetricType))
	if metric != "COSINE" && metric != "IP" && metric != "L2" {
		return fmt.Errorf("milvus.metricType must be COSINE, IP or L2")
	}
	return nil
}

// Validate 校验重排模型接口和候选集参数。
func (c RAGRerankConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if strings.TrimSpace(c.BaseURL) == "" || strings.TrimSpace(c.APIKey) == "" || strings.TrimSpace(c.Model) == "" {
		return fmt.Errorf("ragRerank.baseUrl, apiKey and model are required when enabled")
	}
	if err := validateServiceURL("ragRerank.baseUrl", c.BaseURL); err != nil {
		return err
	}
	if c.CandidateTopK <= 0 || c.TopN <= 0 || c.TopN > c.CandidateTopK {
		return fmt.Errorf("ragRerank topN and candidateTopK are invalid")
	}
	if c.TimeoutSeconds <= 0 || c.MaxRetries < 0 {
		return fmt.Errorf("ragRerank timeoutSeconds must be positive and maxRetries non-negative")
	}
	if c.FailurePolicy != "useVectorResults" && c.FailurePolicy != "returnError" {
		return fmt.Errorf("ragRerank.failurePolicy must be useVectorResults or returnError")
	}
	return nil
}

// Validate 校验文档切片长度参数。
func (c DocumentChunkConfig) Validate() error {
	if c.MaxCharacters <= 0 || c.OverlapChars < 0 || c.OverlapChars >= c.MaxCharacters || c.MinCharacters < 0 {
		return fmt.Errorf("documentChunk limits are invalid")
	}
	return nil
}

// 当前不验证全部可选服务密钥、模型路径或外部连接，不能将校验通过等同于所有功能可用。
func (c Config) Validate() error {
	if strings.TrimSpace(c.MainConfig.Host) == "" {
		return fmt.Errorf("mainConfig.host is required")
	}
	if err := validatePort("mainConfig.port", c.MainConfig.Port); err != nil {
		return err
	}
	if strings.TrimSpace(c.MysqlHost) == "" {
		return fmt.Errorf("mysqlConfig.host is required")
	}
	if err := validatePort("mysqlConfig.port", c.MysqlPort); err != nil {
		return err
	}
	if strings.TrimSpace(c.MysqlUser) == "" {
		return fmt.Errorf("mysqlConfig.user is required")
	}
	if strings.TrimSpace(c.MysqlDatabaseName) == "" {
		return fmt.Errorf("mysqlConfig.databaseName is required")
	}
	if strings.TrimSpace(c.MysqlCharset) == "" {
		return fmt.Errorf("mysqlConfig.charset is required")
	}
	if strings.TrimSpace(c.RedisHost) == "" {
		return fmt.Errorf("redisConfig.host is required")
	}
	if err := validatePort("redisConfig.port", c.RedisPort); err != nil {
		return err
	}
	if c.RedisDb < 0 {
		return fmt.Errorf("redisConfig.db must be non-negative")
	}
	if strings.TrimSpace(c.JwtConfig.Key) == "" {
		return fmt.Errorf("jwtConfig.key is required")
	}
	if err := c.KafkaConfig.Validate(); err != nil {
		return err
	}
	if err := c.RAGDocumentKafkaConfig.Validate(); err != nil {
		return err
	}
	if err := c.OSSConfig.Validate(); err != nil {
		return err
	}
	if err := c.MinerUConfig.Validate(); err != nil {
		return err
	}
	if c.MilvusConfig.Address != "" {
		if err := c.MilvusConfig.Validate(); err != nil {
			return err
		}
	}
	if err := c.RAGRerankConfig.Validate(); err != nil {
		return err
	}
	if c.DocumentChunkConfig.MaxCharacters > 0 {
		if err := c.DocumentChunkConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Validate 检查 OSS 文档存储所需的 Bucket、访问域名和 AccessKey 配置。
func (c OSSConfig) Validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return fmt.Errorf("ossConfig.endpoint is required")
	}
	if strings.TrimSpace(c.Bucket) == "" {
		return fmt.Errorf("ossConfig.bucket is required")
	}
	if strings.TrimSpace(c.PublicEndpoint) == "" {
		return fmt.Errorf("ossConfig.publicEndpoint is required")
	}
	if strings.TrimSpace(c.AccessKeyID) == "" {
		return fmt.Errorf("ossConfig.accessKeyId is required")
	}
	if strings.TrimSpace(c.AccessKeySecret) == "" {
		return fmt.Errorf("ossConfig.accessKeySecret is required")
	}
	return nil
}

// 不建立网络连接、不校验 Topic 存在性，也不验证每个 Broker 的完整地址格式。
// Validate 校验 RAG 文档独立 Topic 和消费组，防止与聊天消息混用。
func (c RAGDocumentKafkaConfig) Validate() error {
	if len(c.Brokers) == 0 {
		return fmt.Errorf("ragDocumentKafkaConfig.brokers must contain at least one broker")
	}
	for i, broker := range c.Brokers {
		if strings.TrimSpace(broker) == "" {
			return fmt.Errorf("ragDocumentKafkaConfig.brokers[%d] is empty", i)
		}
	}
	if strings.TrimSpace(c.Topic) == "" {
		return fmt.Errorf("ragDocumentKafkaConfig.topic is required")
	}
	if strings.TrimSpace(c.ConsumerGroup) == "" {
		return fmt.Errorf("ragDocumentKafkaConfig.consumerGroup is required")
	}
	if c.MinBytes < 0 || c.MaxBytes < 0 {
		return fmt.Errorf("ragDocumentKafkaConfig.minBytes and maxBytes must be non-negative")
	}
	if c.MinBytes > 0 && c.MaxBytes > 0 && c.MinBytes > c.MaxBytes {
		return fmt.Errorf("ragDocumentKafkaConfig.minBytes cannot exceed maxBytes")
	}
	return nil
}

func (c KafkaConfig) Validate() error {
	if len(c.Brokers) == 0 {
		return fmt.Errorf("kafkaConfig.brokers must contain at least one broker")
	}
	for i, broker := range c.Brokers {
		if strings.TrimSpace(broker) == "" {
			return fmt.Errorf("kafkaConfig.brokers[%d] is empty", i)
		}
	}
	if strings.TrimSpace(c.Topic) == "" {
		return fmt.Errorf("kafkaConfig.topic is required")
	}
	if strings.TrimSpace(c.ConsumerGroup) == "" {
		return fmt.Errorf("kafkaConfig.consumerGroup is required")
	}
	if c.MinBytes < 0 || c.MaxBytes < 0 {
		return fmt.Errorf("kafkaConfig.minBytes and maxBytes must be non-negative")
	}
	if c.MinBytes > 0 && c.MaxBytes > 0 && c.MinBytes > c.MaxBytes {
		return fmt.Errorf("kafkaConfig.minBytes cannot exceed maxBytes")
	}
	return nil
}

// validateServiceURL ?????????????? DNS?
func validateServiceURL(name, raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "\r\n 	") {
		return fmt.Errorf("%s must be a valid URL", name)
	}
	candidate := raw
	if !strings.Contains(candidate, "://") {
		candidate = "http://" + candidate
	}
	parsed, err := url.ParseRequestURI(candidate)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("%s must be a valid URL", name)
	}
	return nil
}

// validatePort 校验端口是否处于 1 到 65535，错误中包含对应配置键名便于定位。
func validatePort(name string, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535", name)
	}
	return nil
}

// IsLocalHost 识别字面值 localhost 或环回 IP；不做 DNS 解析，也不把通配监听地址当作环回地址。
func IsLocalHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
