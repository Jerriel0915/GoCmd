package command

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

type CmdFunc func(args []string)

var (
	Commands map[string]CmdFunc
	trie     *utils.Trie
)

// 初始化
func init() {
	// 注册内部函数
	Commands = map[string]CmdFunc{
		"echo": HandleEcho,
		"exit": HandleExit,
		"type": HandleType,
		"pwd":  HandlePwd,
		"cd":   HandleCd,
	}

	trie = utils.NewTrie()
	commands := []string{"echo", "exit", "type", "pwd", "cd"}
	trie.BatchInsert(commands)

}

// ================== 命令处理函数 ===================

// HandleEcho 处理 Echo 命令
func HandleEcho(args []string) {
	rest := strings.Join(args, " ")
	fmt.Fprintln(os.Stdout, rest)
}

// HandleExit 处理 Exit 命令
func HandleExit(args []string) {
	os.Exit(0)
}

// HandleType 处理 type 命令
func HandleType(args []string) {
	if Commands[args[0]] != nil {
		fmt.Fprintln(os.Stdout, args[0]+" is a shell builtin")
	} else if path, ok := utils.FindFileInPath(args[0]); ok {
		fmt.Fprintln(os.Stdout, args[0]+" is "+path)
	} else {
		fmt.Fprintln(os.Stdout, args[0]+": not found")
	}
}

// HandlePwd 处理 pwd 命令
func HandlePwd(args []string) {
	// 获取工作路径
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	fmt.Fprintln(os.Stdout, dir)
}

// HandleCd 处理 cd 命令
func HandleCd(args []string) {
	path := args[0]
	// 目标目录为空则返回
	if path == "" {
		return
	}
	// 切换到主目录
	if path == "~" {
		path = os.Getenv("HOME")
	}
	// 转化为绝对路径
	absPath, _ := filepath.Abs(path)

	_, err := os.Open(absPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stdout, "cd: "+path+": No such file or directory")
		}
		return
	}
	err = os.Chdir(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Can not change dir to %s, err: %v", path, err)
	}
}
