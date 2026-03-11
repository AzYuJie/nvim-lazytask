package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/aizen/lazyroadmap/internal/keymap"
	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/aizen/lazyroadmap/internal/parser"
	"github.com/aizen/lazyroadmap/internal/views"
)

// keyHint 快捷键提示
type keyHint struct {
	key  string
	desc string
}

// 快捷键分组定义
var (
	// globalKeys 全局快捷键（始终显示）
	globalKeys = []keyHint{
		{"?", "帮助"},
		{"q", "退出"},
	}

	// viewKeys 视图切换（主界面）
	viewKeys = []keyHint{
		{"1", "时间线"},
		{"2", "看板"},
	}

	// taskKeys 任务操作（主界面）
	taskKeys = []keyHint{
		{"j/k", "移动"},
		{"n", "新建"},
		{"e", "编辑"},
		{"d", "删除"},
		{"s", "状态"},
		{"p", "优先级"},
		{"Enter", "详情"},
	}

	// kanbanKeys 看板视图专用
	kanbanKeys = []keyHint{
		{"h/l", "切换列"},
	}

	// detailKeys 详情模式
	detailKeys = []keyHint{
		{"j/k", "移动"},
		{"s", "状态"},
		{"p", "优先级"},
		{"e", "编辑"},
		{"d", "删除"},
		{"q/Esc", "关闭"},
	}

	// editorKeys 编辑器模式
	editorKeys = []keyHint{
		{"Tab", "下一字段"},
		{"Shift+Tab", "上一字段"},
		{"Enter", "换行"},
		{"Ctrl+S", "保存"},
		{"N", "保存+下一个"},
		{"P", "保存+上一个"},
		{"Esc", "取消"},
	}
)

// ViewType 视图类型
type ViewType int

const (
	ViewList   ViewType = iota // 列表视图（时间线）
	ViewKanban                 // 看板视图
)

// String 返回视图类型的字符串表示
func (v ViewType) String() string {
	switch v {
	case ViewList:
		return "时间线"
	case ViewKanban:
		return "看板"
	default:
		return "未知"
	}
}

// Model 应用状态模型
type Model struct {
	Tasks            []models.Task
	Cursor           int
	CurrentView      ViewType // 改名为 CurrentView 避免与 View() 方法冲突
	Width            int
	Height           int
	FilePath         string
	SearchQuery      string
	ShowHelp         bool
	ShowDetail       bool
	ShowDeleteConfirm bool // 显示删除确认对话框
	ColumnIndex      int           // 看板视图的列索引
	Filter           models.Status // 状态过滤
	Keymap           keymap.KeyMap
	ErrMsg           string

	// 视图组件
	timelineView *views.TimelineView
	kanbanView   *views.KanbanView
	detailView   *views.DetailView

	// 编辑器面板
	EditorMode  bool               // 是否处于编辑器模式（高级编辑）
	EditorPanel *views.EditorPanel // 编辑器面板
}

// InitialModel 创建初始模型
func InitialModel(path string) Model {
	m := Model{
		FilePath:    path,
		CurrentView: ViewList,
		Cursor:      0,
		ColumnIndex: 0,
		Keymap:      keymap.DefaultKeyMap(),
		EditorMode:  false,
	}

	// 加载任务
	tasks, err := parser.ParseFile(path)
	if err != nil {
		m.ErrMsg = fmt.Sprintf("加载文件失败: %v", err)
		tasks = []models.Task{}
	}
	m.Tasks = tasks

	// 初始化视图组件
	taskPtrs := m.getTaskPointers()
	m.timelineView = views.NewTimelineView(taskPtrs)
	m.kanbanView = views.NewKanbanView(taskPtrs)
	m.detailView = views.NewDetailView(nil)

	// 初始化编辑器面板
	m.EditorPanel = views.NewEditorPanel()

	return m
}

// getTaskPointers 获取任务指针切片
func (m *Model) getTaskPointers() []*models.Task {
	ptrs := make([]*models.Task, len(m.Tasks))
	for i := range m.Tasks {
		ptrs[i] = &m.Tasks[i]
	}
	return ptrs
}

// Init 初始化
func (m Model) Init() tea.Cmd {
	return nil
}

