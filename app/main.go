package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cmdFunc func(args []string) bool

var commands map[string]cmdFunc

// 初始化
func init() {
	commands = map[string]cmdFunc{
		"echo": handleEcho,
		"exit": handleExit,
		"type": handleType,
	}
}

func main() {
	fmt.Fprint(os.Stdout, "$ ")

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

		// 使用 map 映射函数
		commandFunc, ok := commands[command]
		if !ok {
			fmt.Fprint(os.Stdout, command+": command not found"+"\n")
			fmt.Fprint(os.Stdout, "$ ")
			continue
		}
		if !commandFunc(args) {
			os.Exit(0)
		}

		fmt.Fprint(os.Stdout, "$ ")
	}
}

// 处理 Echo 命令
func handleEcho(args []string) bool {
	rest := strings.Join(args, " ")
	fmt.Fprint(os.Stdout, rest+"\n")
	return true
}

// 处理 Exit 命令
func handleExit(args []string) bool {
	return false
}

// 处理 type 命令
func handleType(args []string) bool {
	if commands[args[0]] != nil {
		fmt.Fprint(os.Stdout, args[0]+" is a shell builtin"+"\n")
	} else {
		fmt.Fprint(os.Stdout, args[0]+": not found"+"\n")
	}
	return true
}
