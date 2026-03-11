package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/aizen/lazyroadmap/internal/models"
)

// Update 处理消息更新
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	case tea.WindowSizeMsg:
		return m.handleWindowSize(msg)
	}

	return m, nil
}

// handleKeyMsg 处理键盘消息
func (m *Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 编辑器模式优先处理
	if m.EditorMode {
		return m.handleEditorInput(msg)
	}

	// 如果显示删除确认对话框，优先处理
	if m.ShowDeleteConfirm {
		return m.handleDeleteConfirmInput(msg)
	}

	// 如果正在搜索，优先处理搜索输入
	if m.SearchQuery != "" || msg.String() == "/" {
		return m.handleSearchInput(msg)
	}

	// 如果显示详情，处理详情视图的输入
	if m.ShowDetail {
		return m.handleDetailInput(msg)
	}

	// 如果显示帮助，处理帮助视图的输入
	if m.ShowHelp {
		return m.handleHelpInput(msg)
	}

	// 处理全局快捷键
	if key.Matches(msg, m.Keymap.Global.Help) {
		m.ShowHelp = !m.ShowHelp
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Global.Quit) {
		return m, tea.Quit
	}

	if key.Matches(msg, m.Keymap.Global.View1) {
		m.CurrentView = ViewList
		m.Cursor = 0
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Global.View2) {
		m.CurrentView = ViewKanban
		m.Cursor = 0
		m.ColumnIndex = 0
		m.kanbanView.SetFocusColumn(0)
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Global.Search) {
		m.SearchQuery = ""
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Global.Refresh) {
		if err := m.ReloadTasks(); err != nil {
			m.ErrMsg = fmt.Sprintf("刷新失败: %v", err)
		}
		return m, nil
	}

	// 根据当前视图处理不同的快捷键
	switch m.CurrentView {
	case ViewList:
		return m.handleListKeyMsg(msg)
	case ViewKanban:
		return m.handleKanbanKeyMsg(msg)
	}

	return m, nil
}

// handleListKeyMsg 处理列表视图的键盘消息
func (m *Model) handleListKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.Keymap.Task.Up) {
		m.timelineView.MoveUp()
		m.Cursor = m.timelineView.GetSelectedTaskIndex()
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Task.Down) {
		m.timelineView.MoveDown()
		m.Cursor = m.timelineView.GetSelectedTaskIndex()
		return m, nil
	}

	return m.handleCommonTaskKeys(msg)
}

// handleKanbanKeyMsg 处理看板视图的键盘消息
func (m *Model) handleKanbanKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.Keymap.Kanban.Left) {
		m.kanbanView.MoveLeft()
		m.ColumnIndex = m.kanbanView.GetFocusColumn()
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Kanban.Right) {
		m.kanbanView.MoveRight()
		m.ColumnIndex = m.kanbanView.GetFocusColumn()
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Task.Up) {
		m.kanbanView.MoveUp()
		return m, nil
	}

	if key.Matches(msg, m.Keymap.Task.Down) {
		m.kanbanView.MoveDown()
		return m, nil
	}

	return m.handleCommonTaskKeys(msg)
}

// handleCommonTaskKeys 处理通用的任务操作快捷键
func (m *Model) handleCommonTaskKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 查看详情
	if key.Matches(msg, m.Keymap.Task.Detail) {
		if len(m.Tasks) > 0 {
			m.ShowDetail = true
		}
		return m, nil
	}

	// 新建任务
	if key.Matches(msg, m.Keymap.Task.New) {
		return m.handleNewTask()
	}

	// 编辑任务
	if key.Matches(msg, m.Keymap.Task.Edit) {
		return m.handleEditTask()
	}

	// 删除任务 - 显示确认对话框
	if key.Matches(msg, m.Keymap.Task.Delete) {
		if len(m.Tasks) > 0 {
			m.ShowDeleteConfirm = true
		}
		return m, nil
	}

	// 切换状态
	if key.Matches(msg, m.Keymap.Task.Status) {
		return m.handleCycleStatus()
	}

	// 切换优先级
	if key.Matches(msg, m.Keymap.Task.Priority) {
		return m.handleCyclePriority()
	}

	return m, nil
}

// handleDetailInput 处理详情视图的输入
func (m *Model) handleDetailInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 任意键关闭详情
	switch msg.String() {
	case "q", "esc", "enter":
		m.ShowDetail = false
		return m, nil
	}

	// 在详情中也可以操作任务
	if key.Matches(msg, m.Keymap.Task.Status) {
		return m.handleCycleStatus()
	}

	if key.Matches(msg, m.Keymap.Task.Priority) {
		return m.handleCyclePriority()
	}

	if key.Matches(msg, m.Keymap.Task.Edit) {
		m.ShowDetail = false
		return m.handleEditTask()
	}

	// 删除任务 - 显示确认对话框（保持详情页打开）
	if key.Matches(msg, m.Keymap.Task.Delete) {
		if len(m.Tasks) > 0 {
			m.ShowDeleteConfirm = true
		}
		return m, nil
	}

	return m, nil
}

