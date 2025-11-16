package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type cmdFunc func(args []string)

var commands map[string]cmdFunc

// 初始化
func init() {
	// 注册函数
	commands = map[string]cmdFunc{
		"echo": handleEcho,
		"exit": handleExit,
		"type": handleType,
		"pwd":  handlePwd,
		"cd":   handleCd,
	}

	fmt.Fprint(os.Stdout, "$ ")
}

// 主程序
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		// 读取一行命令
		commandLine := scanner.Text()

		// 空命令行不做处理
		if commandLine == "" {
			fmt.Fprint(os.Stdout, "$ ")
			continue
		}

		// 将命令行按空格分割
		// 第 0 个分割后的串为命令
		command := strings.Split(commandLine, " ")[0]
		// 后续的为参数, 如原串不包含更多空格则返回空切片
		args := strings.Split(commandLine, " ")[1:]

		// 使用 map 映射为函数
		if commandFunc, findInMap := commands[command]; findInMap {
			// 若为内部函数，则执行
			commandFunc(args)
		} else if _, findInPath := findFileInPath(command); findInPath {
			// 若为外部程序，则找到并执行
			output, err := exec.Command(command, args...).CombinedOutput()
			if err != nil {
				return
			}
			fmt.Fprint(os.Stdout, string(output))
		} else {
			fmt.Fprintln(os.Stdout, command+": command not found")
		}

		fmt.Fprint(os.Stdout, "$ ")
	}
}

// ================== 工具类函数 ===================
// 查找系统变量 Path 中的文件，并确认信息
func findFileInPath(base string) (string, bool) {
	// 获取 Path 并按照系统文件列表分隔符分割
	paths := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
	// 遍历
	for _, path := range paths {
		// 拼接
		file := filepath.Join(path, base)
		if stat, err := os.Stat(file); err == nil {
			// 如果为可执行文件，则返回
			if stat.Mode().Perm()&0111 != 0 {
				return file, true
			}
		}
	}
	return "", false
}

// ================== 命令处理函数 ===================
// 处理 Echo 命令
func handleEcho(args []string) {
	rest := strings.Join(args, " ")
	fmt.Fprintln(os.Stdout, rest)
}

// 处理 Exit 命令
func handleExit(args []string) {
	os.Exit(0)
}

// 处理 type 命令
func handleType(args []string) {
	if commands[args[0]] != nil {
		fmt.Fprintln(os.Stdout, args[0]+" is a shell builtin")
	} else if path, ok := findFileInPath(args[0]); ok {
		fmt.Fprintln(os.Stdout, args[0]+" is "+path)
	} else {
		fmt.Fprintln(os.Stdout, args[0]+": not found")
	}
}

// 处理 pwd 命令
func handlePwd(args []string) {
	// 获取工作路径
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	fmt.Fprintln(os.Stdout, dir)
}

// 处理 cd 命令
func handleCd(args []string) {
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
	os.Chdir(path)
}
