// Package aihelper 封装模型适配、会话消息和助手管理；外部持久化能力通过回调注入。
package aihelper

import (
	"context"
	"sync"
)

var ctx = context.Background()

// AIHelperManager 按用户和会话管理助手，以读写锁保护索引和保存回调。
// 该锁不把一次模型调用变成会话事务，也不协调多个后端实例的内存状态。
type AIHelperManager struct {
	helpers      map[string]map[string]*AIHelper
	mu           sync.RWMutex
	messageSaver MessageSaver
}

// NewAIHelperManager 创建独立的助手管理器，可选保存回调只取第一个。
// 助手按用户名、会话 ID 两级索引，管理器本身不查询数据库或校验会话归属。
func NewAIHelperManager(saveFuncs ...MessageSaver) *AIHelperManager {
	var saver MessageSaver
	if len(saveFuncs) > 0 {
		saver = saveFuncs[0]
	}
	return &AIHelperManager{
		helpers:      make(map[string]map[string]*AIHelper),
		messageSaver: saver,
	}
}

// SetMessageSaver 更新管理器和已创建助手的保存回调，使新旧会话使用同一保存入口。
// 更新期间持有管理器写锁；回调实际执行发生在助手的消息处理流程中。
func (m *AIHelperManager) SetMessageSaver(saver MessageSaver) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messageSaver = saver
	for _, userHelpers := range m.helpers {
		for _, helper := range userHelpers {
			helper.SetMessageSaver(saver)
		}
	}
}

// GetOrCreateAIHelper 在写锁内查找或创建助手，避免同一用户会话被并发重复创建。
// 已存在时直接复用，忽略本次 modelType 和 config，因此不会自动切换会话模型。
// 新建时使用包级 Background 上下文，当前不会继承 HTTP 请求的取消信号。
func (m *AIHelperManager) GetOrCreateAIHelper(userName string, sessionID string, modelType string, config map[string]interface{}) (*AIHelper, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	userHelpers, exists := m.helpers[userName]
	if !exists {
		userHelpers = make(map[string]*AIHelper)
		m.helpers[userName] = userHelpers
	}
	if helper, exists := userHelpers[sessionID]; exists {
		return helper, nil
	}

	factory := GetGlobalFactory()
	helper, err := factory.CreateAIHelper(ctx, modelType, sessionID, config, m.messageSaver)
	if err != nil {
		return nil, err
	}
	userHelpers[sessionID] = helper
	return helper, nil
}

// GetAIHelper 只查询内存中的指定用户会话，不存在时返回 false，不自动创建助手。
func (m *AIHelperManager) GetAIHelper(userName string, sessionID string) (*AIHelper, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	userHelpers, exists := m.helpers[userName]
	if !exists {
		return nil, false
	}
	helper, exists := userHelpers[sessionID]
	return helper, exists
}

// RemoveAIHelper 从内存移除会话，并清理空的用户索引。
// 此操作不删除 MySQL 历史、不发送删除事件，也不负责释放模型内部资源。
func (m *AIHelperManager) RemoveAIHelper(userName string, sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	userHelpers, exists := m.helpers[userName]
	if !exists {
		return
	}
	delete(userHelpers, sessionID)
	if len(userHelpers) == 0 {
		delete(m.helpers, userName)
	}
}

// GetUserSessions 返回该用户内存中已有的会话 ID；无会话时返回空切片。
// 遍历 map 不保证顺序，调用方不能将结果当作按创建时间排序的会话列表。
func (m *AIHelperManager) GetUserSessions(userName string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	userHelpers, exists := m.helpers[userName]
	if !exists {
		return []string{}
	}
	sessionIDs := make([]string, 0, len(userHelpers))
	for sessionID := range userHelpers {
		sessionIDs = append(sessionIDs, sessionID)
	}
	return sessionIDs
}

var (
	globalManager *AIHelperManager
	once          sync.Once
)

// GetGlobalManager 延迟创建并返回进程共享的助手管理器；会话状态仍仅保存在本进程内存中。
func GetGlobalManager() *AIHelperManager {
	once.Do(func() {
		globalManager = NewAIHelperManager()
	})
	return globalManager
}