// handleDeleteConfirmInput 处理删除确认对话框的输入
func (m *Model) handleDeleteConfirmInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		// 确认删除
		m.ShowDeleteConfirm = false
		m.ShowDetail = false // 关闭详情页（如果打开的话）
		return m.confirmDeleteTask()
	case "n", "N", "esc":
		// 取消删除
		m.ShowDeleteConfirm = false
		return m, nil
	}
	return m, nil
}

// handleHelpInput 处理帮助视图的输入
func (m *Model) handleHelpInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// 任意键关闭帮助
	switch msg.String() {
	case "q", "esc", "?":
		m.ShowHelp = false
		return m, nil
	}
	return m, nil
}

// handleSearchInput 处理搜索输入
func (m *Model) handleSearchInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.SearchQuery = ""
		return m, nil

	case tea.KeyEnter:
		// 执行搜索
		if m.SearchQuery != "" {
			m.performSearch()
		}
		return m, nil

	case tea.KeyBackspace:
		if len(m.SearchQuery) > 0 {
			m.SearchQuery = m.SearchQuery[:len(m.SearchQuery)-1]
		}
		return m, nil

	default:
		if msg.Type == tea.KeyRunes {
			m.SearchQuery += string(msg.Runes)
		}
		return m, nil
	}
}

// handleWindowSize 处理窗口大小变化
func (m *Model) handleWindowSize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.Width = msg.Width
	m.Height = msg.Height

	// 更新视图组件的尺寸
	m.timelineView.SetSize(m.Width, m.Height-4)
	m.kanbanView.SetSize(m.Width, m.Height-4)

	return m, nil
}

// handleNewTask 处理新建任务
func (m *Model) handleNewTask() (tea.Model, tea.Cmd) {
	// 创建新任务
	newTask := models.NewTask("新任务")
	m.Tasks = append(m.Tasks, *newTask)

	// 保存到文件
	if err := m.SaveTasks(); err != nil {
		m.ErrMsg = fmt.Sprintf("保存失败: %v", err)
		return m, nil
	}

	// 刷新视图
	m.ReloadTasks()

	// 选中新任务
	m.Cursor = len(m.Tasks) - 1

	// 使用编辑器面板
	index := m.Cursor
	m.EditorMode = true
	m.EditorPanel.SetTaskWithIndex(&m.Tasks[index], index, len(m.Tasks))
	m.EditorPanel.SetSize(m.Width-10, m.Height-6)
	m.EditorPanel.SetActive(true)

	return m, nil
}

// handleEditTask 处理编辑任务
func (m *Model) handleEditTask() (tea.Model, tea.Cmd) {
	task := m.GetSelectedTask()
	if task == nil {
		return m, nil
	}

	// 获取任务索引
	index := m.getTaskIndex()

	// 使用编辑器面板
	m.EditorMode = true
	m.EditorPanel.SetTaskWithIndex(task, index, len(m.Tasks))
	m.EditorPanel.SetSize(m.Width-10, m.Height-6)
	m.EditorPanel.SetActive(true)

	return m, nil
}

// confirmDeleteTask 确认删除任务（执行实际删除操作）
func (m *Model) confirmDeleteTask() (tea.Model, tea.Cmd) {
	if len(m.Tasks) == 0 {
		return m, nil
	}

	// 获取当前选中的任务索引
	index := m.getTaskIndex()
	if index < 0 || index >= len(m.Tasks) {
		return m, nil
	}

	// 删除任务
	m.Tasks = append(m.Tasks[:index], m.Tasks[index+1:]...)

	// 调整光标
	if m.Cursor >= len(m.Tasks) && m.Cursor > 0 {
		m.Cursor--
	}

	// 保存到文件
	if err := m.SaveTasks(); err != nil {
		m.ErrMsg = fmt.Sprintf("保存失败: %v", err)
		return m, nil
	}

	// 刷新视图
	m.ReloadTasks()

	return m, nil
}

// handleCycleStatus 处理切换状态
func (m *Model) handleCycleStatus() (tea.Model, tea.Cmd) {
	task := m.GetSelectedTask()
	if task == nil {
		return m, nil
	}

	// 循环切换状态
	task.CycleStatus()

	// 保存到文件
	if err := m.SaveTasks(); err != nil {
		m.ErrMsg = fmt.Sprintf("保存失败: %v", err)
		return m, nil
	}

	// 刷新视图
	m.ReloadTasks()

	return m, nil
}

