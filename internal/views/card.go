package views

import (
	"fmt"
	"strings"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/lipgloss"
)

// CardStyle 卡片显示风格
type CardStyle int

const (
	CardStyleCompact  CardStyle = iota // 紧凑模式（单行）
	CardStyleNormal                    // 标准模式（三行）
	CardStyleDetailed                  // 详细模式（含描述预览）
)

// TaskCard 任务卡片渲染器
type TaskCard struct {
	task     *models.Task
	width    int
	style    CardStyle
	selected bool
	focused  bool
}

// NewTaskCard 创建新的任务卡片
func NewTaskCard(task *models.Task, width int) *TaskCard {
	return &TaskCard{
		task:     task,
		width:    width,
		style:    CardStyleNormal,
		selected: false,
		focused:  false,
	}
}

// SetSelected 设置选中状态
func (c *TaskCard) SetSelected(selected bool) {
	c.selected = selected
}

// SetFocused 设置聚焦状态
func (c *TaskCard) SetFocused(focused bool) {
	c.focused = focused
}

// SetStyle 设置卡片风格
func (c *TaskCard) SetStyle(style CardStyle) {
	c.style = style
}

// SetWidth 设置宽度
func (c *TaskCard) SetWidth(width int) {
	c.width = width
}

// Render 渲染卡片
func (c *TaskCard) Render() string {
	switch c.style {
	case CardStyleCompact:
		return c.renderCompact()
	case CardStyleDetailed:
		return c.renderDetailed()
	default:
		return c.renderNormal()
	}
}

// renderNormal 渲染标准模式（三行）
func (c *TaskCard) renderNormal() string {
	innerWidth := c.width - 4 // 减去边框和内边距
	if innerWidth < 10 {
		innerWidth = 10
	}

	// 第一行：标题
	title := truncateWithEllipsis(c.task.Title, innerWidth)
	titleStyle := CardTitleStyle
	if c.selected {
		titleStyle = CardTitleSelectedStyle
	}
	titleLine := titleStyle.Render(title)

	// 第二行：状态标签 + 优先级标签
	statusTag := c.renderStatusTag()
	priorityTag := c.renderPriorityTag()
	tagsLine := lipgloss.JoinHorizontal(lipgloss.Left, statusTag, priorityTag)

	// 第三行：更新日期
	dateLine := CardDateStyle.Render(fmt.Sprintf("更新于 %s", c.task.UpdatedAt))

	// 组合内容
	content := lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		tagsLine,
		dateLine,
	)

	// 容器样式
	boxStyle := CardBorderStyle
	if c.selected {
		boxStyle = CardSelectedBorderStyle
	}

	return boxStyle.Width(c.width).Render(content)
}

// renderCompact 渲染紧凑模式（单行）
func (c *TaskCard) renderCompact() string {
	innerWidth := c.width - 4
	if innerWidth < 10 {
		innerWidth = 10
	}

	// 状态图标
	statusIcon := c.renderStatusIcon()

	// 优先级图标
	priorityIcon := c.renderPriorityIcon()

	// 标题（截断）
	title := c.task.Title
	maxTitleLen := innerWidth - 20 // 为状态、优先级和日期留出空间
	if maxTitleLen < 4 {
		maxTitleLen = 4
	}
	if runeLen(title) > maxTitleLen {
		title = truncateWithEllipsis(title, maxTitleLen)
	}

	// 更新日期
	date := c.task.UpdatedAt

	// 使用固定宽度格式化，与表头对齐
	line := fmt.Sprintf("%-4s %-4s %-30s %-12s", statusIcon, priorityIcon, title, date)

	if c.selected {
		return SelectedStyle.Width(c.width - 2).Render(line)
	}

	// 未选中状态也需要设置宽度，保持布局一致
	return lipgloss.NewStyle().Width(c.width - 2).Render(line)
}

