package aihelper

import (
	"context"
	"fmt"
	"sync"

	"DocMind/model"
	"DocMind/utils"
)

// MessageSaver 负责将会话消息持久化到外部存储。
type MessageSaver func(context.Context, *model.Message) error

// AIHelper 管理单个会话的模型、消息历史和持久化回调。
type AIHelper struct {
	model     AIModel
	messages  []*model.Message
	mu        sync.RWMutex
	SessionID string
	saveFunc  MessageSaver
}

// NewAIHelper 创建会话助手；恢复历史时可省略保存回调。
func NewAIHelper(model_ AIModel, sessionID string, saveFuncs ...MessageSaver) *AIHelper {
	var saveFunc MessageSaver
	if len(saveFuncs) > 0 {
		saveFunc = saveFuncs[0]
	}
	return &AIHelper{
		model:     model_,
		messages:  make([]*model.Message, 0),
		SessionID: sessionID,
		saveFunc:  saveFunc,
	}
}

// addMessage 追加消息，并按需通过注入的回调持久化。
func (a *AIHelper) addMessage(ctx context.Context, content string, userName string, isUser bool, save bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	message := &model.Message{
		SessionID: a.SessionID,
		Content:   content,
		UserName:  userName,
		IsUser:    isUser,
	}

	a.mu.Lock()
	a.messages = append(a.messages, message)
	saver := a.saveFunc
	a.mu.Unlock()

	if !save {
		return nil
	}
	if saver == nil {
		return fmt.Errorf("message saver is not configured")
	}
	if err := saver(ctx, message); err != nil {
		return fmt.Errorf("save message: %w", err)
	}
	return nil
}

// AddMessage 使用后台上下文追加消息，请求内代码应使用生成接口。
func (a *AIHelper) AddMessage(content string, userName string, isUser bool, save bool) error {
	return a.addMessage(context.Background(), content, userName, isUser, save)
}

// SetMessageSaver 替换后续消息使用的持久化回调。
func (a *AIHelper) SetMessageSaver(saveFunc MessageSaver) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.saveFunc = saveFunc
}

// SetSaveFunc 兼容旧回调签名，内部转换为上下文版本。
func (a *AIHelper) SetSaveFunc(saveFunc func(*model.Message) (*model.Message, error)) {
	if saveFunc == nil {
		a.SetMessageSaver(nil)
		return
	}
	a.SetMessageSaver(func(_ context.Context, message *model.Message) error {
		_, err := saveFunc(message)
		return err
	})
}

// GetMessages 返回会话历史快照，避免调用方持有内部切片。
func (a *AIHelper) GetMessages() []*model.Message {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]*model.Message, len(a.messages))
	copy(out, a.messages)
	return out
}

// GenerateResponse 同步生成并持久化用户与助手消息。
func (a *AIHelper) GenerateResponse(userName string, ctx context.Context, userQuestion string) (*model.Message, error) {
	if err := a.addMessage(ctx, userQuestion, userName, true, true); err != nil {
		return nil, fmt.Errorf("persist user message: %w", err)
	}

	a.mu.RLock()
	messages := utils.ConvertToSchemaMessages(a.messages)
	a.mu.RUnlock()

	schemaMessage, err := a.model.GenerateResponse(ctx, messages)
	if err != nil {
		return nil, err
	}
	modelMessage := utils.ConvertToModelMessage(a.SessionID, userName, schemaMessage)
	if err := a.addMessage(ctx, modelMessage.Content, userName, false, true); err != nil {
		return nil, fmt.Errorf("persist assistant message: %w", err)
	}
	return modelMessage, nil
}

// StreamResponse 流式生成回答，完成后持久化助手消息。
func (a *AIHelper) StreamResponse(userName string, ctx context.Context, cb StreamCallback, userQuestion string) (*model.Message, error) {
	if err := a.addMessage(ctx, userQuestion, userName, true, true); err != nil {
		return nil, fmt.Errorf("persist user message: %w", err)
	}

	a.mu.RLock()
	messages := utils.ConvertToSchemaMessages(a.messages)
	a.mu.RUnlock()

	content, err := a.model.StreamResponse(ctx, messages, cb)
	if err != nil {
		return nil, err
	}
	modelMessage := &model.Message{
		SessionID: a.SessionID,
		UserName:  userName,
		Content:   content,
		IsUser:    false,
	}
	if err := a.addMessage(ctx, modelMessage.Content, userName, false, true); err != nil {
		return nil, fmt.Errorf("persist assistant message: %w", err)
	}
	return modelMessage, nil
}

// SetDocumentIDs 更新当前请求的 RAG 文档范围。
func (a *AIHelper) SetDocumentIDs(documentIDs []string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if scopedModel, ok := a.model.(DocumentScopedModel); ok {
		scopedModel.SetDocumentIDs(documentIDs)
	}
}

// GetModelType 返回助手当前模型类型。
func (a *AIHelper) GetModelType() string {
	return a.model.GetModelType()
}
