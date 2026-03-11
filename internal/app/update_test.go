package app

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/aizen/lazyroadmap/internal/parser"
)

func writeRoadmapFile(t *testing.T, tasks []models.Task) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "test.md")
	if err := parser.SaveFile(path, tasks); err != nil {
		t.Fatalf("SaveFile() failed: %v", err)
	}
	return path
}

func TestHandleNewTask_opensEditorMode(t *testing.T) {
	path := writeRoadmapFile(t, []models.Task{
		{Title: "已有任务", Status: models.StatusTodo, Priority: models.PriorityMedium, CreatedAt: "2026-03-10", UpdatedAt: "2026-03-10"},
	})

	model := InitialModel(path)
	model.Width = 80
	model.Height = 30

	updated, _ := (&model).handleNewTask()
	m, ok := updated.(*Model)
	if !ok {
		t.Fatalf("expected *Model, got %T", updated)
	}

	if !m.EditorMode {
		t.Fatalf("expected EditorMode = true")
	}
	if m.EditorPanel.GetTotalTasks() != len(m.Tasks) {
		t.Fatalf("expected totalTasks = %d, got %d", len(m.Tasks), m.EditorPanel.GetTotalTasks())
	}
	if m.EditorPanel.GetTaskIndex() != len(m.Tasks)-1 {
		t.Fatalf("expected taskIndex = %d, got %d", len(m.Tasks)-1, m.EditorPanel.GetTaskIndex())
	}
	if handled := m.EditorPanel.HandleKey("", 'x'); !handled {
		t.Fatalf("expected editor panel to be active and handle input")
	}
}

func TestHandleEditTask_setsEditorPanelPositionAndActive(t *testing.T) {
	path := writeRoadmapFile(t, []models.Task{
		{Title: "T1", Status: models.StatusTodo, Priority: models.PriorityLow, CreatedAt: "2026-03-09", UpdatedAt: "2026-03-09"},
		{Title: "T2", Status: models.StatusInProgress, Priority: models.PriorityHigh, CreatedAt: "2026-03-10", UpdatedAt: "2026-03-10"},
		{Title: "T3", Status: models.StatusDone, Priority: models.PriorityMedium, CreatedAt: "2026-03-11", UpdatedAt: "2026-03-11"},
	})

	model := InitialModel(path)
	model.Width = 80
	model.Height = 30
	model.CurrentView = ViewList
	model.timelineView.MoveUp()
	model.Cursor = model.timelineView.GetSelectedTaskIndex()

	updated, _ := (&model).handleEditTask()
	m, ok := updated.(*Model)
	if !ok {
		t.Fatalf("expected *Model, got %T", updated)
	}

	if !m.EditorMode {
		t.Fatalf("expected EditorMode = true")
	}
	if m.EditorPanel.GetTotalTasks() != len(m.Tasks) {
		t.Fatalf("expected totalTasks = %d, got %d", len(m.Tasks), m.EditorPanel.GetTotalTasks())
	}
	if m.EditorPanel.GetTaskIndex() != 1 {
		t.Fatalf("expected taskIndex = 1, got %d", m.EditorPanel.GetTaskIndex())
	}
	if handled := m.EditorPanel.HandleKey("", 'x'); !handled {
		t.Fatalf("expected editor panel to be active and handle input")
	}
}

func TestHandleEditorInput_esc_deactivatesEditorPanel(t *testing.T) {
	path := writeRoadmapFile(t, []models.Task{
		{Title: "T1", Status: models.StatusTodo, Priority: models.PriorityMedium, CreatedAt: "2026-03-11", UpdatedAt: "2026-03-11"},
	})

	model := InitialModel(path)
	model.Width = 80
	model.Height = 30
	model.EditorMode = true
	model.EditorPanel.SetActive(true)

	updated, _ := (&model).handleEditorInput(tea.KeyMsg{Type: tea.KeyEsc})
	m, ok := updated.(*Model)
	if !ok {
		t.Fatalf("expected *Model, got %T", updated)
	}

	if m.EditorMode {
		t.Fatalf("expected EditorMode = false")
	}
	if handled := m.EditorPanel.HandleKey("", 'x'); handled {
		t.Fatalf("expected editor panel to be inactive after esc")
	}
}