// Render 渲染视图（改名为 Render 避免冲突）
func (m Model) Render() string {
	if m.Width == 0 {
		return "加载中..."
	}

	var content strings.Builder

	// 顶部标题栏
	content.WriteString(m.renderHeader())
	content.WriteString("\n")

	// 主内容区域
	mainContent := m.renderMainContent()
	content.WriteString(mainContent)
	content.WriteString("\n")

	// 底部状态栏
	content.WriteString(m.renderFooter())

	// 编辑器模式优先级最高
	if m.EditorMode {
		return m.renderWithEditorOverlay(content.String())
	}

	// 显示详情模态框
	if m.ShowDetail && len(m.Tasks) > 0 && m.Cursor < len(m.Tasks) {
		return m.renderWithDetailOverlay(content.String())
	}

	// 显示删除确认对话框
	if m.ShowDeleteConfirm {
		return m.renderWithDeleteConfirmOverlay(content.String())
	}

	// 显示帮助模态框
	if m.ShowHelp {
		return m.renderWithHelpOverlay(content.String())
	}

	return content.String()
}

// View 实现 bubbletea 的 View 接口
func (m Model) View() string {
	return m.Render()
}

// renderHeader 渲染顶部标题栏
func (m Model) renderHeader() string {
	viewTabs := []string{
		m.renderTab("1.时间线", m.CurrentView == ViewList),
		m.renderTab("2.看板", m.CurrentView == ViewKanban),
	}

	tabs := strings.Join(viewTabs, " ")

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("45")).
		Render("lazyroadmap")

	filePath := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Render(m.FilePath)

	header := fmt.Sprintf("%s %s %s", title, tabs, filePath)
	return header
}

// renderTab 渲染标签页
func (m Model) renderTab(text string, active bool) string {
	style := lipgloss.NewStyle().Padding(0, 1)
	if active {
		style = style.
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("255")).
			Bold(true)
	} else {
		style = style.
			Foreground(lipgloss.Color("245"))
	}
	return style.Render(text)
}

// renderMainContent 渲染主内容区域
func (m Model) renderMainContent() string {
	// 更新视图组件
	taskPtrs := m.getTaskPointers()

	switch m.CurrentView {
	case ViewList:
		m.timelineView.SetTasks(taskPtrs)
		m.timelineView.SetSize(m.Width, m.Height-4)
		return m.timelineView.Render()

	case ViewKanban:
		m.kanbanView.SetTasks(taskPtrs)
		m.kanbanView.SetSize(m.Width, m.Height-4)
		return m.kanbanView.Render()

	default:
		return "未知视图"
	}
}

// renderFooter 渲染底部状态栏
func (m Model) renderFooter() string {
	// 状态信息（左侧）
	stats := m.renderStats()

	// 快捷键提示（中间）
	keyHints := m.renderKeyHints()

	// 组合所有内容
	content := fmt.Sprintf("%s  %s", stats, keyHints)

	footer := lipgloss.NewStyle().
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("255")).
		Width(m.Width).
		Padding(0, 1).
		Render(content)

	return footer
}

// renderStats 渲染状态统计信息
func (m Model) renderStats() string {
	todo := 0
	inProgress := 0
	done := 0
	for _, t := range m.Tasks {
		switch t.Status {
		case models.StatusTodo:
			todo++
		case models.StatusInProgress:
			inProgress++
		case models.StatusDone:
			done++
		}
	}

	return fmt.Sprintf("TODO:%d 进行中:%d 完成:%d", todo, inProgress, done)
}

// renderKeyHints 渲染快捷键提示
func (m Model) renderKeyHints() string {
	var hints []keyHint

	// 根据当前模式添加快捷键
	if m.EditorMode {
		// 编辑器模式
		hints = append(hints, editorKeys...)
	} else if m.ShowDetail {
		// 详情模式
		hints = append(hints, detailKeys...)
	} else {
		// 主界面模式
		hints = append(hints, taskKeys...)
		if m.CurrentView == ViewKanban {
			hints = append(hints, kanbanKeys...)
		}
		hints = append(hints, viewKeys...)
	}

	// 添加全局快捷键（编辑器模式不显示）
	if !m.EditorMode {
		hints = append(hints, globalKeys...)
	}

	// 渲染快捷键
	var parts []string
	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("86")).
		Bold(true)

	for _, h := range hints {
		key := keyStyle.Render(h.key)
		parts = append(parts, fmt.Sprintf("%s:%s", key, h.desc))
	}

	return strings.Join(parts, " │ ")
}

