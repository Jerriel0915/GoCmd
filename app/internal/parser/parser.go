package parser

import "strings"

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

// ParseCommand 解析器
func ParseCommand(s string) []string {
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
