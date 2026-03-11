package views

import (
	"fmt"
	"strings"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/lipgloss"
)

// DetailView 任务详情视图
type DetailView struct {
	task   *models.Task
	width  int
	height int
}

// NewDetailView 创建新的详情视图
func NewDetailView(task *models.Task) *DetailView {
	return &DetailView{
		task: task,
	}
}

// SetSize 设置视图尺寸
func (d *DetailView) SetSize(width, height int) {
	d.width = width
	d.height = height
}

// SetTask 设置要显示的任务
func (d *DetailView) SetTask(task *models.Task) {
	d.task = task
}

// Render 渲染详情视图
func (d *DetailView) Render() string {
	if d.task == nil {
		return d.renderEmpty()
	}

	if d.width == 0 {
		d.width = 60
	}

	contentWidth := d.width - 4 // 减去边框和内边距

	// 标题栏
	titleBar := PanelTitleBarStyle.
		Width(contentWidth).
		Render(" 任务详情 ")

	// 内容区域
	var fields []string

	// 标题字段
	fields = append(fields, d.renderField("标题", d.task.Title, FieldValueStyle))

	// 状态字段
	statusText := d.getStatusText()
	fields = append(fields, d.renderField("状态", statusText, d.getStatusStyle()))

	// 优先级字段
	priorityText := d.getPriorityText()
	fields = append(fields, d.renderField("优先级", priorityText, d.getPriorityStyle()))

	// 时间字段
	fields = append(fields, d.renderField("创建时间", d.task.CreatedAt, FieldValueStyle))
	fields = append(fields, d.renderField("更新时间", d.task.UpdatedAt, FieldValueStyle))

	// 描述字段
	if d.task.Description != "" {
		descContent := d.formatDescription(d.task.Description, contentWidth-12)
		fields = append(fields, d.renderField("描述", descContent, FieldValueStyle))
	}

	content := lipgloss.NewStyle().
		Padding(1, 0).
		Render(strings.Join(fields, "\n"))

	// 底部提示栏
	footerBar := PanelFooterBarStyle.
		Width(contentWidth).
		Render(" j/k:移动 | s:状态 | p:优先级 | e:编辑 | d:删除 | q:关闭 ")

	// 组合面板
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(BorderColor).
		Render(lipgloss.JoinVertical(lipgloss.Left,
			titleBar,
			content,
			footerBar,
		))

	return panel
}

// renderField 渲染单个字段
func (d *DetailView) renderField(label, value string, valueStyle lipgloss.Style) string {
	labelRendered := FieldLabelStyle.Render(label + ":")
	valueRendered := valueStyle.Render(value)
	return lipgloss.JoinHorizontal(lipgloss.Top, labelRendered, valueRendered)
}

// getStatusText 获取状态文本
func (d *DetailView) getStatusText() string {
	switch d.task.Status {
	case models.StatusTodo:
		return d.task.StatusIcon() + " 待办"
	case models.StatusInProgress:
		return d.task.StatusIcon() + " 进行中"
	case models.StatusDone:
		return d.task.StatusIcon() + " 已完成"
	default:
		return "未知"
	}
}

// getStatusStyle 获取状态样式
func (d *DetailView) getStatusStyle() lipgloss.Style {
	switch d.task.Status {
	case models.StatusTodo:
		return StatusTodoStyle
	case models.StatusInProgress:
		return StatusInProgressStyle
	case models.StatusDone:
		return StatusDoneStyle
	default:
		return FieldValueStyle
	}
}

// getPriorityText 获取优先级文本
func (d *DetailView) getPriorityText() string {
	switch d.task.Priority {
	case models.PriorityHigh:
		return d.task.PriorityIcon() + " 高"
	case models.PriorityMedium:
		return d.task.PriorityIcon() + " 中"
	case models.PriorityLow:
		return d.task.PriorityIcon() + " 低"
	default:
		return "未知"
	}
}

