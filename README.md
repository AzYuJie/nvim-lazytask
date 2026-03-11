# lazyroadmap

<div align="center">

**终端中的交互式 Roadmap 管理工具**

[English](#english) | [中文](#中文)

</div>

---

<a name="中文"></a>
## 📖 简介

**lazyroadmap** 是一个用 Go 语言编写的终端 TUI（Terminal User Interface）应用，用于在命令行中管理项目路线图和任务。它提供了多种视图模式，让你可以直观地查看和管理任务进度。

### ✨ 主要特性

- 🎯 **多视图支持**
  - **时间线视图**：按时间顺序展示任务
  - **看板视图**：按状态分列展示（待办/进行中/已完成）
  - **网格视图**：紧凑的网格式任务展示

- ⌨️ **全键盘操作**
  - Vim 风格的快捷键
  - 快速任务创建、编辑和删除
  - 状态和优先级快速切换

- 💾 **Markdown 存储**
  - 使用 YAML front matter 格式
  - 便于版本控制
  - 易于阅读和编辑

- 🎨 **美观的终端界面**
  - 基于 Bubble Tea 框架
  - 彩色状态指示
  - 响应式布局

## 📦 安装

### 从源码编译

```bash
# 克隆仓库
git clone https://github.com/aizen/lazyroadmap.git
cd lazyroadmap

# 编译
go build -o lazyroadmap

# 安装到系统（可选）
sudo mv lazyroadmap /usr/local/bin/
```

### 直接运行

```bash
go run main.go your-roadmap.md
```

## 🚀 快速开始

### 创建新的 Roadmap

```bash
lazyroadmap my-project.roadmap.md
```

如果文件不存在，工具会自动创建。

### 打开现有 Roadmap

```bash
lazyroadmap path/to/existing.roadmap.md
```

## 🔗 与 Neovim 集成

lazyroadmap 可以很好地与 Neovim 集成，以下是几种推荐的方式：

### 方式一：使用内置终端

在 Neovim 中直接使用终端命令：

```vim
" 打开 lazyroadmap
:terminal lazyroadmap %:p

" 或者在新标签页中打开
:tab terminal lazyroadmap %:p
```

### 方式二：创建自定义命令

在你的 `init.vim` 或 `init.lua` 中添加：

**init.vim:**
```vim
" Roadmap 命令
command! -nargs=? Roadmap execute 'terminal lazyroadmap ' . (<q-args> != '' ? <q-args> : expand('%:p'))

" 快捷键映射
nnoremap <leader>rm :Roadmap<CR>
nnoremap <leader>rn :tabnew<CR>:terminal lazyroadmap<CR>
```

**init.lua:**
```lua
-- Roadmap 命令
vim.api.nvim_create_user_command('Roadmap', function(opts)
  local file = opts.args ~= '' and opts.args or vim.fn.expand('%:p')
  vim.cmd('terminal lazyroadmap ' .. file)
end, { nargs = '?' })

-- 快捷键映射
vim.keymap.set('n', '<leader>rm', ':Roadmap<CR>', { desc = 'Open lazyroadmap for current file' })
vim.keymap.set('n', '<leader>rn', ':tabnew<CR>:terminal lazyroadmap<CR>', { desc = 'Open lazyroadmap in new tab' })
```

### 方式三：自动识别 Roadmap 文件

自动在打开 `.roadmap.md` 文件时启动 lazyroadmap：

**init.lua:**
```lua
vim.api.nvim_create_autocmd('BufRead', {
  pattern = '*.roadmap.md',
  callback = function()
    vim.cmd('terminal lazyroadmap ' .. vim.fn.expand('%:p'))
  end
})
```

### 方式四：使用 Floaterm 插件

如果你使用 [vim-floaterm](https://github.com/voldikss/vim-floaterm)：

```vim
" 在浮动终端中打开
nnoremap <leader>rm :FloatermNew lazyroadmap %:p<CR>
```

### 方式五：使用 ToggleTerm 插件

如果你使用 [toggleterm.nvim](https://github.com/akinsho/toggleterm.nvim)：

```lua
local Terminal  = require('toggleterm.terminal').Terminal
local roadmap = Terminal:new({
  cmd = 'lazyroadmap',
  direction = 'float',
  float_opts = {
    border = 'curved',
  },
})

vim.keymap.set('n', '<leader>rm', function()
  roadmap:toggle()
end, { desc = 'Toggle lazyroadmap' })
```

### 推荐工作流

1. **项目根目录的 Roadmap**: 在项目根目录创建 `ROADMAP.md` 文件
2. **快速访问**: 使用 `<leader>rm` 快捷键快速打开
3. **版本控制**: 将 `.roadmap.md` 文件加入 Git 版本控制
4. **实时更新**: lazyroadmap 会自动保存更改，在 Neovim 中使用 `:e` 刷新文件内容

## ⌨️ 快捷键

### 全局快捷键

| 快捷键 | 功能 |
|--------|------|
| `?` | 显示/隐藏帮助 |
| `q` | 退出程序 |
| `1` | 切换到时间线视图 |
| `2` | 切换到看板视图 |
| `3` | 切换到网格视图 |
| `/` | 搜索任务 |
| `r` | 刷新数据 |

### 任务操作

| 快捷键 | 功能 |
|--------|------|
| `j` / `k` | 上下移动选择 |
| `n` | 新建任务 |
| `e` | 编辑任务 |
| `d` | 删除任务 |
| `s` | 切换任务状态 |
| `p` | 切换任务优先级 |
| `Enter` | 查看任务详情 |

### 看板视图专用

| 快捷键 | 功能 |
|--------|------|
| `h` / `l` | 左右切换列 |

### 编辑器模式

| 快捷键 | 功能 |
|--------|------|
| `Tab` | 切换到下一个字段 |
| `Shift+Tab` | 切换到上一个字段 |
| `Enter` | 在描述区域换行/其他区域保存 |
| `Ctrl+S` | 保存更改 |
| `Esc` | 取消编辑 |

## 📝 数据格式

lazyroadmap 使用 Markdown 文件存储任务，每个任务使用 YAML front matter 格式：

```markdown
---
title: 实现用户认证功能
status: in_progress
priority: high
created_at: 2026-03-10
updated_at: 2026-03-11
---

任务详细描述可以写在这里，支持多行文本。
---
title: 编写 API 文档
status: todo
priority: medium
created_at: 2026-03-11
updated_at: 2026-03-11
---

需要为所有 API 端点编写详细的文档。
```

### 任务字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `title` | string | 任务标题 |
| `status` | string | 任务状态：`todo` / `in_progress` / `done` |
| `priority` | string | 优先级：`low` / `medium` / `high` |
| `created_at` | string | 创建日期（YYYY-MM-DD） |
| `updated_at` | string | 更新日期（YYYY-MM-DD） |
| 描述内容 | string | YAML front matter 下方的文本 |

## 🛠️ 技术栈

- **语言**: Go 1.26+
- **UI 框架**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **样式库**: [Lipgloss](https://github.com/charmbracelet/lipgloss)
- **数据格式**: YAML + Markdown

## 🤝 贡献

欢迎贡献代码！请随时提交 Issue 或 Pull Request。

## 📄 许可证

MIT License

---

<a name="english"></a>
## 📖 Introduction

**lazyroadmap** is a terminal TUI (Terminal User Interface) application written in Go for managing project roadmaps and tasks in the command line. It provides multiple view modes for intuitive task management.

### ✨ Key Features

- 🎯 **Multiple View Support**
  - **Timeline View**: Display tasks in chronological order
  - **Kanban View**: Display by status columns (Todo/In Progress/Done)
  - **Grid View**: Compact grid-style task display

- ⌨️ **Full Keyboard Control**
  - Vim-style shortcuts
  - Quick task creation, editing, and deletion
  - Fast status and priority switching

- 💾 **Markdown Storage**
  - Uses YAML front matter format
  - Easy version control
  - Human-readable and editable

- 🎨 **Beautiful Terminal UI**
  - Based on Bubble Tea framework
  - Colorful status indicators
  - Responsive layout

## 📦 Installation

### Build from Source

```bash
# Clone the repository
git clone https://github.com/aizen/lazyroadmap.git
cd lazyroadmap

# Build
go build -o lazyroadmap

# Install system-wide (optional)
sudo mv lazyroadmap /usr/local/bin/
```

### Run Directly

```bash
go run main.go your-roadmap.md
```

## 🚀 Quick Start

### Create a New Roadmap

```bash
lazyroadmap my-project.roadmap.md
```

The tool will automatically create the file if it doesn't exist.

### Open an Existing Roadmap

```bash
lazyroadmap path/to/existing.roadmap.md
```

## 🔗 Integration with Neovim

lazyroadmap integrates seamlessly with Neovim. Here are several recommended approaches:

### Method 1: Using Built-in Terminal

Use the terminal command directly in Neovim:

```vim
" Open lazyroadmap
:terminal lazyroadmap %:p

" Or open in a new tab
:tab terminal lazyroadmap %:p
```

### Method 2: Create Custom Commands

Add to your `init.vim` or `init.lua`:

**init.vim:**
```vim
" Roadmap command
command! -nargs=? Roadmap execute 'terminal lazyroadmap ' . (<q-args> != '' ? <q-args> : expand('%:p'))

" Key mappings
nnoremap <leader>rm :Roadmap<CR>
nnoremap <leader>rn :tabnew<CR>:terminal lazyroadmap<CR>
```

**init.lua:**
```lua
-- Roadmap command
vim.api.nvim_create_user_command('Roadmap', function(opts)
  local file = opts.args ~= '' and opts.args or vim.fn.expand('%:p')
  vim.cmd('terminal lazyroadmap ' .. file)
end, { nargs = '?' })

-- Key mappings
vim.keymap.set('n', '<leader>rm', ':Roadmap<CR>', { desc = 'Open lazyroadmap for current file' })
vim.keymap.set('n', '<leader>rn', ':tabnew<CR>:terminal lazyroadmap<CR>', { desc = 'Open lazyroadmap in new tab' })
```

### Method 3: Auto-detect Roadmap Files

Automatically launch lazyroadmap when opening `.roadmap.md` files:

**init.lua:**
```lua
vim.api.nvim_create_autocmd('BufRead', {
  pattern = '*.roadmap.md',
  callback = function()
    vim.cmd('terminal lazyroadmap ' .. vim.fn.expand('%:p'))
  end
})
```

### Method 4: Using Floaterm Plugin

If you use [vim-floaterm](https://github.com/voldikss/vim-floaterm):

```vim
" Open in floating terminal
nnoremap <leader>rm :FloatermNew lazyroadmap %:p<CR>
```

### Method 5: Using ToggleTerm Plugin

If you use [toggleterm.nvim](https://github.com/akinsho/toggleterm.nvim):

```lua
local Terminal  = require('toggleterm.terminal').Terminal
local roadmap = Terminal:new({
  cmd = 'lazyroadmap',
  direction = 'float',
  float_opts = {
    border = 'curved',
  },
})

vim.keymap.set('n', '<leader>rm', function()
  roadmap:toggle()
end, { desc = 'Toggle lazyroadmap' })
```

### Recommended Workflow

1. **Project Root Roadmap**: Create a `ROADMAP.md` file in your project root
2. **Quick Access**: Use `<leader>rm` shortcut for quick access
3. **Version Control**: Add `.roadmap.md` files to Git version control
4. **Real-time Updates**: lazyroadmap auto-saves changes; use `:e` in Neovim to refresh file content

## 📝 Data Format

lazyroadmap uses Markdown files to store tasks, with each task using YAML front matter format:

```markdown
---
title: Implement User Authentication
status: in_progress
priority: high
created_at: 2026-03-10
updated_at: 2026-03-11
---

Detailed task description can be written here, supporting multi-line text.
```

### Task Fields

| Field | Type | Description |
|-------|------|-------------|
| `title` | string | Task title |
| `status` | string | Task status: `todo` / `in_progress` / `done` |
| `priority` | string | Priority: `low` / `medium` / `high` |
| `created_at` | string | Creation date (YYYY-MM-DD) |
| `updated_at` | string | Update date (YYYY-MM-DD) |
| Description | string | Text below YAML front matter |

## 🛠️ Tech Stack

- **Language**: Go 1.26+
- **UI Framework**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Style Library**: [Lipgloss](https://github.com/charmbracelet/lipgloss)
- **Data Format**: YAML + Markdown

## 🤝 Contributing

Contributions are welcome! Feel free to submit Issues or Pull Requests.

## 📄 License

MIT License
