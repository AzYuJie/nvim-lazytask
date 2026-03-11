package app

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderKeyHints_editorMode_includesNP(t *testing.T) {
	m := Model{EditorMode: true}

	got := ansi.Strip(m.renderKeyHints())
	if !strings.Contains(got, "N:保存+下一个") || !strings.Contains(got, "P:保存+上一个") {
		t.Fatalf("renderKeyHints() should include N/P hints in editor mode.\nGot:\n%s", got)
	}
}
