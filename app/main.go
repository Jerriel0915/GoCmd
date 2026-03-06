package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/app/internal/command"
	"github.com/codecrafters-io/shell-starter-go/app/internal/completer"
	"github.com/codecrafters-io/shell-starter-go/app/internal/parser"
	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

var (
	myCompleter completer.Completer
	rl          *readline.Instance
)

func init() {
	commands := []string{"echo", "exit", "cd", "pwd", "type"}
	pathFiles := utils.FindAllInPath()
	commands = append(commands, pathFiles...)
	myCompleter.Init(utils.StringsToRunes(commands)...)

	var err error
	rl, err = readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    &myCompleter,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		panic(err)
	}
}

// ================== 主程序 REPL ===================
func main() {
	defer rl.Close()

	// 主循环
	for {
		//-------------输入-----------------
		commandLine, eof := rl.Readline()
		if eof != nil {
			break
		}

		// 处理前后空格
		commandLine = strings.TrimSpace(commandLine)
		// 空命令行不做处理
		if commandLine == "" {
			fmt.Fprint(os.Stdout, "$ ")
			continue
		}

		//-------------输入解析处理-----------------
		args := parser.ParseCommand(commandLine)
		cmdName := args[0]
		args = args[1:]

		//-------------处理重定向-----------------
		var (
			originalStdout = os.Stdout
			originalStderr = os.Stderr
			//originalStdin = os.Stdin
			stdoutFile *os.File
			stderrFile *os.File
			//stdinFile *os.File
		)

		var err error
		for i := range args {
			if i+1 < len(args) {
				switch args[i] {
				case ">", "1>":
					stdoutFile, err = os.OpenFile(args[i+1], os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error creating or opening file: %s, err: %v\n", args[i+1], err)
						return
					}
					os.Stdout = stdoutFile
					args = args[:i]
					break
				case "1>>", ">>":
					stdoutFile, err = os.OpenFile(args[i+1], os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error creating or opening file: %s, err: %v\n", args[i+1], err)
						return
					}
					os.Stdout = stdoutFile
					args = args[:i]
					break
				case "2>":
					stderrFile, err = os.OpenFile(args[i+1], os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error creating or opening file: %s, err: %v\n", args[i+1], err)
						return
					}
					os.Stderr = stderrFile
					args = args[:i]
					break
				case "2>>":
					stderrFile, err = os.OpenFile(args[i+1], os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error creating or opening file: %s, err: %v\n", args[i+1], err)
						return
					}
					os.Stderr = stderrFile
					args = args[:i]
					break
				}
			}
		}

		// 使用 map 映射为函数
		if commandFunc, findInMap := command.Commands[cmdName]; findInMap {
			// 若为内部函数，则执行
			commandFunc(args)
		} else if _, findInPath := utils.FindFileInPath(cmdName); findInPath {
			// 若为外部程序，则找到并执行
			cmd := exec.Command(cmdName, args...)
			// 输出重定向
			if stdoutFile != nil {
				cmd.Stdout = stdoutFile
			} else {
				cmd.Stdout = os.Stdout
			}
			// 错误重定向
			if stderrFile != nil {
				cmd.Stderr = stderrFile
			} else {
				cmd.Stderr = os.Stderr
			}

			// 运行指令
			cmd.Run()
		} else {
			fmt.Fprintln(os.Stdout, cmdName+": command not found")
		}

		// 关闭资源
		if stdoutFile != nil {
			stdoutFile.Close()
			os.Stdout = originalStdout
		}
		if stderrFile != nil {
			stderrFile.Close()
			os.Stderr = originalStderr
		}

		fmt.Fprint(os.Stdout, "$ ")
	}
}
