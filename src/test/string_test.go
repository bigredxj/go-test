package test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestBase2(t *testing.T) {
	var s string
	println(s)

}

func TestRune(t *testing.T) {
	str := "我爱GO"
	fmt.Println(str[0])
	fmt.Println(reflect.TypeOf(str[0]).Kind()) //uint8
	fmt.Println(len(str))                      //8
	runeStr := []rune(str)
	//runeStr[0] = '你'
	fmt.Println(runeStr[0])
	fmt.Println(string(runeStr[0]))
	fmt.Printf("%v", runeStr[0])
	fmt.Println()
	fmt.Println(reflect.TypeOf(runeStr[0]).Kind()) //int32
	fmt.Println(string(runeStr))                   //你爱GO
	fmt.Println(len(runeStr))
}

func TestStartWith(t *testing.T) {
	a := "/aaa/bbb"
	fmt.Println(strings.HasPrefix(a, "/aaa"))
}

func TestSplitString(t *testing.T) {
	s := "251c55be62a5c0ae488242e9951d67513901257a26a"
	s = s[2:]
	fmt.Println(s)

}

func TestIterateString(t *testing.T) {
	s := "abc"
	println(s[0:])
	println(s[0:1] + "()" + s[1:])
	println(s[2:])

}
