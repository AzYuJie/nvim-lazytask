package keymap

import "github.com/charmbracelet/bubbles/key"

// GlobalKeyMap 全局快捷键
type GlobalKeyMap struct {
	Help    key.Binding
	View1   key.Binding
	View2   key.Binding
	Quit    key.Binding
	Search  key.Binding
	Refresh key.Binding
}

// TaskKeyMap 任务操作快捷键
type TaskKeyMap struct {
	Up       key.Binding
	Down     key.Binding
	New      key.Binding
	Edit     key.Binding
	Delete   key.Binding
	Detail   key.Binding
	Status   key.Binding
	Priority key.Binding
}

// KanbanKeyMap 看板视图快捷键
type KanbanKeyMap struct {
	Left  key.Binding
	Right key.Binding
}

// KeyMap 完整快捷键映射
type KeyMap struct {
	Global GlobalKeyMap
	Task   TaskKeyMap
	Kanban KanbanKeyMap
}

// DefaultKeyMap 返回默认快捷键映射
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Global: GlobalKeyMap{
			Help: key.NewBinding(
				key.WithKeys("?"),
				key.WithHelp("?", "帮助"),
			),
			View1: key.NewBinding(
				key.WithKeys("1"),
				key.WithHelp("1", "任务列表"),
			),
			View2: key.NewBinding(
				key.WithKeys("2"),
				key.WithHelp("2", "看板视图"),
			),
			Quit: key.NewBinding(
				key.WithKeys("q"),
				key.WithHelp("q", "退出"),
			),
			Search: key.NewBinding(
				key.WithKeys("/"),
				key.WithHelp("/", "搜索"),
			),
			Refresh: key.NewBinding(
				key.WithKeys("r"),
				key.WithHelp("r", "刷新"),
			),
		},
		Task: TaskKeyMap{
			Up: key.NewBinding(
				key.WithKeys("k"),
				key.WithHelp("k", "向上"),
			),
			Down: key.NewBinding(
				key.WithKeys("j"),
				key.WithHelp("j", "向下"),
			),
			New: key.NewBinding(
				key.WithKeys("n"),
				key.WithHelp("n", "新建任务"),
			),
			Edit: key.NewBinding(
				key.WithKeys("e"),
				key.WithHelp("e", "编辑任务"),
			),
			Delete: key.NewBinding(
				key.WithKeys("d"),
				key.WithHelp("d", "删除任务"),
			),
			Detail: key.NewBinding(
				key.WithKeys("enter"),
				key.WithHelp("enter", "查看详情"),
			),
			Status: key.NewBinding(
				key.WithKeys("s"),
				key.WithHelp("s", "切换状态"),
			),
			Priority: key.NewBinding(
				key.WithKeys("p"),
				key.WithHelp("p", "切换优先级"),
			),
		},
		Kanban: KanbanKeyMap{
			Left: key.NewBinding(
				key.WithKeys("h"),
				key.WithHelp("h", "向左"),
			),
			Right: key.NewBinding(
				key.WithKeys("l"),
				key.WithHelp("l", "向右"),
			),
		},
	}
}
