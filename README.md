# asm - 别名管理器 (Alias Manager)

`asm` 是一个简单而强大的命令行工具，旨在帮助你高效地管理 Shell 别名。它提供了一个基于终端的用户界面 (TUI)，用于创建、编辑和删除别名，确保你的 Shell 环境保持整洁和最新。

## License

MIT

## 功能特性

- **交互式 TUI**：基于 [Bubble Tea](https://github.com/charmbracelet/bubbletea) 构建的整洁、键盘驱动的界面。
- **安全删除**：删除别名时提供二次确认，防止误操作。
- **临时禁用**：支持一键临时禁用所有受管理的别名。
- **自动加载**：新开启终端时自动加载已配置的别名，无需手动干预。
- **即时更新**：退出程序后，自动在当前 Shell 会话中更新别名。
- **JSON 配置**：别名存储在简单的 JSON 文件 (`~/.config/asm.json`) 中，便于备份或分享。

## 安装

### 下载二进制文件（推荐）

从 [GitHub Releases](https://github.com/kiry163/asm/releases) 下载对应平台的压缩包：

- `asm_<version>_darwin_amd64.tar.gz`
- `asm_<version>_darwin_arm64.tar.gz`
- `asm_<version>_linux_amd64.tar.gz`
- `asm_<version>_linux_arm64.tar.gz`

解压后将 `asm` 移动到你的 `PATH` 中。

### 使用 Go 安装

确保 `$GOPATH/bin` 或 `$HOME/go/bin` 已经在你的 `PATH` 中，然后运行：

```bash
go install github.com/kiry163/asm/cmd/asm@latest
```

### 从源码编译

```bash
# 克隆仓库
git clone https://github.com/kiry163/asm.git
cd asm

# 编译
go build -o asm ./cmd/asm

# (可选) 移动到 PATH
sudo mv asm /usr/local/bin/
```

## 配置 Shell

为了让 `asm` 能够在当前 Shell 会话中生效并自动加载别名，你需要添加初始化脚本。

将以下内容添加到你的 `.zshrc` 或 `.bashrc`：

```bash
# asm configuration
source <(asm init)
```

然后重新加载配置：

```bash
source ~/.zshrc
```

如果你使用 Bash，则通常是：

```bash
source ~/.bashrc
```

## 使用说明

在终端中输入 `asm` 启动管理器：

```bash
asm
```

### 常用命令

- `asm`：启动管理界面。
- `asm add NAME COMMAND [DESCRIPTION]`：添加别名。
- `asm list`：列出所有别名。
- `asm rm NAME`：删除别名。
- `asm off`：临时禁用所有由 `asm` 管理的别名（当前终端有效）。
- `asm path`：输出配置文件路径。
- `asm version`：输出版本号。

示例：

```bash
asm add g git "git shortcut"
asm list
asm rm g
```

### 快捷键 (TUI)

- **`a`**: 添加新别名。
- **`d`**: 删除当前选中的别名（需二次确认）。
- **`Enter`**: 编辑当前选中的别名。
- **`Esc`**: 取消输入、返回列表或在删除确认时取消。
- **`y` / `Y`**: 在删除确认时确认删除。
- **`Tab` / `Shift+Tab`**: 在表单字段之间切换。
- **`q`** 或 **`Ctrl+C`**: 退出应用程序。

## 配置

你的别名存储在 `~/.config/asm.json` 文件中。

`asm.json` 示例：
```json
[
  {
    "name": "g",
    "command": "git",
    "description": "git 缩写"
  },
  {
    "name": "ll",
    "command": "ls -la",
    "description": "列出所有文件"
  }
]
```

## 常见问题

### `asm: command not found`

确认 Go 安装目录已经加入 `PATH`：

```bash
export PATH="$HOME/go/bin:$PATH"
```

然后重新打开终端，或重新加载你的 shell 配置文件。

### `asm off` 没有效果

`asm off` 需要通过 shell 初始化脚本定义的函数来修改当前 shell 会话。确认你的 `.zshrc` 或 `.bashrc` 中包含：

```bash
source <(asm init)
```

修改后重新加载配置：

```bash
source ~/.zshrc
```

### 查看配置文件位置

```bash
asm path
```