// getPriorityStyle 获取优先级样式
func (d *DetailView) getPriorityStyle() lipgloss.Style {
	switch d.task.Priority {
	case models.PriorityHigh:
		return PriorityHighStyle
	case models.PriorityMedium:
		return PriorityMediumStyle
	case models.PriorityLow:
		return PriorityLowStyle
	default:
		return FieldValueStyle
	}
}

// renderEmpty 渲染空状态
func (d *DetailView) renderEmpty() string {
	emptyText := lipgloss.NewStyle().
		Foreground(DimColor).
		Italic(true).
		Padding(2, 4).
		Render("未选择任务")

	return DetailBoxStyle.Render(emptyText)
}

// formatDescription 格式化描述文本
func (d *DetailView) formatDescription(desc string, maxWidth int) string {
	var result strings.Builder
	lines := strings.Split(desc, "\n")

	for _, line := range lines {
		// 处理长行换行
		if len(line) > maxWidth {
			words := strings.Fields(line)
			currentLine := ""
			for _, word := range words {
				if len(currentLine)+len(word)+1 > maxWidth {
					result.WriteString("  ")
					result.WriteString(currentLine)
					result.WriteString("\n")
					currentLine = word
				} else {
					if currentLine == "" {
						currentLine = word
					} else {
						currentLine += " " + word
					}
				}
			}
			if currentLine != "" {
				result.WriteString("  ")
				result.WriteString(currentLine)
				result.WriteString("\n")
			}
		} else {
			result.WriteString("  ")
			result.WriteString(line)
			result.WriteString("\n")
		}
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("252")).
		Render(result.String())
}

// RenderCompact 渲染紧凑详情（用于侧边栏）
func (d *DetailView) RenderCompact() string {
	if d.task == nil {
		return ""
	}

	var content strings.Builder

	// 状态和优先级图标
	statusIcon := d.task.StatusIcon()
	priorityIcon := d.task.PriorityIcon()

	// 标题
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(PrimaryColor).
		Render(d.task.Title)

	content.WriteString(fmt.Sprintf("%s %s %s\n\n", statusIcon, priorityIcon, title))

	// 元信息
	meta := lipgloss.NewStyle().
		Foreground(DimColor).
		Render(fmt.Sprintf("📅 %s | ✏️ %s", d.task.CreatedAt, d.task.UpdatedAt))
	content.WriteString(meta)

	return content.String()
}

// RenderModal 渲染模态框形式的详情
func (d *DetailView) RenderModal(screenWidth, screenHeight int) string {
	// 模态框尺寸（屏幕的 60%）
	modalWidth := screenWidth * 60 / 100
	modalHeight := screenHeight * 60 / 100

	if modalWidth < 40 {
		modalWidth = 40
	}
	if modalHeight < 10 {
		modalHeight = 10
	}

	d.width = modalWidth
	d.height = modalHeight

	content := d.Render()

	// 模态框样式
	modalStyle := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(AccentColor).
		Padding(1, 2).
		Width(modalWidth).
		Height(modalHeight).
		Align(lipgloss.Left, lipgloss.Top)

	// 居中
	return lipgloss.Place(
		screenWidth,
		screenHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalStyle.Render(content),
	)
}

// RenderHelp 渲染帮助信息
func (d *DetailView) RenderHelp() string {
	helpItems := []struct {
		key  string
		desc string
	}{
		{"j/k", "上下移动"},
		{"h/l", "切换状态"},
		{"p", "切换优先级"},
		{"e", "编辑任务"},
		{"d", "删除任务"},
		{"q/Esc", "关闭详情"},
	}

	var items []string
	for _, item := range helpItems {
		key := KeyStyle.Render(item.key)
		desc := HelpSeparatorStyle.Render(" - ") + item.desc
		items = append(items, key+desc)
	}

	return HelpStyle.Render(strings.Join(items, "  "))
}

// GetTaskInfo 获取任务简要信息
func (d *DetailView) GetTaskInfo() string {
	if d.task == nil {
		return "未选择任务"
	}

	return fmt.Sprintf("[%s] %s %s",
		d.task.StatusIcon(),
		d.task.PriorityIcon(),
		d.task.Title,
	)
}
