package test

import (
	. "github.com/onsi/gomega"
	"testing"
)

func TestExpect(t *testing.T) {
	RegisterTestingT(t)
	var a = true
	Expect(a).To(BeTrue())

	var b = "bbbb"
	var c = "bbbbc"
	Expect(b).To(Equal(c))

}
