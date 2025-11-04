package example

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestPullImage(t *testing.T) {
	file, _ := os.Open("D:\\go_code\\test\\file\\images.txt")
	registry := "110.110.110.1000:5000/"
	defer file.Close()

	scanner := bufio.NewScanner(file)
	fmt.Println()
	fmt.Println()
	fmt.Println()
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	for _, line := range lines {
		fmt.Println("docker pull " + line)
	}
	fmt.Println()
	for _, line := range lines {
		fmt.Println("docker tag " + line + " " + registry + line)
	}
	fmt.Println()
	for _, line := range lines {
		fmt.Println("docker push " + registry + line)
	}

	fmt.Println()
	fmt.Println()
	fmt.Println()

}
