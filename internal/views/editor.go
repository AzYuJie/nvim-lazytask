package views

import (
	"fmt"
	"strings"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/lipgloss"
)

// Direction 光标移动方向
type Direction int

const (
	DirectionUp Direction = iota
	DirectionDown
	DirectionLeft
	DirectionRight
)

// Input 单行输入框
type Input struct {
	label       string
	value       string
	cursor      int
	placeholder string
	width       int
	active      bool
}

// NewInput 创建新的输入框
func NewInput(label string) *Input {
	return &Input{
		label:       label,
		value:       "",
		cursor:      0,
		placeholder: "",
		width:       30,
		active:      false,
	}
}

// SetValue 设置值
func (i *Input) SetValue(value string) {
	i.value = value
	if i.cursor > len(value) {
		i.cursor = len(value)
	}
}

// GetValue 获取值
func (i *Input) GetValue() string {
	return i.value
}

// SetPlaceholder 设置占位符
func (i *Input) SetPlaceholder(text string) {
	i.placeholder = text
}

// InsertChar 在光标位置插入字符
func (i *Input) InsertChar(ch rune) {
	before := i.value[:i.cursor]
	after := i.value[i.cursor:]
	i.value = before + string(ch) + after
	i.cursor++
}

// DeleteChar 删除光标位置的字符（退格）
func (i *Input) DeleteChar() {
	if i.cursor > 0 {
		i.value = i.value[:i.cursor-1] + i.value[i.cursor:]
		i.cursor--
	}
}

// DeleteCharForward 删除光标后的字符（Delete键）
func (i *Input) DeleteCharForward() {
	if i.cursor < len(i.value) {
		i.value = i.value[:i.cursor] + i.value[i.cursor+1:]
	}
}

// MoveCursorLeft 光标左移
func (i *Input) MoveCursorLeft() {
	if i.cursor > 0 {
		i.cursor--
	}
}

// MoveCursorRight 光标右移
func (i *Input) MoveCursorRight() {
	if i.cursor < len(i.value) {
		i.cursor++
	}
}

// MoveCursorHome 光标移到开头
func (i *Input) MoveCursorHome() {
	i.cursor = 0
}

// MoveCursorEnd 光标移到末尾
func (i *Input) MoveCursorEnd() {
	i.cursor = len(i.value)
}

// SetActive 设置激活状态
func (i *Input) SetActive(active bool) {
	i.active = active
}

// SetWidth 设置宽度
func (i *Input) SetWidth(width int) {
	i.width = width
}

// Render 渲染输入框
func (i *Input) Render() string {
	innerWidth := i.width - 4 // 减去边框

	// 标签
	labelText := EditorFieldLabelStyle.Render(i.label + ":")

	// 输入框内容
	var displayText string
	if i.value == "" && i.placeholder != "" {
		displayText = PlaceholderStyle.Render(i.placeholder)
	} else {
		displayText = i.value
	}

	// 添加光标
	if i.active {
		displayText = i.renderWithCursor(displayText)
	}

	// 输入框样式
	boxStyle := InputBoxStyle
	if i.active {
		boxStyle = InputActiveStyle
	}

	inputBox := boxStyle.
		Width(innerWidth).
		Render(displayText)

	return lipgloss.JoinVertical(lipgloss.Left,
		labelText,
		inputBox,
	)
}

// renderWithCursor 渲染带光标的文本
func (i *Input) renderWithCursor(text string) string {
	if i.value == "" {
		// 空值时显示光标
		return CursorStyle.Render(" ")
	}

	runes := []rune(i.value)
	if i.cursor >= len(runes) {
		// 光标在末尾
		return text + CursorStyle.Render(" ")
	}

	// 光标在中间
	before := string(runes[:i.cursor])
	cursorChar := string(runes[i.cursor])
	after := string(runes[i.cursor+1:])

	return before + CursorStyle.Render(cursorChar) + after
}

