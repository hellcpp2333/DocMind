package aihelper

import (
	"context"
	"fmt"
	"sync"
)

// ModelCreator 是模型构造函数的统一签名，接收上下文和模型特定参数，返回模型或错误。
// 参数名及类型由对应创建函数校验；该参数表不是 TOML 配置对象。
type ModelCreator func(ctx context.Context, config map[string]interface{}) (AIModel, error)

// AIModelFactory 保存模型创建规则，将类型选择和对象构造集中在同一入口。
// 内置类型："1" 为 OpenAI 兼容模型，"2" 为 RAG，"3" 为 MCP，"4" 为 Ollama。
type AIModelFactory struct {
	creators map[string]ModelCreator
}

var (
	globalFactory *AIModelFactory
	factoryOnce   sync.Once
)

// GetGlobalFactory 返回进程内共享的模型工厂，并通过 sync.Once 仅注册一次内置模型。
// 共享的是创建规则，不是模型实例；每次创建助手仍会构造对应的模型对象。
func GetGlobalFactory() *AIModelFactory {
	factoryOnce.Do(func() {
		globalFactory = &AIModelFactory{creators: make(map[string]ModelCreator)}
		globalFactory.registerCreators()
	})
	return globalFactory
}

// registerCreators 建立模型类型与构造函数的映射，此处注册函数但不立即调用模型服务。
// RAG、MCP 需要 username；Ollama 还需要 modelName。具体模型的密钥由构造函数读取配置文件。
func (f *AIModelFactory) registerCreators() {
	f.creators["1"] = func(ctx context.Context, config map[string]interface{}) (AIModel, error) {
		return NewOpenAIModel(ctx)
	}
	f.creators["2"] = func(ctx context.Context, config map[string]interface{}) (AIModel, error) {
		username, ok := config["username"].(string)
		if !ok {
			return nil, fmt.Errorf("RAG model requires username")
		}
		documentIDs, _ := config["documentIDs"].([]string)
		return NewRAGModel(ctx, username, documentIDs)
	}
	f.creators["3"] = func(ctx context.Context, config map[string]interface{}) (AIModel, error) {
		username, ok := config["username"].(string)
		if !ok {
			return nil, fmt.Errorf("MCP model requires username")
		}
		return NewMCPModel(ctx, username)
	}
	f.creators["4"] = func(ctx context.Context, config map[string]interface{}) (AIModel, error) {
		baseURL, _ := config["baseURL"].(string)
		modelName, ok := config["modelName"].(string)
		if !ok {
			return nil, fmt.Errorf("Ollama model requires modelName")
		}
		return NewOllamaModel(ctx, baseURL, modelName)
	}
}

// CreateAIModel 按模型类型查找并执行构造函数，将未知类型或构造错误返回给调用方。
// 返回统一的 AIModel 接口，使会话逻辑无需依赖某一种模型实现。
func (f *AIModelFactory) CreateAIModel(ctx context.Context, modelType string, config map[string]interface{}) (AIModel, error) {
	creator, ok := f.creators[modelType]
	if !ok {
		return nil, fmt.Errorf("unsupported model type: %s", modelType)
	}
	return creator(ctx, config)
}

// CreateAIHelper 先创建模型，再组装会话助手；sessionID 决定新消息所属的会话。
// 可选保存回调只使用第一个，省略时仅允许无需持久化的历史恢复等操作。
func (f *AIModelFactory) CreateAIHelper(ctx context.Context, modelType string, sessionID string, config map[string]interface{}, saveFuncs ...MessageSaver) (*AIHelper, error) {
	model, err := f.CreateAIModel(ctx, modelType, config)
	if err != nil {
		return nil, err
	}
	return NewAIHelper(model, sessionID, saveFuncs...), nil
}

// RegisterModel 添加或替换某个模型类型的创建函数；传入 nil 时保持原注册项不变。
// 注册表未加锁，扩展注册应在服务接收并发请求前完成。
func (f *AIModelFactory) RegisterModel(modelType string, creator ModelCreator) {
	if creator == nil {
		return
	}
	f.creators[modelType] = creator
}
