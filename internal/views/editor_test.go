package views

import (
	"strings"
	"testing"

	"github.com/aizen/lazyroadmap/internal/models"
	"github.com/charmbracelet/x/ansi"
)

func TestEditorPanel_Render_showsPositionPreviewAndHints(t *testing.T) {
	panel := NewEditorPanel()
	panel.SetSize(70, 25)
	panel.SetActive(true)

	task := &models.Task{
		Title:     "编辑任务标题",
		Status:    models.StatusTodo,
		Priority:  models.PriorityMedium,
		UpdatedAt: "2026-03-11",
	}

	panel.SetTaskWithIndex(task, 0, 3)

	got := ansi.Strip(panel.Render())
	flat := strings.ReplaceAll(got, "\n", " ")

	for _, want := range []string{
		"编辑任务 (1/3)",
		"─── 预览 ───",
		"更新于 预览",
		"Ctrl+S: 保存",
		"N: 保存并编辑下一个",
	} {
		if !strings.Contains(flat, want) {
			t.Fatalf("Render() missing %q.\nGot:\n%s", want, got)
		}
	}

	if strings.Contains(flat, "保存并编辑上一个") {
		t.Fatalf("Render() should not include prev hint for first task.\nGot:\n%s", got)
	}
}

func TestEditorPanel_Render_middleTask_showsPrevAndNextHints(t *testing.T) {
	panel := NewEditorPanel()
	panel.SetSize(70, 25)
	panel.SetActive(true)

	task := &models.Task{
		Title:     "中间任务",
		Status:    models.StatusInProgress,
		Priority:  models.PriorityHigh,
		UpdatedAt: "2026-03-11",
	}

	panel.SetTaskWithIndex(task, 1, 3)

	got := ansi.Strip(panel.Render())
	flat := strings.ReplaceAll(got, "\n", " ")
	if !strings.Contains(flat, "N: 保存并编辑下一个") {
		t.Fatalf("Render() missing %q.\nGot:\n%s", "N: 保存并编辑下一个", got)
	}
	if !strings.Contains(flat, "P:") || !strings.Contains(flat, "保存并编辑上一个") {
		t.Fatalf("Render() missing prev hint.\nGot:\n%s", got)
	}
}