// TextArea 多行文本区域
type TextArea struct {
	label       string
	value       string
	lines       []string
	cursorX     int
	cursorY     int
	width       int
	height      int
	active      bool
	scrollY     int
	placeholder string
}

// NewTextArea 创建新的文本区域
func NewTextArea(label string) *TextArea {
	return &TextArea{
		label:       label,
		value:       "",
		lines:       []string{""},
		cursorX:     0,
		cursorY:     0,
		width:       30,
		height:      3,
		active:      false,
		scrollY:     0,
		placeholder: "",
	}
}

// SetValue 设置值
func (t *TextArea) SetValue(value string) {
	t.value = value
	if value == "" {
		t.lines = []string{""}
	} else {
		t.lines = strings.Split(value, "\n")
	}
	t.cursorX = 0
	t.cursorY = 0
	t.scrollY = 0
}

// GetValue 获取值
func (t *TextArea) GetValue() string {
	return strings.Join(t.lines, "\n")
}

// SetPlaceholder 设置占位符
func (t *TextArea) SetPlaceholder(text string) {
	t.placeholder = text
}

// InsertChar 在光标位置插入字符
func (t *TextArea) InsertChar(ch rune) {
	line := t.lines[t.cursorY]
	before := line[:t.cursorX]
	after := line[t.cursorX:]
	t.lines[t.cursorY] = before + string(ch) + after
	t.cursorX++
	t.updateValue()
}

// DeleteChar 删除光标位置的字符（退格）
func (t *TextArea) DeleteChar() {
	if t.cursorX > 0 {
		// 删除当前行光标前的字符
		line := t.lines[t.cursorY]
		t.lines[t.cursorY] = line[:t.cursorX-1] + line[t.cursorX:]
		t.cursorX--
	} else if t.cursorY > 0 {
		// 合并到上一行
		currentLine := t.lines[t.cursorY]
		prevLine := t.lines[t.cursorY-1]
		t.cursorX = len(prevLine)
		t.lines[t.cursorY-1] = prevLine + currentLine
		t.lines = append(t.lines[:t.cursorY], t.lines[t.cursorY+1:]...)
		t.cursorY--
		t.adjustScroll()
	}
	t.updateValue()
}

// InsertNewline 插入换行
func (t *TextArea) InsertNewline() {
	line := t.lines[t.cursorY]
	before := line[:t.cursorX]
	after := line[t.cursorX:]
	t.lines[t.cursorY] = before
	t.lines = append(t.lines[:t.cursorY+1], append([]string{after}, t.lines[t.cursorY+1:]...)...)
	t.cursorY++
	t.cursorX = 0
	t.adjustScroll()
	t.updateValue()
}

// MoveCursor 移动光标
func (t *TextArea) MoveCursor(dir Direction) {
	switch dir {
	case DirectionUp:
		if t.cursorY > 0 {
			t.cursorY--
			t.clampCursorX()
			t.adjustScroll()
		}
	case DirectionDown:
		if t.cursorY < len(t.lines)-1 {
			t.cursorY++
			t.clampCursorX()
			t.adjustScroll()
		}
	case DirectionLeft:
		if t.cursorX > 0 {
			t.cursorX--
		} else if t.cursorY > 0 {
			t.cursorY--
			t.cursorX = len(t.lines[t.cursorY])
			t.adjustScroll()
		}
	case DirectionRight:
		if t.cursorX < len(t.lines[t.cursorY]) {
			t.cursorX++
		} else if t.cursorY < len(t.lines)-1 {
			t.cursorY++
			t.cursorX = 0
			t.adjustScroll()
		}
	}
}

// clampCursorX 确保光标X不超过当前行长度
func (t *TextArea) clampCursorX() {
	if t.cursorX > len(t.lines[t.cursorY]) {
		t.cursorX = len(t.lines[t.cursorY])
	}
}

// adjustScroll 调整滚动位置
func (t *TextArea) adjustScroll() {
	if t.cursorY < t.scrollY {
		t.scrollY = t.cursorY
	} else if t.cursorY >= t.scrollY+t.height {
		t.scrollY = t.cursorY - t.height + 1
	}
}

