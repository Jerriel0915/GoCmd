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

// ================== 主程序 REPL ===================
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		//-------------输入-----------------
		commandLine := scanner.Text()
		// 处理前后空格
		commandLine = strings.TrimSpace(commandLine)
		// 空命令行不做处理
		if commandLine == "" {
			fmt.Fprint(os.Stdout, "$ ")
			continue
		}

		//-------------输入解析处理-----------------
		args := parsingCommand(commandLine)
		command := args[0]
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
		if commandFunc, findInMap := commands[command]; findInMap {
			// 若为内部函数，则执行
			commandFunc(args)
		} else if _, findInPath := findFileInPath(command); findInPath {
			// 若为外部程序，则找到并执行
			cmd := exec.Command(command, args...)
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
			fmt.Fprintln(os.Stdout, command+": command not found")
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

// ================== 参数解析器 ===================

const (
	StNormal        = iota // 初始状态
	StInSingleQuote        // 单引号内
	StInDoubleQuote        // 双引号内
	StGap                  // 已结束一个参数，准备处理空白
	StEscape               // 转义状态
)

// StateMachine 状态机
type StateMachine struct {
	curr, prev int             // 当前状态、上一状态
	builder    strings.Builder // 缓冲区
}

// NewStateMachine 构造
func NewStateMachine() *StateMachine {
	return &StateMachine{curr: StNormal, prev: StNormal}
}

// -------------只读接口-----------------

// Curr 获取当前状态
func (sm *StateMachine) Curr() int {
	return sm.curr
}

// Prev 获取上一状态
func (sm *StateMachine) Prev() int {
	return sm.prev
}

// String 获取当前缓冲区内字符串
func (sm *StateMachine) String() string {
	return sm.builder.String()
}

// Len 获取当前缓冲区长度
func (sm *StateMachine) Len() int {
	return sm.builder.Len()
}

// -------------动作接口-----------------
// Write 一个字符
func (sm *StateMachine) Write(r rune) *StateMachine {
	sm.builder.WriteRune(r)
	return sm
}

// WriteStr 写字符串
func (sm *StateMachine) WriteStr(s string) *StateMachine {
	sm.builder.WriteString(s)
	return sm
}

// Reset 清空缓冲区并回到 Normal
func (sm *StateMachine) Reset() *StateMachine {
	sm.builder.Reset()
	sm.curr, sm.prev = StNormal, StNormal
	return sm
}

// -------------状态转移-----------------

// EnterSingle 进入单引号
func (sm *StateMachine) EnterSingle() *StateMachine {
	sm.prev, sm.curr = sm.curr, StInSingleQuote
	return sm
}

// EnterDouble 进入双引号
func (sm *StateMachine) EnterDouble() *StateMachine {
	sm.prev, sm.curr = sm.curr, StInDoubleQuote
	return sm
}

// EnterEscape 进入转义
func (sm *StateMachine) EnterEscape() *StateMachine {
	sm.prev, sm.curr = sm.curr, StEscape
	return sm
}

// Back 从转义状态返回上一状态
func (sm *StateMachine) Back() *StateMachine {
	if sm.curr == StEscape {
		sm.prev, sm.curr = sm.curr, sm.prev
	}
	return sm
}

// EnterGap 进入空格处理
func (sm *StateMachine) EnterGap() *StateMachine {
	sm.prev, sm.curr = sm.curr, StGap
	return sm
}

// FlushGap 在空白状态收到非空白时，回到 Normal
func (sm *StateMachine) FlushGap() *StateMachine {
	if sm.curr == StGap {
		sm.prev, sm.curr = sm.curr, StNormal
	}
	return sm
}

// CloseQuote 遇到下一个引号时关闭，回到 Normal
func (sm *StateMachine) CloseQuote() *StateMachine {
	if sm.curr == StInSingleQuote || sm.curr == StInDoubleQuote {
		sm.prev, sm.curr = sm.curr, StNormal
	}
	return sm
}

// 解析器
func parsingCommand(s string) []string {
	if len(s) == 0 {
		return nil
	}
	var (
		sm   = NewStateMachine() // 状态机
		args []string            // 处理结果
	)

	for _, ch := range s {
		switch sm.Curr() {
		case StNormal:
			switch ch {
			// 遇到单引号
			case '\'':
				sm.EnterSingle()
			// 遇到双引号
			case '"':
				sm.EnterDouble()
			// 遇到空格，刷新缓冲区
			case ' ', '\t':
				if sm.Len() > 0 {
					args = append(args, sm.String())
					sm.Reset()
				}
				sm.EnterGap()
			// 遇到反斜杠，进入转义
			case '\\':
				sm.EnterEscape()
			// 其他情况
			default:
				sm.Write(ch)
			}

		case StInSingleQuote:
			switch ch {
			// 遇到下一个单引号，闭合，切换<正常>
			case '\'':
				sm.CloseQuote()
			default:
				sm.Write(ch)
			}

		case StInDoubleQuote:
			switch ch {
			// 遇到下一个双引号，闭合，切换<正常>
			case '"':
				sm.CloseQuote()
			case '\\':
				sm.EnterEscape()
			default:
				sm.Write(ch)
			}

		case StGap:
			switch ch {
			case ' ', '\t':
				// 保持此状态
			case '\'':
				sm.FlushGap().EnterSingle()
			case '"':
				sm.FlushGap().EnterDouble()
			case '\\':
				sm.FlushGap().EnterEscape()
			default:
				sm.FlushGap().Write(ch)

			}

		case StEscape:
			if sm.prev == StInDoubleQuote {
				// 如果是在双引号内进行转义
				switch ch {
				case '"', '\\':
					sm.Back().Write(ch)
				default:
					sm.Back().Write('\\').Write(ch) // 其他字符原样输出
				}
			} else {
				// 非双引号状态下的转义，暂时统一原样输出
				sm.Back().Write(ch)
			}

		}
	}

	// EOF 处理
	if sm.Curr() == StEscape {
		// 处理末尾反斜杠
		sm.Write('\\')
	}
	if sm.Len() > 0 {
		args = append(args, sm.String())
		sm.Reset()
	}

	return args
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
	err = os.Chdir(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Can not change dir to %s, err: %v", path, err)
	}
}
