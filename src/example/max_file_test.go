package example

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// find the bigest file
func TestRootDirFindMaxFile(t *testing.T) {
	newDir := "F:\\tv"
	os.Mkdir(newDir, 0777)
	rootDir := "F:\\av" // 替换为你的目录路径
	files, err := os.ReadDir(rootDir)
	if err != nil {
		log.Fatal(err)
	}
	i := 1
	for _, file := range files {
		subDir := filepath.Join(rootDir, file.Name())
		all := SubDirFindBigFile(subDir)
		fmt.Println(all)
		for _, fName := range all {
			_, fileName := filepath.Split(fName)
			arr := strings.Split(fileName, ".")
			fileFormat := arr[len(arr)-1]
			newFile := filepath.Join(newDir, strconv.Itoa(i)+"."+fileFormat)
			//newFile = filepath.Join(newDir, fileName)
			fmt.Println(newFile)
			os.Rename(fName, newFile)
			i++
		}
	}
}

// find the bigest file or file size > 50880230(50M)
func SubDirFindBigFile(dir string) []string {
	var bigSize int64 = 50880230
	var maxSize int64 = 0
	result := make([]string, 0, 100)
	bigFile := ""
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err // 处理错误，例如权限问题等。
		}
		stat, _ := os.Stat(path)
		//fmt.Println(stat.Size())
		if stat.Size() > bigSize {
			result = append(result, path)
		}
		if stat.Size() > maxSize {
			maxSize = stat.Size()
			bigFile = path
		}

		//fmt.Println(path) // 打印每个文件的路径。如果是目录，则会打印目录路径。
		return nil // 返回nil以继续遍历。
	})
	if err != nil {
		log.Fatal(err) // 处理遍历过程中的错误。
	}
	if len(result) == 0 {
		result = append(result, bigFile)
	}

	return result
}
