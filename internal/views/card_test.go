package views

import (
	"strings"
	"testing"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func TestTaskCard_RenderNormal_containsTitleTagsAndDate(t *testing.T) {
	task := &models.Task{
		Title:     "示例任务",
		Status:    models.StatusTodo,
		Priority:  models.PriorityHigh,
		UpdatedAt: "2026-03-11",
	}

	card := NewTaskCard(task, 50)
	card.SetStyle(CardStyleNormal)

	got := ansi.Strip(card.Render())

	for _, want := range []string{
		"示例任务",
		"○ TODO",
		"▲ 高",
		"更新于 2026-03-11",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("Render() missing %q.\nGot:\n%s", want, got)
		}
	}
}

func TestTaskCard_RenderDetailed_emptyDescription_showsNoDescription(t *testing.T) {
	task := &models.Task{
		Title:     "无描述任务",
		Status:    models.StatusInProgress,
		Priority:  models.PriorityMedium,
		UpdatedAt: "2026-03-11",
	}

	card := NewTaskCard(task, 60)
	card.SetStyle(CardStyleDetailed)

	got := ansi.Strip(card.Render())
	if !strings.Contains(got, "无描述") {
		t.Fatalf("Render() should contain %q.\nGot:\n%s", "无描述", got)
	}
}

func TestTaskCard_RenderCompact_smallWidth_doesNotPanic(t *testing.T) {
	task := &models.Task{
		Title:     "很长很长的标题用于触发截断逻辑",
		Status:    models.StatusDone,
		Priority:  models.PriorityLow,
		UpdatedAt: "2026-03-11",
	}

	card := NewTaskCard(task, 12)
	card.SetStyle(CardStyleCompact)
	card.SetSelected(true)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Render() panicked: %v", r)
		}
	}()

	_ = card.Render()
}
