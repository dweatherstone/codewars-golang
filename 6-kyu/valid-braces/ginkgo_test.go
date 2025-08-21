package validbraces_test

import (
	"fmt"

	. "github.com/dweatherstone/codewars-golang/6-kyu/valid-braces"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func singleTest(str string, res bool) {
    It(fmt.Sprintf("should return %v for %q", res, str), func() {
        Expect(ValidBraces(str)).To(Equal(res))
    })
}

var _ = Describe("Valid Braces", func() {
    singleTest("(){}[]", true)
    singleTest("([{}])", true)
    singleTest("(}", false)
    singleTest("[(])", false)
    singleTest("[({})](]", false)
})