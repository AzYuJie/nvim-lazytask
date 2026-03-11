package views

import (
	"strings"
	"testing"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func TestTimelineView_Render_usesTaskListTitle(t *testing.T) {
	tasks := []*models.Task{
		{Title: "T1", Status: models.StatusTodo, Priority: models.PriorityLow, CreatedAt: "2026-03-01", UpdatedAt: "2026-03-11"},
	}
	view := NewTimelineView(tasks)
	view.SetSize(80, 30)

	got := ansi.Strip(view.Render())
	if !strings.Contains(got, "任务列表") {
		t.Fatalf("Render() should contain %q.\nGot:\n%s", "任务列表", got)
	}
}

func TestTimelineView_Render_sortsByUpdatedAtDescending(t *testing.T) {
	t1 := &models.Task{Title: "较新", Status: models.StatusTodo, Priority: models.PriorityMedium, CreatedAt: "2026-03-01", UpdatedAt: "2026-03-11"}
	t2 := &models.Task{Title: "较旧", Status: models.StatusDone, Priority: models.PriorityHigh, CreatedAt: "2026-03-05", UpdatedAt: "2026-03-10"}

	view := NewTimelineView([]*models.Task{t2, t1})
	view.SetSize(80, 40)

	got := ansi.Strip(view.Render())
	newIdx := strings.Index(got, "较新")
	oldIdx := strings.Index(got, "较旧")
	if newIdx == -1 || oldIdx == -1 {
		t.Fatalf("Render() should contain both task titles.\nGot:\n%s", got)
	}
	if newIdx > oldIdx {
		t.Fatalf("Expected newer task to appear before older task.\nGot:\n%s", got)
	}
}

func TestTimelineView_Render_doesNotShowDateGrouping(t *testing.T) {
	tasks := []*models.Task{
		{Title: "T1", Status: models.StatusTodo, Priority: models.PriorityLow, CreatedAt: "2026-03-01", UpdatedAt: "2026-03-11"},
		{Title: "T2", Status: models.StatusTodo, Priority: models.PriorityLow, CreatedAt: "2026-03-02", UpdatedAt: "2026-03-10"},
	}
	view := NewTimelineView(tasks)
	view.SetSize(80, 40)

	got := ansi.Strip(view.Render())
	if strings.Contains(got, "📅") {
		t.Fatalf("Render() should not show date grouping icon.\nGot:\n%s", got)
	}
}
