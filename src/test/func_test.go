package test

import (
	"fmt"
	"testing"
)

type FieldLabelConversionFunc func(label, value string) (internalLabel, internalValue string, err error)

func testLabelConversionFunc(a, b string) (c, d string, err error) {
	c = a + ">>>>>"
	d = b + "<<<<<<"
	return
}

func TestFunc(t *testing.T) {
	var f FieldLabelConversionFunc = testLabelConversionFunc
	var a = "aaaa"
	var b = "bbbb"
	c, d, _ := f(a, b)
	fmt.Println(c)
	fmt.Println(d)
}

type SchemeBuilder []func(string) error

func mySchemeBuilder(a string) error {
	fmt.Println(a)
	return nil
}
func TestFuncArray(t *testing.T) {
	var schemas = SchemeBuilder{mySchemeBuilder}
	for _, s := range schemas {
		s("aaa")
	}
}
