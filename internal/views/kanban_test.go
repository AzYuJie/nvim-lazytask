package views

import (
	"strings"
	"testing"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func TestKanbanView_Render_usesTaskCard(t *testing.T) {
	tasks := []*models.Task{
		{Title: "TODO 任务", Status: models.StatusTodo, Priority: models.PriorityHigh, UpdatedAt: "2026-03-11"},
		{Title: "进行中任务", Status: models.StatusInProgress, Priority: models.PriorityMedium, UpdatedAt: "2026-03-10"},
		{Title: "完成任务", Status: models.StatusDone, Priority: models.PriorityLow, UpdatedAt: "2026-03-09"},
	}
	view := NewKanbanView(tasks)
	view.SetSize(90, 20)

	got := ansi.Strip(view.Render())
	if !strings.Contains(got, "更新于 2026-03-11") {
		t.Fatalf("Render() should include TaskCard date line.\nGot:\n%s", got)
	}
}

func TestKanbanView_Render_limitsVisibleCardsAndShowsMoreHint(t *testing.T) {
	var tasks []*models.Task
	for i := 0; i < 10; i++ {
		tasks = append(tasks, &models.Task{
			Title:     "任务",
			Status:    models.StatusTodo,
			Priority:  models.PriorityMedium,
			UpdatedAt: "2026-03-11",
		})
	}

	view := NewKanbanView(tasks)
	view.SetSize(90, 15)

	got := ansi.Strip(view.Render())
	if !strings.Contains(got, "还有") {
		t.Fatalf("Render() should show more hint when tasks exceed visible range.\nGot:\n%s", got)
	}
}
