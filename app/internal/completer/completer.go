package completer

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/app/internal/utils"
)

type Completer struct {
	trie *utils.Trie
}

func (completer *Completer) Init(commands ...[]rune) {
	completer.trie = utils.NewTrie()
	completer.trie.BatchInsert(commands...)
}

func (completer *Completer) Do(line []rune, pos int) (newLine [][]rune, length int) {
	if completer.trie == nil {
		return nil, 0
	}
	if pos < 0 {
		pos = 0
	}
	if pos > len(line) {
		pos = len(line)
	}
	start := pos
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	prefix := line[start:pos]

	matches, found := completer.trie.FindAllMatch(prefix)
	if !found || len(matches) == 0 {
		fmt.Print("\x07")
		return nil, 0
	}

	suffixes := make([][]rune, 0, len(matches))
	for _, m := range matches {
		if len(m) < len(prefix) {
			continue
		}
		suffix := m[len(prefix):]
		if len(suffix) == 0 {
			continue
		}
		suffixes = append(suffixes, suffix)
	}
	if len(suffixes) == 0 {
		return nil, 0
	}
	if len(suffixes) == 1 {
		return [][]rune{suffixes[0]}, 0
	}

	common := make([]rune, 0)
	for i := 0; ; i++ {
		var ch rune
		ok := true
		for idx, s := range suffixes {
			if i >= len(s) {
				ok = false
				break
			}
			if idx == 0 {
				ch = s[i]
			} else if s[i] != ch {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		common = append(common, ch)
	}
	if len(common) > 0 {
		return [][]rune{common}, 0
	}

	return suffixes, 0
}