// renderWithDetailOverlay 渲染带详情覆盖层的视图
func (m Model) renderWithDetailOverlay(baseContent string) string {
	if m.Cursor >= len(m.Tasks) {
		return baseContent
	}

	m.detailView.SetTask(&m.Tasks[m.Cursor])
	detailContent := m.detailView.RenderModal(m.Width, m.Height)

	// 使用 lipgloss.Place 居中显示
	overlay := lipgloss.Place(
		m.Width,
		m.Height,
		lipgloss.Center,
		lipgloss.Center,
		detailContent,
	)

	return overlay
}

// renderWithHelpOverlay 渲染带帮助覆盖层的视图
func (m Model) renderWithHelpOverlay(baseContent string) string {
	helpContent := m.renderHelp()

	// 使用 lipgloss.Place 居中显示
	overlay := lipgloss.Place(
		m.Width,
		m.Height,
		lipgloss.Center,
		lipgloss.Center,
		helpContent,
	)

	return overlay
}

// renderWithEditorOverlay 渲染带编辑器覆盖层的视图
func (m Model) renderWithEditorOverlay(baseContent string) string {
	m.EditorPanel.SetSize(m.Width-10, m.Height-6)
	editorContent := m.EditorPanel.Render()

	// 使用 lipgloss.Place 居中显示
	overlay := lipgloss.Place(
		m.Width,
		m.Height,
		lipgloss.Center,
		lipgloss.Center,
		editorContent,
	)

	return overlay
}

// renderWithDeleteConfirmOverlay 渲染带删除确认覆盖层的视图
func (m Model) renderWithDeleteConfirmOverlay(baseContent string) string {
	// 获取要删除的任务
	task := m.GetSelectedTask()
	taskTitle := "此任务"
	if task != nil {
		taskTitle = task.Title
		if len(taskTitle) > 30 {
			taskTitle = taskTitle[:27] + "..."
		}
	}

	// 确认对话框内容
	dialogWidth := 50
	dialogContent := lipgloss.JoinVertical(
		lipgloss.Center,
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true).
			Render("⚠️  确认删除"),
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Render(fmt.Sprintf("确定要删除任务吗？")),
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("226")).
			Render(fmt.Sprintf("「%s」", taskTitle)),
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Render("此操作不可撤销"),
		"",
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")).
			Render("y: 确认删除   n/Esc: 取消"),
		"",
	)

	// 对话框样式
	dialog := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("196")).
		Padding(1, 2).
		Width(dialogWidth).
		Render(dialogContent)

	// 使用 lipgloss.Place 居中显示
	overlay := lipgloss.Place(
		m.Width,
		m.Height,
		lipgloss.Center,
		lipgloss.Center,
		dialog,
	)

	return overlay
}

// renderHelp 渲染帮助信息
func (m Model) renderHelp() string {
	var content strings.Builder

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("45")).
		Render("快捷键帮助")
	content.WriteString(title)
	content.WriteString("\n\n")

	// 全局快捷键
	content.WriteString(lipgloss.NewStyle().Bold(true).Render("全局:"))
	content.WriteString("\n")
	globalHelp := []struct {
		key  string
		desc string
	}{
		{"?", "显示/隐藏帮助"},
		{"q", "退出程序"},
		{"1", "时间线视图"},
		{"2", "看板视图"},
		{"/", "搜索"},
		{"r", "刷新"},
	}
	for _, item := range globalHelp {
		line := fmt.Sprintf("  %s - %s",
			lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(item.key),
			item.desc)
		content.WriteString(line)
		content.WriteString("\n")
	}

	content.WriteString("\n")

	// 任务操作快捷键
	content.WriteString(lipgloss.NewStyle().Bold(true).Render("任务:"))
	content.WriteString("\n")
	taskHelp := []struct {
		key  string
		desc string
	}{
		{"j/k", "上下移动"},
		{"n", "新建任务"},
		{"e", "编辑任务"},
		{"d", "删除任务"},
		{"Enter", "查看详情"},
		{"s", "切换状态"},
		{"p", "切换优先级"},
	}
	for _, item := range taskHelp {
		line := fmt.Sprintf("  %s - %s",
			lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(item.key),
			item.desc)
		content.WriteString(line)
		content.WriteString("\n")
	}

	content.WriteString("\n")

	// 看板视图快捷键
	content.WriteString(lipgloss.NewStyle().Bold(true).Render("看板:"))
	content.WriteString("\n")
	kanbanHelp := []struct {
		key  string
		desc string
	}{
		{"h/l", "左右切换列"},
	}
	for _, item := range kanbanHelp {
		line := fmt.Sprintf("  %s - %s",
			lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Render(item.key),
			item.desc)
		content.WriteString(line)
		content.WriteString("\n")
	}

	// 容器样式
	box := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color("141")).
		Padding(1, 2).
		Width(50).
		Render(content.String())

	return box
}

