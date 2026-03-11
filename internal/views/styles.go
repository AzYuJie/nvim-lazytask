package views

import "github.com/charmbracelet/lipgloss"

// 状态颜色 (参考 lazygit 风格)
var (
	StatusTodoColor       = lipgloss.Color("12")  // 蓝色
	StatusInProgressColor = lipgloss.Color("214") // 黄色
	StatusDoneColor       = lipgloss.Color("119") // 绿色
)

// 优先级颜色
var (
	PriorityHighColor   = lipgloss.Color("196") // 红色
	PriorityMediumColor = lipgloss.Color("214") // 黄色
	PriorityLowColor    = lipgloss.Color("248") // 灰色
)

// 通用颜色
var (
	PrimaryColor = lipgloss.Color("45")  // 青色
	SelectedBg   = lipgloss.Color("236") // 深灰色背景
	SelectedFg   = lipgloss.Color("255") // 白色前景
	BorderColor  = lipgloss.Color("240") // 边框灰色
	DimColor     = lipgloss.Color("245") // 暗淡文字
	AccentColor  = lipgloss.Color("141") // 紫色强调
	ErrorColor   = lipgloss.Color("196") // 红色错误
	SuccessColor = lipgloss.Color("119") // 绿色成功
	WarningColor = lipgloss.Color("214") // 黄色警告
	NormalBg     = lipgloss.Color("235") // 普通背景
)

// 基础样式
var (
	// TitleStyle 标题样式
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1).
			Foreground(PrimaryColor)

	// SubtitleStyle 副标题样式
	SubtitleStyle = lipgloss.NewStyle().
			Italic(true).
			Foreground(DimColor).
			Padding(0, 1)

	// HeaderStyle 表头样式
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			Foreground(lipgloss.Color("255")).
			Padding(0, 1)
)

// 卡片样式
var (
	// SelectedStyle 选中状态样式
	SelectedStyle = lipgloss.NewStyle().
			Background(SelectedBg).
			Foreground(SelectedFg).
			Bold(true)

	// HoverStyle 悬停样式
	HoverStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("238")).
			Foreground(lipgloss.Color("255"))
)

// 列样式 (看板视图)
var (
	// ColumnStyle 看板列样式
	ColumnStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(BorderColor).
			Padding(1, 2).
			Margin(0, 1)

	// ColumnTitleStyle 列标题样式
	ColumnTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Underline(true).
				Padding(0, 1).
				MarginBottom(1)
)

// 状态标签样式
var (
	// StatusTodoStyle TODO 状态样式
	StatusTodoStyle = lipgloss.NewStyle().
			Foreground(StatusTodoColor).
			Bold(true)

	// StatusInProgressStyle 进行中状态样式
	StatusInProgressStyle = lipgloss.NewStyle().
				Foreground(StatusInProgressColor).
				Bold(true)

	// StatusDoneStyle 完成状态样式
	StatusDoneStyle = lipgloss.NewStyle().
			Foreground(StatusDoneColor).
			Bold(true)
)

// 优先级标签样式
var (
	// PriorityHighStyle 高优先级样式
	PriorityHighStyle = lipgloss.NewStyle().
				Foreground(PriorityHighColor).
				Bold(true)

	// PriorityMediumStyle 中优先级样式
	PriorityMediumStyle = lipgloss.NewStyle().
				Foreground(PriorityMediumColor)

	// PriorityLowStyle 低优先级样式
	PriorityLowStyle = lipgloss.NewStyle().
				Foreground(PriorityLowColor)
)

// 详情视图样式
var (
	// DetailBoxStyle 详情框样式
	DetailBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(AccentColor).
			Padding(1, 2).
			Margin(1, 2)

	// DetailTitleStyle 详情标题样式
	DetailTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(AccentColor).
				PaddingBottom(1)

	// DetailLabelStyle 详情标签样式
	DetailLabelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(DimColor).
				PaddingRight(1)

	// DetailValueStyle 详情值样式
	DetailValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("255"))
)

// 时间线样式
var (
	// DateGroupStyle 日期分组样式
	DateGroupStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(AccentColor).
			Padding(0, 1).
			MarginBottom(1)

	// TimelineItemStyle 时间线项目样式
	TimelineItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				MarginBottom(1)

	// TimelineLineStyle 时间线样式
	TimelineLineStyle = lipgloss.NewStyle().
				Foreground(DimColor)
)

