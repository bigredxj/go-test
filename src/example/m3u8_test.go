package example

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestDownload(t *testing.T) {

}
func TestM3u8ToMp4(t *testing.T) {
	rootDir := "F:\\sss" // 替换为你的目录路径
	files, _ := os.ReadDir(rootDir)
	num := 1
	for _, f := range files {
		subDir := filepath.Join(rootDir, f.Name())
		toMp4(subDir, rootDir, num)
		num++
	}
}

func TestM3u8Delete(t *testing.T) {
	rootDir := "F:\\sss" // 替换为你的目录路径
	files, _ := os.ReadDir(rootDir)
	for _, f := range files {
		subDir := filepath.Join(rootDir, f.Name())
		a := findFile(subDir)
		fmt.Println(a)
		deleteFile(a)
	}
}

func TestToMpe(t *testing.T) {
	dir := "F:\\sss\\index(1).m3u8"
	rootDir := "F:\\sss" // 替换为你的目录路径

	toMp4(dir, rootDir, 1)
}
func toMp4(dir string, rootDir string, num int) {
	// 创建一个执行命令的对象
	from := filepath.Join(dir, "index.m3u8")
	to := filepath.Join(rootDir, strconv.Itoa(num)+".mp4")
	str := fmt.Sprintf("ffmpeg -allowed_extensions ALL -i \"%s\" -c copy -bsf:a aac_adtstoasc \"%s\"", from, to)
	fmt.Println(str)

}

func findFile(file string) string {
	files, _ := os.ReadDir(file)
	result := ""
	for _, f := range files {
		if f.IsDir() {
			result = findFile(filepath.Join(file, f.Name()))
		} else if f.Name() == "0.ts" {
			result = file
			break
		}
	}
	return result
}

func deleteFile(file string) {
	err := os.Remove(filepath.Join(file, "0.key"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}

	err = os.Remove(filepath.Join(file, "0.ts"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}

	err = os.Remove(filepath.Join(file, "1.ts"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}

	err = os.Remove(filepath.Join(file, "2.ts"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}

	err = os.Remove(filepath.Join(file, "3.ts"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}

	err = os.Remove(filepath.Join(file, "4.ts"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}
	err = os.Remove(filepath.Join(file, "5.ts"))
	if err != nil {
		fmt.Println("Error deleting file:", err)

	}
}
