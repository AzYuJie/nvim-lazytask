package views

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Selector 选择器组件 - 用于状态、优先级等有限选项的选择
type Selector struct {
	label    string
	options  []string
	selected int // 当前选中的值
	cursor   int // 光标位置
	active   bool
	width    int
}

// NewSelector 创建新的选择器
func NewSelector(label string, options []string) *Selector {
	return &Selector{
		label:    label,
		options:  options,
		selected: 0,
		cursor:   0,
		active:   false,
		width:    30,
	}
}

// SetSelected 设置选中项
func (s *Selector) SetSelected(index int) {
	if index >= 0 && index < len(s.options) {
		s.selected = index
		s.cursor = index
	}
}

// GetSelected 获取选中项索引
func (s *Selector) GetSelected() int {
	return s.selected
}

// GetSelectedValue 获取选中项的值
func (s *Selector) GetSelectedValue() string {
	if s.selected >= 0 && s.selected < len(s.options) {
		return s.options[s.selected]
	}
	return ""
}

// MoveUp 向上移动光标
func (s *Selector) MoveUp() {
	if s.cursor > 0 {
		s.cursor--
	}
}

// MoveDown 向下移动光标
func (s *Selector) MoveDown() {
	if s.cursor < len(s.options)-1 {
		s.cursor++
	}
}

// Confirm 确认当前选择
func (s *Selector) Confirm() {
	s.selected = s.cursor
}

// SetActive 设置激活状态
func (s *Selector) SetActive(active bool) {
	s.active = active
}

// SetWidth 设置宽度
func (s *Selector) SetWidth(width int) {
	s.width = width
}

// Render 渲染选择器（垂直列表形式）
func (s *Selector) Render() string {
	innerWidth := s.width - 4 // 减去边框

	// 标题栏
	titleBar := SelectorTitleStyle.
		Width(innerWidth).
		Render(" " + s.label + " ")

	// 选项列表
	var options []string
	for i, opt := range s.options {
		options = append(options, s.renderOption(i, opt, innerWidth))
	}

	optionsContent := strings.Join(options, "\n")

	// 底部提示
	var footer string
	if s.active {
		footer = SelectorHelpStyle.Render("  ↑/↓: 选择  Enter/Space: 确认")
	} else {
		footer = ""
	}

	// 选择框样式
	boxStyle := SelectorBoxStyle
	if s.active {
		boxStyle = SelectorActiveBoxStyle
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		titleBar,
		optionsContent,
		footer,
	)

	return boxStyle.
		Width(s.width).
		Render(content)
}

// RenderInline 渲染内联选择器（水平排列形式）
func (s *Selector) RenderInline() string {
	var items []string
	for i, opt := range s.options {
		items = append(items, s.renderInlineOption(i, opt))
	}

	content := strings.Join(items, "  ")

	boxStyle := SelectorBoxStyle
	if s.active {
		boxStyle = SelectorActiveBoxStyle
	}

	return boxStyle.
		Width(s.width).
		Padding(0, 1).
		Render(content)
}

// renderOption 渲染单个选项（垂直列表）
func (s *Selector) renderOption(index int, text string, width int) string {
	var prefix string
	var style lipgloss.Style

	if index == s.selected {
		prefix = "● "
		style = SelectorSelectedStyle
	} else {
		prefix = "○ "
		style = SelectorInactiveStyle
	}

	// 如果是光标位置且处于激活状态，添加高亮
	if s.active && index == s.cursor {
		style = SelectorCursorStyle
		if index == s.selected {
			prefix = "● "
		} else {
			prefix = "○ "
		}
	}

	return style.Width(width).Render(prefix + text)
}

// renderInlineOption 渲染内联选项
func (s *Selector) renderInlineOption(index int, text string) string {
	var prefix string
	var style lipgloss.Style

	if index == s.selected {
		prefix = "● "
		style = SelectorSelectedStyle
	} else {
		prefix = "○ "
		style = SelectorInactiveStyle
	}

	// 如果是光标位置且处于激活状态，添加高亮
	if s.active && index == s.cursor {
		style = SelectorCursorStyle
	}

	return style.Render(prefix + text)
}

// IsEmpty 检查是否有选项
func (s *Selector) IsEmpty() bool {
	return len(s.options) == 0
}

// OptionsCount 获取选项数量
func (s *Selector) OptionsCount() int {
	return len(s.options)
}

// GetCursor 获取当前光标位置
func (s *Selector) GetCursor() int {
	return s.cursor
}

// ResetCursor 重置光标到选中项
func (s *Selector) ResetCursor() {
	s.cursor = s.selected
}
