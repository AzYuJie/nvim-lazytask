package views

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/lipgloss"
)

// TimelineView 时间线视图
type TimelineView struct {
	tasks      []*models.Task
	width      int
	height     int
	selectedID int // 选中的任务索引
	scrollY    int // 垂直滚动位置
}

// NewTimelineView 创建新的时间线视图
func NewTimelineView(tasks []*models.Task) *TimelineView {
	return &TimelineView{
		tasks:      tasks,
		selectedID: 0,
		scrollY:    0,
	}
}

// SetSize 设置视图尺寸
func (t *TimelineView) SetSize(width, height int) {
	t.width = width
	t.height = height
}

// SetTasks 设置任务列表
func (t *TimelineView) SetTasks(tasks []*models.Task) {
	t.tasks = tasks
	if len(t.tasks) == 0 {
		t.selectedID = 0
		t.scrollY = 0
		return
	}
	if t.selectedID >= len(t.tasks) {
		t.selectedID = len(t.tasks) - 1
	}
}

// MoveUp 向上移动选择
func (t *TimelineView) MoveUp() {
	sorted := t.getSortedIndexes()
	pos := t.getSelectedPos(sorted)
	if pos > 0 {
		t.selectedID = sorted[pos-1]
		t.adjustScroll()
	}
}

// MoveDown 向下移动选择
func (t *TimelineView) MoveDown() {
	sorted := t.getSortedIndexes()
	pos := t.getSelectedPos(sorted)
	if pos < len(sorted)-1 {
		t.selectedID = sorted[pos+1]
		t.adjustScroll()
	}
}

// adjustScroll 调整滚动位置以确保选中项可见
func (t *TimelineView) adjustScroll() {
	sorted := t.getSortedIndexes()
	pos := t.getSelectedPos(sorted)

	// 每个卡片占用 5 行（4 行内容 + 1 行间距）
	cardHeight := 5
	visibleCards := (t.height - 6) / cardHeight
	if visibleCards < 1 {
		visibleCards = 1
	}

	if pos < t.scrollY {
		t.scrollY = pos
	}
	if pos >= t.scrollY+visibleCards {
		t.scrollY = pos - visibleCards + 1
	}
}

// GetSelectedTask 获取当前选中的任务
func (t *TimelineView) GetSelectedTask() *models.Task {
	if len(t.tasks) > 0 && t.selectedID >= 0 && t.selectedID < len(t.tasks) {
		return t.tasks[t.selectedID]
	}
	return nil
}

// GetSelectedTaskIndex 获取当前选中任务的索引
func (t *TimelineView) GetSelectedTaskIndex() int {
	return t.selectedID
}

// Render 渲染时间线视图
func (t *TimelineView) Render() string {
	if t.width == 0 {
		t.width = 80
	}

	var content strings.Builder

	// 标题
	title := TitleStyle.Render("任务列表")
	content.WriteString(title)
	content.WriteString("\n")

	// 分隔线
	separator := lipgloss.NewStyle().
		Foreground(BorderColor).
		Render(strings.Repeat("─", t.width-4))
	content.WriteString(separator)
	content.WriteString("\n\n")

	// 如果没有任务
	if len(t.tasks) == 0 {
		emptyText := lipgloss.NewStyle().
			Foreground(DimColor).
			Italic(true).
			Render("暂无任务，按 n 创建新任务")
		content.WriteString(emptyText)
	} else {
		sorted := t.getSortedIndexes()

		// 计算可见范围
		cardHeight := 5 // 卡片高度 + 间距
		visibleCards := (t.height - 8) / cardHeight
		if visibleCards < 1 {
			visibleCards = 1
		}

		startIdx := t.scrollY
		endIdx := t.scrollY + visibleCards
		if endIdx > len(sorted) {
			endIdx = len(sorted)
		}
		if startIdx < 0 {
			startIdx = 0
		}
		if startIdx > endIdx {
			startIdx = endIdx
		}

		// 渲染可见任务
		for i := startIdx; i < endIdx; i++ {
			taskIndex := sorted[i]
			task := t.tasks[taskIndex]
			isSelected := taskIndex == t.selectedID

			// 使用 TaskCard 渲染
			card := NewTaskCard(task, t.width-6)
			card.SetStyle(CardStyleNormal)
			card.SetSelected(isSelected)

			content.WriteString(card.Render())
			content.WriteString("\n")
		}

		// 滚动提示
		if len(sorted) > visibleCards {
			scrollInfo := fmt.Sprintf("显示 %d-%d / %d", startIdx+1, endIdx, len(sorted))
			content.WriteString("\n")
			content.WriteString(lipgloss.NewStyle().
				Foreground(DimColor).
				Render(scrollInfo))
		}
	}

	// 容器样式
	containerStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(BorderColor).
		Padding(1, 2).
		Width(t.width).
		Height(t.height - 2)

	return containerStyle.Render(content.String())
}

func (t *TimelineView) getSortedIndexes() []int {
	indexes := make([]int, 0, len(t.tasks))
	for i := range t.tasks {
		indexes = append(indexes, i)
	}

	// 按更新时间排序（最新的在前）
	sort.Slice(indexes, func(i, j int) bool {
		return t.tasks[indexes[i]].UpdatedAt > t.tasks[indexes[j]].UpdatedAt
	})

	return indexes
}

func (t *TimelineView) getSelectedPos(sortedIndexes []int) int {
	for pos, idx := range sortedIndexes {
		if idx == t.selectedID {
			return pos
		}
	}
	return 0
}