// updateValue 从行数组更新值
func (t *TextArea) updateValue() {
	t.value = strings.Join(t.lines, "\n")
}

// SetActive 设置激活状态
func (t *TextArea) SetActive(active bool) {
	t.active = active
}

// SetSize 设置尺寸
func (t *TextArea) SetSize(width, height int) {
	t.width = width
	t.height = height
}

// Render 渲染文本区域
func (t *TextArea) Render() string {
	innerWidth := t.width - 4 // 减去边框

	// 标签
	labelText := EditorFieldLabelStyle.Render(t.label + ":")

	// 计算可见行
	visibleLines := t.getVisibleLines()

	// 渲染每行
	var renderedLines []string
	for i, line := range visibleLines {
		renderedLines = append(renderedLines, t.renderLine(line, i, innerWidth-2))
	}

	// 填充空行
	for len(renderedLines) < t.height {
		emptyLine := strings.Repeat(" ", innerWidth-2)
		renderedLines = append(renderedLines, emptyLine)
	}

	content := strings.Join(renderedLines, "\n")

	// 文本框样式
	boxStyle := InputBoxStyle
	if t.active {
		boxStyle = InputActiveStyle
	}

	textBox := boxStyle.
		Width(innerWidth).
		Height(t.height).
		Render(content)

	return lipgloss.JoinVertical(lipgloss.Left,
		labelText,
		textBox,
	)
}

// getVisibleLines 获取可见行
func (t *TextArea) getVisibleLines() []string {
	start := t.scrollY
	end := t.scrollY + t.height
	if end > len(t.lines) {
		end = len(t.lines)
	}
	return t.lines[start:end]
}

// renderLine 渲染单行
func (t *TextArea) renderLine(line string, relativeIndex int, maxWidth int) string {
	absoluteY := t.scrollY + relativeIndex

	// 空内容且显示占位符
	if t.value == "" && t.placeholder != "" && absoluteY == 0 {
		return PlaceholderStyle.Render(t.placeholder)
	}

	// 当前光标行
	if t.active && absoluteY == t.cursorY {
		return t.renderLineWithCursor(line, maxWidth)
	}

	// 截断过长的行
	if len(line) > maxWidth {
		return line[:maxWidth]
	}
	return line
}

// renderLineWithCursor 渲染带光标的行
func (t *TextArea) renderLineWithCursor(line string, maxWidth int) string {
	if line == "" {
		return CursorStyle.Render(" ")
	}

	runes := []rune(line)
	if t.cursorX >= len(runes) {
		// 截断过长的行
		if len(line) > maxWidth {
			return line[:maxWidth-1] + CursorStyle.Render(" ")
		}
		return line + CursorStyle.Render(" ")
	}

	before := string(runes[:t.cursorX])
	cursorChar := string(runes[t.cursorX])
	after := string(runes[t.cursorX+1:])

	result := before + CursorStyle.Render(cursorChar) + after

	// 截断过长的行
	if len(result) > maxWidth {
		return result[:maxWidth]
	}
	return result
}

// EditorField 编辑字段类型
type EditorField int

const (
	FieldTitle EditorField = iota
	FieldStatus
	FieldPriority
	FieldDescription
)

// String 返回字段名称
func (f EditorField) String() string {
	switch f {
	case FieldTitle:
		return "标题"
	case FieldStatus:
		return "状态"
	case FieldPriority:
		return "优先级"
	case FieldDescription:
		return "描述"
	default:
		return "未知"
	}
}

// EditorPanel 编辑面板
type EditorPanel struct {
	task       *models.Task
	taskIndex  int // 当前编辑的任务索引
	totalTasks int // 任务总数
	width      int
	height     int
	active     bool

	activeField EditorField

	titleInput     *Input
	statusSelect   *Selector
	prioritySelect *Selector
	descArea       *TextArea

	// 状态和优先级选项
	statusOptions   []string
	priorityOptions []string
}