// renderDetailed 渲染详细模式（含描述预览）
func (c *TaskCard) renderDetailed() string {
	innerWidth := c.width - 4
	if innerWidth < 10 {
		innerWidth = 10
	}

	// 第一行：标题
	title := truncateWithEllipsis(c.task.Title, innerWidth)
	titleStyle := CardTitleStyle
	if c.selected {
		titleStyle = CardTitleSelectedStyle
	}
	titleLine := titleStyle.Render(title)

	// 第二行：状态标签 + 优先级标签
	statusTag := c.renderStatusTag()
	priorityTag := c.renderPriorityTag()
	tagsLine := lipgloss.JoinHorizontal(lipgloss.Left, statusTag, priorityTag)

	// 第三行：描述预览（如果有）
	var descLine string
	if c.task.Description != "" {
		desc := strings.ReplaceAll(c.task.Description, "\n", " ")
		desc = truncateWithEllipsis(desc, innerWidth)
		descLine = lipgloss.NewStyle().
			Foreground(DimColor).
			Render(desc)
	} else {
		descLine = lipgloss.NewStyle().
			Foreground(DimColor).
			Italic(true).
			Render("无描述")
	}

	// 第四行：更新日期
	dateLine := CardDateStyle.Render(fmt.Sprintf("更新于 %s", c.task.UpdatedAt))

	// 组合内容
	content := lipgloss.JoinVertical(lipgloss.Left,
		titleLine,
		tagsLine,
		descLine,
		dateLine,
	)

	// 容器样式
	boxStyle := CardBorderStyle
	if c.selected {
		boxStyle = CardSelectedBorderStyle
	}

	return boxStyle.Width(c.width).Render(content)
}

// renderStatusTag 渲染状态标签
func (c *TaskCard) renderStatusTag() string {
	var text string
	var style lipgloss.Style

	switch c.task.Status {
	case models.StatusTodo:
		text = "TODO"
		style = CardTagStyle.Foreground(lipgloss.Color("0")).Background(StatusTodoColor)
	case models.StatusInProgress:
		text = "进行中"
		style = CardTagStyle.Foreground(lipgloss.Color("0")).Background(StatusInProgressColor)
	case models.StatusDone:
		text = "完成"
		style = CardTagStyle.Foreground(lipgloss.Color("0")).Background(StatusDoneColor)
	default:
		text = string(c.task.Status)
		style = CardTagStyle
	}

	icon := c.task.StatusIcon()
	return style.Render(fmt.Sprintf("%s %s", icon, text))
}

// renderPriorityTag 渲染优先级标签
func (c *TaskCard) renderPriorityTag() string {
	var text string
	var style lipgloss.Style

	switch c.task.Priority {
	case models.PriorityHigh:
		text = "高"
		style = CardTagStyle.Foreground(lipgloss.Color("0")).Background(PriorityHighColor)
	case models.PriorityMedium:
		text = "中"
		style = CardTagStyle.Foreground(lipgloss.Color("0")).Background(PriorityMediumColor)
	case models.PriorityLow:
		text = "低"
		style = CardTagStyle.Foreground(lipgloss.Color("0")).Background(PriorityLowColor)
	default:
		text = string(c.task.Priority)
		style = CardTagStyle
	}

	icon := c.task.PriorityIcon()
	return style.Render(fmt.Sprintf("%s %s", icon, text))
}

// renderStatusIcon 渲染状态图标
func (c *TaskCard) renderStatusIcon() string {
	var style lipgloss.Style
	switch c.task.Status {
	case models.StatusTodo:
		style = StatusTodoStyle
	case models.StatusInProgress:
		style = StatusInProgressStyle
	case models.StatusDone:
		style = StatusDoneStyle
	default:
		style = lipgloss.NewStyle()
	}
	return style.Render(c.task.StatusIcon())
}

// renderPriorityIcon 渲染优先级图标
func (c *TaskCard) renderPriorityIcon() string {
	var style lipgloss.Style
	switch c.task.Priority {
	case models.PriorityHigh:
		style = PriorityHighStyle
	case models.PriorityMedium:
		style = PriorityMediumStyle
	case models.PriorityLow:
		style = PriorityLowStyle
	default:
		style = lipgloss.NewStyle()
	}
	return style.Render(c.task.PriorityIcon())
}

// GetHeight 获取卡片高度
func (c *TaskCard) GetHeight() int {
	switch c.style {
	case CardStyleCompact:
		return 1
	case CardStyleDetailed:
		return 5 // 标题 + 标签 + 描述 + 日期 + 边框
	default:
		return 4 // 标题 + 标签 + 日期 + 边框
	}
}

func runeLen(s string) int {
	return len([]rune(s))
}

func truncateWithEllipsis(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}
