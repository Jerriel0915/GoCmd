package utils

import (
	"os"
	"path/filepath"
	"strings"
)

// FindFileInPath 查找系统变量 Path 中的文件，并确认信息
func FindFileInPath(base string) (string, bool) {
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

// FindAllInPath 提取系统变量 Path 中的所有文件信息
func FindAllInPath() []string {
	// 获取 Path 并按照系统文件列表分隔符分割
	paths := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
	var files []string
	for _, path := range paths {
		// 读取目录下的所有文件
		entries, err := os.ReadDir(path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			// 如果是目录则跳过
			if entry.IsDir() {
				continue
			}
			// 获取文件信息
			info, err := entry.Info()
			if err != nil {
				continue
			}
			// 检查是否为可执行文件
			if info.Mode().Perm()&0111 != 0 {
				files = append(files, entry.Name())
			}
		}
	}
	return files
}
