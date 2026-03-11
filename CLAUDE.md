# lazyroadmap - Claude Code 项目指南

本文档为 Claude Code 或其他 AI 助手提供关于 lazyroadmap 项目的详细信息和工作指南。

## 项目概述

**lazyroadmap** 是一个用 Go 语言编写的终端 TUI 应用程序，用于管理项目路线图和任务。它使用 Markdown 文件作为数据存储格式，支持多种视图模式（时间线、看板、网格）来展示和管理任务。

### 核心价值

- **轻量级**：纯终端应用，无依赖外部服务
- **版本控制友好**：使用 Markdown 文件存储，天然支持 Git
- **高效操作**：全键盘操作，Vim 风格快捷键
- **多视角**：三种视图模式满足不同场景需求

## 项目结构

```
lazyroadmap/
├── main.go                 # 程序入口，参数解析
├── go.mod                  # Go 模块定义
├── go.sum                  # 依赖校验
├── internal/               # 内部包
│   ├── app/               # 应用核心逻辑
│   │   ├── app.go        # 主应用模型和视图渲染
│   │   └── update.go     # 状态更新和事件处理
│   ├── models/           # 数据模型
│   │   └── task.go       # 任务结构体和业务逻辑
│   ├── parser/           # 文件解析器
│   │   └── roadmap.go    # Markdown/YAML 解析和序列化
│   ├── views/            # 视图组件
│   │   ├── timeline.go   # 时间线视图
│   │   ├── kanban.go     # 看板视图
│   │   ├── grid.go       # 网格视图
│   │   ├── detail.go     # 任务详情模态框
│   │   ├── editor.go     # 任务编辑器面板
│   │   ├── selector.go   # 选择器组件
│   │   └── styles.go     # 样式定义
│   └── keymap/           # 快捷键映射
│       └── keymap.go     # 快捷键配置
└── cmd/                   # 命令行相关（预留）
```

## 技术架构

### 核心技术栈

- **Go 1.26+**：主要编程语言
- **Bubble Tea**：TUI 框架（Elm 架构）
- **Lipgloss**：终端样式库
- **gopkg.in/yaml.v3**：YAML 解析

### 架构模式

项目采用 **Elm 架构**（由 Bubble Tea 框架实现）：

```
Model (状态) → Update (消息处理) → View (渲染)
     ↑                                    ↓
     └──────────── Msg (消息) ←───────────┘
```

- **Model**：应用状态（`internal/app/app.go`）
- **Update**：消息处理（`internal/app/update.go`）
- **View**：视图渲染（各视图组件在 `internal/views/`）

### 数据流

1. **读取**：`parser.ParseFile()` → 解析 Markdown 文件 → 返回 `[]Task`
2. **修改**：用户操作 → 更新 `Model.Tasks` → `parser.SaveFile()` → 写入文件
3. **渲染**：`Model` → 视图组件 → 终端输出

## 核心功能实现

### 1. 任务状态管理

```go
// 三种状态
const (
    StatusTodo       Status = "todo"
    StatusInProgress Status = "in_progress"
    StatusDone       Status = "done"
)

// 循环切换：todo → in_progress → done → todo
func (t *Task) CycleStatus()
```

### 2. 优先级管理

```go
// 三种优先级
const (
    PriorityLow    Priority = "low"
    PriorityMedium Priority = "medium"
    PriorityHigh   Priority = "high"
)

// 循环切换：low → medium → high → low
func (t *Task) CyclePriority()
```

### 3. 文件格式

使用 YAML front matter 格式存储任务：

```markdown
---
title: 任务标题
status: todo
priority: high
created_at: 2026-03-11
updated_at: 2026-03-11
---

任务描述（支持多行）
```

解析流程：
1. 使用正则表达式分割任务块
2. 解析 YAML front matter 到 `Task` 结构体
3. 提取描述内容

### 4. 视图切换

支持三种视图模式：
- **ViewList（时间线）**：按时间顺序垂直展示任务
- **ViewKanban（看板）**：三列布局（待办/进行中/已完成）
- **ViewGantt（网格）**：紧凑的网格展示

