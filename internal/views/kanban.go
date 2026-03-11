package views

import (
	"fmt"
	"strings"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/lipgloss"
)

// KanbanView 看板视图
type KanbanView struct {
	tasks       []*models.Task
	width       int
	height      int
	selectedID  int // 选中的任务索引
	focusColumn int // 当前聚焦的列 (0=TODO, 1=IN_PROGRESS, 2=DONE)
}

// NewKanbanView 创建新的看板视图
func NewKanbanView(tasks []*models.Task) *KanbanView {
	return &KanbanView{
		tasks:       tasks,
		selectedID:  0,
		focusColumn: 0,
	}
}

// SetSize 设置视图尺寸
func (k *KanbanView) SetSize(width, height int) {
	k.width = width
	k.height = height
}

// SetTasks 设置任务列表
func (k *KanbanView) SetTasks(tasks []*models.Task) {
	k.tasks = tasks
}

// SetFocusColumn 设置聚焦的列
func (k *KanbanView) SetFocusColumn(col int) {
	if col >= 0 && col <= 2 {
		k.focusColumn = col
	}
}

// GetFocusColumn 获取当前聚焦的列
func (k *KanbanView) GetFocusColumn() int {
	return k.focusColumn
}

// MoveLeft 向左移动聚焦
func (k *KanbanView) MoveLeft() {
	if k.focusColumn > 0 {
		k.focusColumn--
		k.selectedID = 0
	}
}

// MoveRight 向右移动聚焦
func (k *KanbanView) MoveRight() {
	if k.focusColumn < 2 {
		k.focusColumn++
		k.selectedID = 0
	}
}

// MoveUp 向上移动选择
func (k *KanbanView) MoveUp() {
	tasks := k.getTasksByColumn(k.focusColumn)
	if len(tasks) > 0 && k.selectedID > 0 {
		k.selectedID--
	}
}

// MoveDown 向下移动选择
func (k *KanbanView) MoveDown() {
	tasks := k.getTasksByColumn(k.focusColumn)
	if len(tasks) > 0 && k.selectedID < len(tasks)-1 {
		k.selectedID++
	}
}

// GetSelectedTask 获取当前选中的任务
func (k *KanbanView) GetSelectedTask() *models.Task {
	tasks := k.getTasksByColumn(k.focusColumn)
	if len(tasks) > 0 && k.selectedID < len(tasks) {
		return tasks[k.selectedID]
	}
	return nil
}

// getTasksByColumn 按状态获取任务
func (k *KanbanView) getTasksByColumn(col int) []*models.Task {
	var status models.Status
	switch col {
	case 0:
		status = models.StatusTodo
	case 1:
		status = models.StatusInProgress
	case 2:
		status = models.StatusDone
	default:
		status = models.StatusTodo
	}

	var result []*models.Task
	for _, task := range k.tasks {
		if task.Status == status {
			result = append(result, task)
		}
	}
	return result
}

// Render 渲染看板视图
func (k *KanbanView) Render() string {
	if k.width == 0 {
		k.width = 80
	}

	// 计算每列宽度
	colWidth := (k.width - 4) / 3 // 减去边距，平均分配

	// 渲染三列
	todoCol := k.renderColumn("TODO", models.StatusTodo, 0, colWidth)
	inProgressCol := k.renderColumn("IN PROGRESS", models.StatusInProgress, 1, colWidth)
	doneCol := k.renderColumn("DONE", models.StatusDone, 2, colWidth)

	// 水平合并三列
	return lipgloss.JoinHorizontal(lipgloss.Top, todoCol, inProgressCol, doneCol)
}

// renderColumn 渲染单列
func (k *KanbanView) renderColumn(title string, status models.Status, colIndex int, width int) string {
	var content strings.Builder

	// 列标题
	var titleStyle lipgloss.Style
	switch status {
	case models.StatusTodo:
		titleStyle = ColumnTitleStyle.Foreground(StatusTodoColor)
	case models.StatusInProgress:
		titleStyle = ColumnTitleStyle.Foreground(StatusInProgressColor)
	case models.StatusDone:
		titleStyle = ColumnTitleStyle.Foreground(StatusDoneColor)
	}

	// 获取该列的任务
	tasks := k.getTasksByColumn(colIndex)

	// 列容器样式
	isFocused := colIndex == k.focusColumn
	borderColor := BorderColor
	if isFocused {
		borderColor = PrimaryColor
	}

	// 每个卡片约 5 行高度，计算可显示的卡片数
	cardHeight := 5
	maxVisibleCards := (k.height - 8) / cardHeight
	if maxVisibleCards < 1 {
		maxVisibleCards = 1
	}

	// 限制渲染的卡片数量
	visibleTasks := tasks
	if len(tasks) > maxVisibleCards {
		visibleTasks = tasks[:maxVisibleCards]
	}

	// 渲染标题（包含任务计数）
	titleText := fmt.Sprintf("%s (%d)", title, len(tasks))
	content.WriteString(titleStyle.Width(width).Render(titleText))
	content.WriteString("\n")

	// 渲染分隔线
	separator := lipgloss.NewStyle().
		Foreground(BorderColor).
		Render(strings.Repeat("─", width-2))
	content.WriteString(separator)
	content.WriteString("\n\n")

	// 渲染任务卡片
	for i, task := range visibleTasks {
		isSelected := colIndex == k.focusColumn && i == k.selectedID
		card := k.renderTaskCard(task, isSelected, width-4)
		content.WriteString(card)
		content.WriteString("\n")
	}

	// 如果没有任务，显示提示
	if len(tasks) == 0 {
		emptyText := lipgloss.NewStyle().
			Foreground(DimColor).
			Italic(true).
			Render("  暂无任务")
		content.WriteString(emptyText)
	} else if len(tasks) > maxVisibleCards {
		moreText := lipgloss.NewStyle().
			Foreground(DimColor).
			Render(fmt.Sprintf("  ... 还有 %d 个", len(tasks)-maxVisibleCards))
		content.WriteString(moreText)
	}

	columnStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(borderColor).
		Padding(1, 1).
		Width(width).
		Height(k.height - 4)

	return columnStyle.Render(content.String())
}

// renderTaskCard 渲染任务卡片
func (k *KanbanView) renderTaskCard(task *models.Task, isSelected bool, width int) string {
	// 使用 TaskCard 组件
	card := NewTaskCard(task, width)
	card.SetStyle(CardStyleNormal)
	card.SetSelected(isSelected)
	card.SetFocused(k.focusColumn == k.getColumnIndex(task.Status))

	return card.Render()
}

// getColumnIndex 获取状态对应的列索引
func (k *KanbanView) getColumnIndex(status models.Status) int {
	switch status {
	case models.StatusTodo:
		return 0
	case models.StatusInProgress:
		return 1
	case models.StatusDone:
		return 2
	default:
		return 0
	}
}

// GetStats 获取统计信息
func (k *KanbanView) GetStats() string {
	todoCount := len(k.getTasksByColumn(0))
	inProgressCount := len(k.getTasksByColumn(1))
	doneCount := len(k.getTasksByColumn(2))
	total := todoCount + inProgressCount + doneCount

	return fmt.Sprintf("总计: %d | %s %d | %s %d | %s %d",
		total,
		StatusTodoStyle.Render("○"), todoCount,
		StatusInProgressStyle.Render("◐"), inProgressCount,
		StatusDoneStyle.Render("●"), doneCount,
	)
}