// handleCyclePriority 处理切换优先级
func (m *Model) handleCyclePriority() (tea.Model, tea.Cmd) {
	task := m.GetSelectedTask()
	if task == nil {
		return m, nil
	}

	// 循环切换优先级
	task.CyclePriority()

	// 保存到文件
	if err := m.SaveTasks(); err != nil {
		m.ErrMsg = fmt.Sprintf("保存失败: %v", err)
		return m, nil
	}

	// 刷新视图
	m.ReloadTasks()

	return m, nil
}

// performSearch 执行搜索
func (m *Model) performSearch() {
	query := strings.ToLower(m.SearchQuery)
	if query == "" {
		return
	}

	// 在任务列表中搜索
	for i, task := range m.Tasks {
		if strings.Contains(strings.ToLower(task.Title), query) ||
			strings.Contains(strings.ToLower(task.Description), query) {
			m.Cursor = i
			break
		}
	}

	m.SearchQuery = ""
}

// getTaskIndex 获取当前选中任务的索引
func (m *Model) getTaskIndex() int {
	switch m.CurrentView {
	case ViewList:
		return m.timelineView.GetSelectedTaskIndex()
	case ViewKanban:
		task := m.kanbanView.GetSelectedTask()
		if task == nil {
			return -1
		}
		// 在任务列表中找到对应的索引
		for i, t := range m.Tasks {
			if t.Title == task.Title && t.CreatedAt == task.CreatedAt {
				return i
			}
		}
		return -1
	default:
		return m.Cursor
	}
}

// handleEditorInput 处理编辑器输入
func (m *Model) handleEditorInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	keyStr := msg.String()

	switch keyStr {
	case "esc":
		m.EditorMode = false
		m.EditorPanel.SetActive(false)
		return m, nil
	case "tab":
		m.EditorPanel.MoveToNextField()
		return m, nil
	case "shift+tab":
		m.EditorPanel.MoveToPrevField()
		return m, nil
	case "ctrl+s", "alt+enter":
		// 在描述区域，Enter 换行（这里不处理，因为 alt+enter 是保存）
		return m.saveEditorChanges(false)
	case "n":
		// 保存并编辑下一个
		if m.EditorPanel.HasNext() {
			return m.saveEditorChanges(true)
		}
		return m, nil
	case "p":
		// 保存并编辑上一个
		if m.EditorPanel.HasPrev() {
			return m.saveEditorChangesAndPrev()
		}
		return m, nil
	default:
		// 获取字符（如果有）
		var ch rune
		if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 {
			ch = msg.Runes[0]
		}
		m.EditorPanel.HandleKey(keyStr, ch)
		return m, nil
	}
}

// saveEditorChanges 保存编辑器更改
func (m *Model) saveEditorChanges(andNext bool) (tea.Model, tea.Cmd) {
	updatedTask := m.EditorPanel.GetTask()
	if updatedTask == nil {
		m.EditorMode = false
		return m, nil
	}

	// 找到并更新任务
	index := m.EditorPanel.GetTaskIndex()
	if index >= 0 && index < len(m.Tasks) {
		updatedTask.UpdateTime()
		m.Tasks[index] = *updatedTask
	}

	if err := m.SaveTasks(); err != nil {
		m.ErrMsg = fmt.Sprintf("保存失败: %v", err)
		return m, nil
	}

	m.ReloadTasks()

	if andNext && m.EditorPanel.HasNext() {
		// 继续编辑下一个任务
		nextIndex := index + 1
		if nextIndex < len(m.Tasks) {
			m.EditorPanel.SetTaskWithIndex(&m.Tasks[nextIndex], nextIndex, len(m.Tasks))
			m.EditorPanel.SetActive(true)
		}
	} else {
		m.EditorMode = false
		m.EditorPanel.SetActive(false)
	}
	return m, nil
}

// saveEditorChangesAndPrev 保存并编辑上一个任务
func (m *Model) saveEditorChangesAndPrev() (tea.Model, tea.Cmd) {
	updatedTask := m.EditorPanel.GetTask()
	if updatedTask == nil {
		m.EditorMode = false
		return m, nil
	}

	// 找到并更新任务
	index := m.EditorPanel.GetTaskIndex()
	if index >= 0 && index < len(m.Tasks) {
		updatedTask.UpdateTime()
		m.Tasks[index] = *updatedTask
	}

	if err := m.SaveTasks(); err != nil {
		m.ErrMsg = fmt.Sprintf("保存失败: %v", err)
		return m, nil
	}

	m.ReloadTasks()

	// 继续编辑上一个任务
	prevIndex := index - 1
	if prevIndex >= 0 && prevIndex < len(m.Tasks) {
		m.EditorPanel.SetTaskWithIndex(&m.Tasks[prevIndex], prevIndex, len(m.Tasks))
		m.EditorPanel.SetActive(true)
	}

	return m, nil
}
