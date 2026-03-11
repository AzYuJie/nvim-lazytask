package parser

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/aizen/lazyroadmap/internal/models"
	"gopkg.in/yaml.v3"
)

// frontMatterRegex 匹配 YAML front matter
var frontMatterRegex = regexp.MustCompile(`(?s)^---\s*\n(.*?)\n---\s*\n?(.*)`)

// ParseFile 解析 .roadmap.md 文件，返回任务列表
func ParseFile(path string) ([]models.Task, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %w", err)
	}

	// 如果文件为空，返回空列表
	if len(bytes.TrimSpace(content)) == 0 {
		return []models.Task{}, nil
	}

	return ParseContent(string(content))
}

// ParseContent 解析文件内容
func ParseContent(content string) ([]models.Task, error) {
	var tasks []models.Task

	// 分割多个任务块
	blocks := splitTaskBlocks(content)

	for _, block := range blocks {
		task, err := parseTaskBlock(block)
		if err != nil {
			// 跳过解析失败的块，继续处理其他任务
			continue
		}
		if task != nil {
			tasks = append(tasks, *task)
		}
	}

	return tasks, nil
}

// splitTaskBlocks 将文件内容分割为多个任务块
// 每个任务块以 "---" 开头的 YAML front matter 开始
func splitTaskBlocks(content string) []string {
	var blocks []string
	lines := strings.Split(content, "\n")

	var currentBlock strings.Builder
	inFrontMatter := false
	foundFirstDelimiter := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if trimmed == "---" {
			if !foundFirstDelimiter {
				// 第一个 ---
				foundFirstDelimiter = true
				inFrontMatter = true
				currentBlock.WriteString(line + "\n")
			} else if inFrontMatter {
				// 第二个 ---，front matter 结束
				inFrontMatter = false
				currentBlock.WriteString(line + "\n")
			} else {
				// 新的任务块开始，保存当前块并开始新块
				if currentBlock.Len() > 0 {
					blocks = append(blocks, currentBlock.String())
				}
				currentBlock.Reset()
				inFrontMatter = true
				currentBlock.WriteString(line + "\n")
			}
		} else {
			currentBlock.WriteString(line + "\n")
		}
	}

	// 添加最后一个块
	if currentBlock.Len() > 0 {
		blocks = append(blocks, currentBlock.String())
	}

	return blocks
}

// parseTaskBlock 解析单个任务块
func parseTaskBlock(block string) (*models.Task, error) {
	matches := frontMatterRegex.FindStringSubmatch(block)
	if len(matches) < 3 {
		return nil, fmt.Errorf("无效的任务块格式")
	}

	frontMatter := matches[1]
	description := strings.TrimSpace(matches[2])

	var task models.Task
	if err := yaml.Unmarshal([]byte(frontMatter), &task); err != nil {
		return nil, fmt.Errorf("解析 YAML 失败: %w", err)
	}

	task.Description = description

	// 设置默认值
	if task.Status == "" {
		task.Status = models.StatusTodo
	}
	if task.Priority == "" {
		task.Priority = models.PriorityMedium
	}

	return &task, nil
}

// SaveFile 保存任务列表到文件
func SaveFile(path string, tasks []models.Task) error {
	var content strings.Builder

	for i, task := range tasks {
		if i > 0 {
			content.WriteString("\n")
		}
		content.WriteString(task.ToYAMLFrontMatter())
	}

	return os.WriteFile(path, []byte(content.String()), 0644)
}

// CreateEmptyFile 创建空的 .roadmap.md 文件
func CreateEmptyFile(path string) error {
	template := `---
title: 初始任务
status: todo
priority: medium
created_at: %s
updated_at: %s
---

开始规划你的项目 roadmap
`
	now := getNowDate()
	content := fmt.Sprintf(template, now, now)
	return os.WriteFile(path, []byte(content), 0644)
}

// getNowDate 获取当前日期字符串
func getNowDate() string {
	return time.Now().Format("2006-01-02")
}
