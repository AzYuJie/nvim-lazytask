package models

import (
	"fmt"
	"strings"
	"time"
)

// Status 任务状态
type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// Priority 任务优先级
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

// Task 任务结构体
type Task struct {
	Title       string   `yaml:"title"`
	Status      Status   `yaml:"status"`
	Priority    Priority `yaml:"priority,omitempty"`
	CreatedAt   string   `yaml:"created_at"`
	UpdatedAt   string   `yaml:"updated_at"`
	Description string   `yaml:"-"`
}

// NewTask 创建新任务
func NewTask(title string) *Task {
	now := time.Now().Format("2006-01-02")
	return &Task{
		Title:       title,
		Status:      StatusTodo,
		Priority:    PriorityMedium,
		CreatedAt:   now,
		UpdatedAt:   now,
		Description: "",
	}
}

// UpdateTime 更新时间戳
func (t *Task) UpdateTime() {
	t.UpdatedAt = time.Now().Format("2006-01-02")
}

// CycleStatus 循环切换状态
func (t *Task) CycleStatus() {
	switch t.Status {
	case StatusTodo:
		t.Status = StatusInProgress
	case StatusInProgress:
		t.Status = StatusDone
	case StatusDone:
		t.Status = StatusTodo
	default:
		t.Status = StatusTodo
	}
	t.UpdateTime()
}

// CyclePriority 循环切换优先级
func (t *Task) CyclePriority() {
	switch t.Priority {
	case PriorityLow:
		t.Priority = PriorityMedium
	case PriorityMedium:
		t.Priority = PriorityHigh
	case PriorityHigh:
		t.Priority = PriorityLow
	default:
		t.Priority = PriorityMedium
	}
	t.UpdateTime()
}

// ToYAMLFrontMatter 将任务转换为 YAML front matter 格式
func (t *Task) ToYAMLFrontMatter() string {
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("title: %s\n", escapeYAMLString(t.Title)))
	sb.WriteString(fmt.Sprintf("status: %s\n", t.Status))
	if t.Priority != "" {
		sb.WriteString(fmt.Sprintf("priority: %s\n", t.Priority))
	}
	sb.WriteString(fmt.Sprintf("created_at: %s\n", t.CreatedAt))
	sb.WriteString(fmt.Sprintf("updated_at: %s\n", t.UpdatedAt))
	sb.WriteString("---\n")
	if t.Description != "" {
		sb.WriteString("\n")
		sb.WriteString(t.Description)
		sb.WriteString("\n")
	}
	return sb.String()
}

// escapeYAMLString 转义 YAML 字符串中的特殊字符
func escapeYAMLString(s string) string {
	if strings.ContainsAny(s, ":\"'\\n") {
		return fmt.Sprintf("%q", s)
	}
	return s
}

// StatusIcon 获取状态图标
func (t *Task) StatusIcon() string {
	switch t.Status {
	case StatusTodo:
		return "○"
	case StatusInProgress:
		return "◐"
	case StatusDone:
		return "●"
	default:
		return "○"
	}
}

// PriorityIcon 获取优先级图标
func (t *Task) PriorityIcon() string {
	switch t.Priority {
	case PriorityHigh:
		return "▲"
	case PriorityMedium:
		return "●"
	case PriorityLow:
		return "▼"
	default:
		return "●"
	}
}
