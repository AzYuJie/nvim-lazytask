package views

import (
	"strings"
	"testing"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func TestGridView_Render_compactRowDoesNotShowUpdatedAt(t *testing.T) {
	tasks := []*models.Task{
		{Title: "任务标题", Status: models.StatusTodo, Priority: models.PriorityHigh, UpdatedAt: "2026-03-11"},
	}
	view := NewGridView(tasks)
	view.SetSize(80, 20)

	got := ansi.Strip(view.Render())
	if strings.Contains(got, "03-11") {
		t.Fatalf("Render() should not show UpdatedAt in compact card row.\nGot:\n%s", got)
	}
}