// NewEditorPanel 创建新的编辑面板
func NewEditorPanel() *EditorPanel {
	statusOptions := []string{"待办", "进行中", "已完成"}
	priorityOptions := []string{"高", "中", "低"}

	return &EditorPanel{
		taskIndex:       0,
		totalTasks:      0,
		active:          false,
		activeField:     FieldTitle,
		titleInput:      NewInput("标题"),
		statusSelect:    NewSelector("状态", statusOptions),
		prioritySelect:  NewSelector("优先级", priorityOptions),
		descArea:        NewTextArea("描述"),
		statusOptions:   statusOptions,
		priorityOptions: priorityOptions,
	}
}

// SetTaskWithIndex 设置任务时同时设置位置信息
func (e *EditorPanel) SetTaskWithIndex(task *models.Task, index, total int) {
	e.taskIndex = index
	e.totalTasks = total
	e.SetTask(task)
}

// GetTaskIndex 获取当前编辑任务的索引
func (e *EditorPanel) GetTaskIndex() int {
	return e.taskIndex
}

// GetTotalTasks 获取任务总数
func (e *EditorPanel) GetTotalTasks() int {
	return e.totalTasks
}

// HasNext 是否有下一个任务
func (e *EditorPanel) HasNext() bool {
	return e.taskIndex < e.totalTasks-1
}

// HasPrev 是否有上一个任务
func (e *EditorPanel) HasPrev() bool {
	return e.taskIndex > 0
}

// SetTask 设置要编辑的任务
func (e *EditorPanel) SetTask(task *models.Task) {
	e.task = task
	if task == nil {
		e.titleInput.SetValue("")
		e.statusSelect.SetSelected(0)
		e.prioritySelect.SetSelected(1) // 默认中优先级
		e.descArea.SetValue("")
		return
	}

	e.titleInput.SetValue(task.Title)
	e.statusSelect.SetSelected(e.statusToIndex(task.Status))
	e.prioritySelect.SetSelected(e.priorityToIndex(task.Priority))
	e.descArea.SetValue(task.Description)

	e.updateFieldActiveStates()
}

