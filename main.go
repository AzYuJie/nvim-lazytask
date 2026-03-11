package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/aizen/lazyroadmap/internal/app"
)

func main() {
	// 检查参数
	if len(os.Args) < 2 {
		fmt.Println("Usage: lazyroadmap <path-to-.roadmap.md>")
		fmt.Println("\nExample:")
		fmt.Println("  lazyroadmap /path/to/project/.roadmap.md")
		os.Exit(1)
	}

	path := os.Args[1]

	// 检查文件是否存在，不存在则创建
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// 确保目录存在
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating directory: %v\n", err)
			os.Exit(1)
		}
		// 创建空文件
		if err := os.WriteFile(path, []byte{}, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating file: %v\n", err)
			os.Exit(1)
		}
	}

	// 创建并运行 TUI
	p := tea.NewProgram(
		app.InitialModel(path),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