// GetSelectedTask 获取当前选中的任务
func (m *Model) GetSelectedTask() *models.Task {
	if len(m.Tasks) == 0 {
		return nil
	}

	// 在详情页模式下，优先使用 m.Cursor 确保获取正确的任务
	// 这避免了视图组件内部状态不同步的问题
	if m.ShowDetail {
		if m.Cursor >= 0 && m.Cursor < len(m.Tasks) {
			return &m.Tasks[m.Cursor]
		}
		return nil
	}

	switch m.CurrentView {
	case ViewList:
		if m.Cursor >= 0 && m.Cursor < len(m.Tasks) {
			return &m.Tasks[m.Cursor]
		}
	case ViewKanban:
		return m.kanbanView.GetSelectedTask()
	}

	return nil
}

// GetFilteredTasks 获取过滤后的任务
func (m *Model) GetFilteredTasks() []models.Task {
	if m.Filter == "" {
		return m.Tasks
	}

	var filtered []models.Task
	for _, task := range m.Tasks {
		if task.Status == m.Filter {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

// ReloadTasks 重新加载任务
func (m *Model) ReloadTasks() error {
	tasks, err := parser.ParseFile(m.FilePath)
	if err != nil {
		return err
	}
	m.Tasks = tasks

	// 更新视图组件
	taskPtrs := m.getTaskPointers()
	m.timelineView.SetTasks(taskPtrs)
	m.kanbanView.SetTasks(taskPtrs)

	return nil
}

// SaveTasks 保存任务到文件
func (m *Model) SaveTasks() error {
	return parser.SaveFile(m.FilePath, m.Tasks)
}

// CreateTask 创建新任务并添加到列表
func (m *Model) CreateTask(title string) error {
	task := models.NewTask(title)
	m.Tasks = append(m.Tasks, *task)
	return m.SaveTasks()
}

// UpdateTask 更新指定索引的任务
func (m *Model) UpdateTask(index int, task models.Task) error {
	if index < 0 || index >= len(m.Tasks) {
		return fmt.Errorf("invalid task index")
	}
	task.UpdateTime()
	m.Tasks[index] = task
	return m.SaveTasks()
}

// DeleteTaskByIndex 删除指定索引的任务
func (m *Model) DeleteTaskByIndex(index int) error {
	if index < 0 || index >= len(m.Tasks) {
		return fmt.Errorf("invalid task index")
	}
	m.Tasks = append(m.Tasks[:index], m.Tasks[index+1:]...)
	if m.Cursor >= len(m.Tasks) && len(m.Tasks) > 0 {
		m.Cursor = len(m.Tasks) - 1
	}
	return m.SaveTasks()
}

// ToggleStatus 切换任务状态
func (m *Model) ToggleStatus(index int) error {
	if index < 0 || index >= len(m.Tasks) {
		return fmt.Errorf("invalid task index")
	}
	m.Tasks[index].CycleStatus()
	return m.SaveTasks()
}

// TogglePriority 切换任务优先级
func (m *Model) TogglePriority(index int) error {
	if index < 0 || index >= len(m.Tasks) {
		return fmt.Errorf("invalid task index")
	}
	m.Tasks[index].CyclePriority()
	return m.SaveTasks()
}

// FilterByStatus 按状态过滤任务
func (m *Model) FilterByStatus(status models.Status) []models.Task {
	if status == "" {
		return m.Tasks
	}
	var result []models.Task
	for _, t := range m.Tasks {
		if t.Status == status {
			result = append(result, t)
		}
	}
	return result
}

// SearchTasks 搜索任务
func (m *Model) SearchTasks(query string) []models.Task {
	if query == "" {
		return m.Tasks
	}
	var result []models.Task
	query = strings.ToLower(query)
	for _, t := range m.Tasks {
		if strings.Contains(strings.ToLower(t.Title), query) ||
			strings.Contains(strings.ToLower(t.Description), query) {
			result = append(result, t)
		}
	}
	return result
}