### 5. 编辑器模式

提供了两种编辑方式：
- **简单编辑**：直接修改单个字段
- **高级编辑器**：全功能编辑面板（支持 Tab 切换字段）

## 开发指南

### 环境要求

- Go 1.26 或更高版本
- 支持 ANSI 转义序列的终端

### 本地开发

```bash
# 运行
go run main.go test.md

# 编译
go build -o lazyroadmap

# 测试
./lazyroadmap test.md
```

### 添加新功能

#### 添加新的任务字段

1. 在 `internal/models/task.go` 中添加字段：
```go
type Task struct {
    // ...
    NewField string `yaml:"new_field,omitempty"`
}
```

2. 更新 `ToYAMLFrontMatter()` 方法
3. 更新解析器（如需要）
4. 更新视图组件以显示新字段

#### 添加新视图

1. 在 `internal/views/` 创建新视图文件
2. 实现视图接口：
```go
type NewView struct {
    tasks []*models.Task
    width, height int
    cursor int
}

func (v *NewView) SetTasks(tasks []*models.Task)
func (v *NewView) SetSize(width, height int)
func (v *NewView) Render() string
func (v *NewView) MoveUp()
func (v *NewView) MoveDown()
func (v *NewView) GetSelectedTask() *models.Task
func (v *NewView) GetSelectedTaskIndex() int
```

3. 在 `internal/app/app.go` 中注册视图
4. 添加视图切换快捷键

#### 添加新快捷键

1. 在 `internal/keymap/keymap.go` 中定义
2. 在 `internal/app/update.go` 中处理按键事件

### 代码风格

- 遵循 Go 标准代码规范
- 使用有意义的变量名
- 添加必要的注释（特别是导出函数）
- 保持函数简洁（单一职责）

## 常见任务

### 修复 Bug

1. 在 `test.md` 中复现问题
2. 使用调试日志定位问题
3. 修复相关代码
4. 测试验证

### 优化性能

- 避免不必要的重新渲染
- 使用指针传递大对象
- 缓存计算结果

### 添加测试

```bash
# 创建测试文件
touch internal/models/task_test.go

# 运行测试
go test ./internal/models
```

## 已知限制

1. **文件锁定**：多进程同时编辑同一文件可能导致数据冲突
2. **大文件性能**：任务数量过多时，渲染可能变慢
3. **Unicode 支持**：某些特殊字符可能显示异常

## 未来计划

- [ ] 支持任务标签/分类
- [ ] 任务依赖关系
- [ ] 导出功能（HTML、PDF）
- [ ] 主题自定义
- [ ] 任务搜索高亮
- [ ] 撤销/重做功能

## 与 AI 协作的注意事项

### 理解上下文

- 这是一个**终端 TUI 应用**，不是 Web 应用
- 使用 **Bubble Tea 框架**的 Elm 架构
- 数据存储在 **Markdown 文件**中，不是数据库

### 代码修改建议

1. **保持架构一致性**：遵循 Elm 架构模式
2. **注意类型安全**：Go 是强类型语言
3. **考虑终端兼容性**：使用 Lipgloss 处理样式
4. **维护快捷键一致性**：遵循 Vim 风格

### 常见问题解决

**问题**：修改后界面不更新
**解决**：确保在 `Update()` 方法中返回新的 Model

**问题**：任务保存失败
**解决**：检查 YAML 格式是否正确，确保所有必需字段都有值

**问题**：快捷键冲突
**解决**：检查 `keymap.go` 中的绑定，确保没有重复

## 相关资源

- [Bubble Tea 文档](https://github.com/charmbracelet/bubbletea)
- [Lipgloss 文档](https://github.com/charmbracelet/lipgloss)
- [YAML 规范](https://yaml.org/spec/)

## 联系方式

- 项目地址：https://github.com/aizen/lazyroadmap
- 问题反馈：通过 GitHub Issues

---

**最后更新**：2026-03-11
**文档版本**：1.0