// statusToIndex 状态转索引
func (e *EditorPanel) statusToIndex(status models.Status) int {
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

// indexToStatus 索引转状态
func (e *EditorPanel) indexToStatus(index int) models.Status {
	switch index {
	case 0:
		return models.StatusTodo
	case 1:
		return models.StatusInProgress
	case 2:
		return models.StatusDone
	default:
		return models.StatusTodo
	}
}

// priorityToIndex 优先级转索引
func (e *EditorPanel) priorityToIndex(priority models.Priority) int {
	switch priority {
	case models.PriorityHigh:
		return 0
	case models.PriorityMedium:
		return 1
	case models.PriorityLow:
		return 2
	default:
		return 1
	}
}

// indexToPriority 索引转优先级
func (e *EditorPanel) indexToPriority(index int) models.Priority {
	switch index {
	case 0:
		return models.PriorityHigh
	case 1:
		return models.PriorityMedium
	case 2:
		return models.PriorityLow
	default:
		return models.PriorityMedium
	}
}

// SetSize 设置尺寸
func (e *EditorPanel) SetSize(width, height int) {
	e.width = width
	e.height = height

	// 设置子组件宽度
	inputWidth := width - 8
	e.titleInput.SetWidth(inputWidth)
	e.statusSelect.SetWidth(inputWidth)
	e.prioritySelect.SetWidth(inputWidth)
	e.descArea.SetSize(inputWidth, 3)
}

// SetActive 设置激活状态
func (e *EditorPanel) SetActive(active bool) {
	e.active = active
	e.updateFieldActiveStates()
}

// updateFieldActiveStates 更新字段激活状态
func (e *EditorPanel) updateFieldActiveStates() {
	e.titleInput.SetActive(e.active && e.activeField == FieldTitle)
	e.statusSelect.SetActive(e.active && e.activeField == FieldStatus)
	e.prioritySelect.SetActive(e.active && e.activeField == FieldPriority)
	e.descArea.SetActive(e.active && e.activeField == FieldDescription)
}

// MoveToNextField 移动到下一个字段
func (e *EditorPanel) MoveToNextField() {
	switch e.activeField {
	case FieldTitle:
		e.activeField = FieldStatus
	case FieldStatus:
		e.activeField = FieldPriority
	case FieldPriority:
		e.activeField = FieldDescription
	case FieldDescription:
		e.activeField = FieldTitle
	}
	e.updateFieldActiveStates()
}

// MoveToPrevField 移动到上一个字段
func (e *EditorPanel) MoveToPrevField() {
	switch e.activeField {
	case FieldTitle:
		e.activeField = FieldDescription
	case FieldStatus:
		e.activeField = FieldTitle
	case FieldPriority:
		e.activeField = FieldStatus
	case FieldDescription:
		e.activeField = FieldPriority
	}
	e.updateFieldActiveStates()
}

// HandleKey 处理按键输入，返回是否处理了按键
func (e *EditorPanel) HandleKey(key string, ch rune) bool {
	if !e.active {
		return false
	}

	switch e.activeField {
	case FieldTitle:
		return e.handleInputKey(key, ch)
	case FieldStatus:
		return e.handleSelectorKey(key, e.statusSelect)
	case FieldPriority:
		return e.handleSelectorKey(key, e.prioritySelect)
	case FieldDescription:
		return e.handleTextAreaKey(key, ch)
	}
	return false
}

// handleInputKey 处理输入框按键
func (e *EditorPanel) handleInputKey(key string, ch rune) bool {
	if ch != 0 {
		e.titleInput.InsertChar(ch)
		return true
	}

	switch key {
	case "backspace":
		e.titleInput.DeleteChar()
	case "delete":
		e.titleInput.DeleteCharForward()
	case "left":
		e.titleInput.MoveCursorLeft()
	case "right":
		e.titleInput.MoveCursorRight()
	case "home":
		e.titleInput.MoveCursorHome()
	case "end":
		e.titleInput.MoveCursorEnd()
	default:
		return false
	}
	return true
}

// handleSelectorKey 处理选择器按键
func (e *EditorPanel) handleSelectorKey(key string, selector *Selector) bool {
	switch key {
	case "up", "left":
		selector.MoveUp()
	case "down", "right":
		selector.MoveDown()
	case "enter", " ": // enter 或 space 确认选择
		selector.Confirm()
		e.MoveToNextField()
	default:
		return false
	}
	return true
}

// handleTextAreaKey 处理文本区域按键
func (e *EditorPanel) handleTextAreaKey(key string, ch rune) bool {
	if ch != 0 {
		e.descArea.InsertChar(ch)
		return true
	}

	switch key {
	case "backspace":
		e.descArea.DeleteChar()
	case "enter":
		e.descArea.InsertNewline()
	case "up":
		e.descArea.MoveCursor(DirectionUp)
	case "down":
		e.descArea.MoveCursor(DirectionDown)
	case "left":
		e.descArea.MoveCursor(DirectionLeft)
	case "right":
		e.descArea.MoveCursor(DirectionRight)
	default:
		return false
	}
	return true
}

// GetTask 获取编辑后的任务
func (e *EditorPanel) GetTask() *models.Task {
	if e.task == nil {
		e.task = models.NewTask(e.titleInput.GetValue())
	}

	e.task.Title = e.titleInput.GetValue()
	e.task.Status = e.indexToStatus(e.statusSelect.GetSelected())
	e.task.Priority = e.indexToPriority(e.prioritySelect.GetSelected())
	e.task.Description = e.descArea.GetValue()
	e.task.UpdateTime()

	return e.task
}

// Render 渲染编辑面板
func (e *EditorPanel) Render() string {
	if e.width == 0 {
		e.width = 50
	}

	contentWidth := e.width - 4

	// 标题栏（带位置信息）
	titleText := " 编辑任务 "
	if e.totalTasks > 0 {
		titleText = fmt.Sprintf(" 编辑任务 (%d/%d) ", e.taskIndex+1, e.totalTasks)
	}
	titleBar := EditorTitleStyle.
		Width(contentWidth).
		Render(titleText)

	// 预览区域
	previewSection := e.renderPreview()

	// 字段内容
	fields := []string{
		"",
		e.titleInput.Render(),
		"",
		e.statusSelect.RenderInline(),
		"",
		e.prioritySelect.RenderInline(),
		"",
		e.descArea.Render(),
		"",
		previewSection,
	}

	content := strings.Join(fields, "\n")

	// 底部提示栏
	footerText := " Tab: 切换字段 | Alt+Enter: 保存"
	if e.HasNext() {
		footerText += " | N: 保存并编辑下一个"
	}
	if e.HasPrev() {
		footerText += " | P: 保存并编辑上一个"
	}
	footerText += " | Esc: 取消 "
	footerBar := EditorFooterStyle.
		Width(contentWidth).
		Render(footerText)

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

// renderPreview 渲染预览区域
func (e *EditorPanel) renderPreview() string {
	previewWidth := e.width - 8
	if previewWidth < 20 {
		previewWidth = 20
	}

	// 创建预览任务
	previewTask := &models.Task{
		Title:       e.titleInput.GetValue(),
		Status:      e.indexToStatus(e.statusSelect.GetSelected()),
		Priority:    e.indexToPriority(e.prioritySelect.GetSelected()),
		Description: e.descArea.GetValue(),
		UpdatedAt:   "预览",
	}

	// 使用 TaskCard 渲染预览
	card := NewTaskCard(previewTask, previewWidth)
	card.SetStyle(CardStyleNormal)

	// 预览标题
	previewTitle := lipgloss.NewStyle().
		Foreground(DimColor).
		Render("─── 预览 ───")

	previewBox := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("238")).
		Padding(1, 1).
		Render(card.Render())

	return lipgloss.JoinVertical(lipgloss.Left,
		previewTitle,
		previewBox,
	)
}

// RenderModal 以模态框形式渲染
func (e *EditorPanel) RenderModal(screenWidth, screenHeight int) string {
	// 计算模态框尺寸
	modalWidth := screenWidth * 60 / 100
	if modalWidth < 50 {
		modalWidth = 50
	}
	if modalWidth > 80 {
		modalWidth = 80
	}

	e.SetSize(modalWidth, 20)

	content := e.Render()

	// 居中显示
	return lipgloss.Place(
		screenWidth,
		screenHeight,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

// GetActiveField 获取当前激活的字段
func (e *EditorPanel) GetActiveField() EditorField {
	return e.activeField
}

// SetActiveField 设置激活字段
func (e *EditorPanel) SetActiveField(field EditorField) {
	e.activeField = field
	e.updateFieldActiveStates()
}

// IsNewTask 是否是新任务（没有原标题）
func (e *EditorPanel) IsNewTask() bool {
	return e.task == nil || e.task.Title == ""
}

// CycleStatus 循环切换状态（兼容旧接口）
func (e *EditorPanel) CycleStatus() {
	e.statusSelect.MoveDown()
	e.statusSelect.Confirm()
}

// CyclePriority 循环切换优先级（兼容旧接口）
func (e *EditorPanel) CyclePriority() {
	e.prioritySelect.MoveDown()
	e.prioritySelect.Confirm()
}

// RenderLegacy 渲染编辑面板（兼容旧接口）
func (e *EditorPanel) RenderLegacy() string {
	if e.width == 0 {
		e.width = 60
	}
	if e.height == 0 {
		e.height = 20
	}

	var content strings.Builder

	// 标题栏
	titleBar := PanelTitleBarStyle.Width(e.width - 4).Render(" 编辑任务")
	content.WriteString(titleBar)
	content.WriteString("\n")

	// 分隔线
	separator := lipgloss.NewStyle().
		Foreground(BorderColor).
		Render(strings.Repeat("─", e.width-4))
	content.WriteString(separator)
	content.WriteString("\n")

	// 字段区域
	fields := []struct {
		label string
		value string
		field EditorField
	}{
		{"标题", e.titleInput.GetValue(), FieldTitle},
		{"描述", e.getDescriptionPreview(), FieldDescription},
		{"优先级", e.prioritySelect.GetSelectedValue(), FieldPriority},
		{"状态", e.statusSelect.GetSelectedValue(), FieldStatus},
	}

	for _, f := range fields {
		line := e.renderField(f.label, f.value, f.field)
		content.WriteString(line)
		content.WriteString("\n")
	}

	content.WriteString("\n")

	// 快捷键提示
	hints := []string{
		"Tab: 下一字段",
		"Shift+Tab: 上一字段",
		"Enter: 保存",
		"Esc: 取消",
	}
	hintText := PanelFooterBarStyle.Width(e.width - 4).Render(strings.Join(hints, " | "))
	content.WriteString(hintText)

	// 容器样式
	box := PanelStyle.
		Width(e.width).
		Height(e.height).
		Render(content.String())

	return box
}

// getDescriptionPreview 获取描述预览
func (e *EditorPanel) getDescriptionPreview() string {
	desc := e.descArea.GetValue()
	if desc == "" {
		return ""
	}
	preview := strings.ReplaceAll(desc, "\n", " ")
	if len(preview) > 30 {
		preview = preview[:27] + "..."
	}
	return preview
}

// renderField 渲染单个字段
func (e *EditorPanel) renderField(label, value string, field EditorField) string {
	labelStyle := FieldLabelStyle
	valueStyle := FieldValueStyle

	// 如果是活动字段，添加高亮
	if e.activeField == field {
		labelStyle = labelStyle.Foreground(lipgloss.Color("86"))
		valueStyle = valueStyle.Foreground(lipgloss.Color("255"))

		// 对于标题和描述字段，添加光标
		if field == FieldTitle || field == FieldDescription {
			value += "|"
		}
	}

	// 为优先级和状态字段添加特殊样式
	if field == FieldPriority {
		value = e.renderPriorityValue()
	} else if field == FieldStatus {
		value = e.renderStatusValue()
	}

	return fmt.Sprintf("%s %s",
		labelStyle.Render(label+":"),
		valueStyle.Render(value),
	)
}

// renderPriorityValue 渲染优先级值
func (e *EditorPanel) renderPriorityValue() string {
	priority := e.indexToPriority(e.prioritySelect.GetSelected())
	var style lipgloss.Style
	switch priority {
	case models.PriorityHigh:
		style = PriorityHighStyle
	case models.PriorityMedium:
		style = PriorityMediumStyle
	case models.PriorityLow:
		style = PriorityLowStyle
	default:
		style = FieldValueStyle
	}

	value := e.prioritySelect.GetSelectedValue()
	if e.activeField == FieldPriority {
		value += " <" // 显示可切换提示
	}
	return style.Render(value)
}

// renderStatusValue 渲染状态值
func (e *EditorPanel) renderStatusValue() string {
	status := e.indexToStatus(e.statusSelect.GetSelected())
	var style lipgloss.Style
	var icon string
	switch status {
	case models.StatusTodo:
		style = StatusTodoStyle
		icon = "○"
	case models.StatusInProgress:
		style = StatusInProgressStyle
		icon = "◐"
	case models.StatusDone:
		style = StatusDoneStyle
		icon = "●"
	default:
		style = FieldValueStyle
		icon = "?"
	}

	value := fmt.Sprintf("%s %s", icon, e.statusSelect.GetSelectedValue())
	if e.activeField == FieldStatus {
		value += " <"
	}
	return style.Render(value)
}