// 网格样式
var (
	// GridHeaderStyle 网格表头样式
	GridHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Background(lipgloss.Color("237")).
			Foreground(lipgloss.Color("255")).
			Padding(0, 1)

	// GridRowStyle 网格行样式
	GridRowStyle = lipgloss.NewStyle().
			Padding(0, 1)

	// GridSelectedRowStyle 网格选中行样式
	GridSelectedRowStyle = lipgloss.NewStyle().
				Background(SelectedBg).
				Foreground(SelectedFg).
				Padding(0, 1)
)

// 帮助提示样式
var (
	// HelpStyle 帮助文字样式
	HelpStyle = lipgloss.NewStyle().
			Foreground(DimColor).
			Padding(1, 2)

	// KeyStyle 快捷键样式
	KeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Bold(true)

	// HelpSeparatorStyle 分隔符样式
	HelpSeparatorStyle = lipgloss.NewStyle().
				Foreground(DimColor)
)

// 详情面板样式（参考 lazygit）
var (
	// PanelStyle 面板容器样式
	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderColor).
			Padding(0, 1)

	// PanelTitleBarStyle 面板标题栏
	PanelTitleBarStyle = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("62")).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1)

	// PanelFooterBarStyle 面板底部栏
	PanelFooterBarStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("236")).
				Foreground(lipgloss.Color("245")).
				Padding(0, 1)

	// FieldLabelStyle 字段标签样式
	FieldLabelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Width(10).
			Align(lipgloss.Right)

	// FieldValueStyle 字段值样式
	FieldValueStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")).
			PaddingLeft(1)
)

// 编辑器样式
var (
	// InputBoxStyle 输入框样式
	InputBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	// InputActiveStyle 激活输入框样式
	InputActiveStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(PrimaryColor).
				Background(lipgloss.Color("235"))

	// CursorStyle 光标样式
	CursorStyle = lipgloss.NewStyle().
			Background(PrimaryColor).
			Foreground(lipgloss.Color("0"))

	// PlaceholderStyle 占位符样式
	PlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240")).
				Italic(true)

	// SelectorBoxStyle 选择器容器样式
	SelectorBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(lipgloss.Color("240")).
				Padding(0, 0)

	// SelectorActiveBoxStyle 激活选择器容器样式
	SelectorActiveBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(PrimaryColor)

	// SelectorTitleStyle 选择器标题样式
	SelectorTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("237")).
				Foreground(lipgloss.Color("255"))

	// SelectorSelectedStyle 已选中项样式
	SelectorSelectedStyle = lipgloss.NewStyle().
				Foreground(PrimaryColor).
				Bold(true)

	// SelectorInactiveStyle 未选中项样式
	SelectorInactiveStyle = lipgloss.NewStyle().
				Foreground(DimColor)

	// SelectorCursorStyle 光标所在项样式
	SelectorCursorStyle = lipgloss.NewStyle().
				Background(SelectedBg).
				Foreground(SelectedFg).
				Bold(true)

	// SelectorHelpStyle 选择器帮助提示样式
	SelectorHelpStyle = lipgloss.NewStyle().
				Foreground(DimColor).
				Padding(0, 1)

	// EditorFieldLabelStyle 编辑器字段标签样式
	EditorFieldLabelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("243")).
				PaddingBottom(0)

	// EditorTitleStyle 编辑器标题样式
	EditorTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("62")).
				Foreground(lipgloss.Color("255")).
				Padding(0, 1).
				Align(lipgloss.Center)

	// EditorFooterStyle 编辑器底部栏样式
	EditorFooterStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("236")).
				Foreground(lipgloss.Color("245")).
				Padding(0, 1).
				Align(lipgloss.Center)
)

// 任务卡片样式
var (
	// CardBorderStyle 卡片边框样式
	CardBorderStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(BorderColor).
			Padding(0, 1)

	// CardSelectedBorderStyle 选中卡片边框样式
	CardSelectedBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(PrimaryColor).
				Padding(0, 1).
				Background(SelectedBg)

	// CardTitleStyle 卡片标题样式
	CardTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255"))

	// CardTitleSelectedStyle 选中卡片标题样式
	CardTitleSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("255"))

	// CardTagStyle 卡片标签基础样式
	CardTagStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginRight(1)

	// CardDateStyle 卡片日期样式
	CardDateStyle = lipgloss.NewStyle().
			Foreground(DimColor).
			Italic(true)
)
