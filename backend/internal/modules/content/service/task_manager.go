package service

import (
	"errors"
	"sync"
	"time"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusProcessing TaskStatus = "processing"
	StatusSuccess    TaskStatus = "success"
	StatusFailed     TaskStatus = "failed"
)

type TaskResult struct {
	ID        string      `json:"id"`
	Status    TaskStatus  `json:"status"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
}

type TaskManager struct {
	mu        sync.RWMutex
	tasks     map[string]*TaskResult
	userLocks map[uint]string // 记录用户当前是否有正在运行的任务 (userID -> taskID)
}

var GlobalTaskManager = &TaskManager{
	tasks:     make(map[string]*TaskResult),
	userLocks: make(map[uint]string),
}

// CreateTask 尝试为用户创建新任务，如果用户已有任务在跑则拦截
func (m *TaskManager) CreateTask(userID uint, taskID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// ⬇️ 核心拦截逻辑：检查该用户是否有未完成的任务
	if existingTaskID, ok := m.userLocks[userID]; ok {
		if t, exists := m.tasks[existingTaskID]; exists {
			// 如果任务还在排队或处理中，拒绝新请求
			if t.Status == StatusPending || t.Status == StatusProcessing {
				return errors.New("您有正在生成的短文，请稍候再试")
			}
		}
	}

	m.tasks[taskID] = &TaskResult{
		ID:        taskID,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}
	m.userLocks[userID] = taskID
	return nil
}

func (m *TaskManager) UpdateTask(taskID string, status TaskStatus, data interface{}, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tasks[taskID]; ok {
		t.Status = status
		t.Data = data
		t.Error = errMsg
	}
}

func (m *TaskManager) GetTask(taskID string) (*TaskResult, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[taskID]
	return t, ok
}
