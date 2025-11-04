package example

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenameFile(t *testing.T) {

	root := "E:\\eeee\\金田一少年事件簿.1997"
	files, _ := os.ReadDir(root)
	fs := make([]string, 0)

	for _, file := range files {
		fs = append(fs, strings.Split(file.Name(), ".")[0])
	}

	rootDir := "E:\\tmp" // 替换为你的目录路径
	files, err := os.ReadDir(rootDir)

	if err != nil {
		log.Fatal(err)
	}

	for i, file := range files {
		oldName := filepath.Join(rootDir, file.Name())
		newName := filepath.Join(rootDir, fs[i]+".mkv")
		os.Rename(oldName, newName)
	}
}
