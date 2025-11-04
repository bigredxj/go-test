package example

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// 重命令文件
func TestShuffleFile(t *testing.T) {
	rootDir := "F:\\mmm" // 替换为你的目录路径
	files, err := os.ReadDir(rootDir)
	if err != nil {
		log.Fatal(err)
	}
	num := 1
	for _, file := range files {
		if file.IsDir() {
			subDir := filepath.Join(rootDir, file.Name())
			num = shuffleFile(rootDir, subDir, num)
		}
	}
}

func shuffleFile(rootDir string, subDir string, num int) int {
	files, err := os.ReadDir(subDir)
	if err != nil {
		log.Fatal(err)
	}
	for _, file := range files {
		sub := filepath.Join(subDir, file.Name())
		if file.IsDir() {
			num = shuffleFile(rootDir, sub, num)
		} else {
			arr := strings.Split(file.Name(), ".")
			fileFormat := arr[len(arr)-1]
			newFile := filepath.Join(rootDir, strconv.Itoa(num)+"."+fileFormat)
			os.Rename(sub, newFile)
			num++
		}

	}
	return num
}
