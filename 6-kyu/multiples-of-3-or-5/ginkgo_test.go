package multiplesof3or5_test

import (
	//. "codewarrior/kata"

	. "github.com/dweatherstone/codewars-golang/6-kyu/multiples-of-3-or-5"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)
var _ = Describe("Multiples of 3 and 5", func() {
   
   It("should handle basic cases", func() {
     Expect(Multiple3And5(10)).To(Equal(23))
	 //Expect(Multiple3And5(10)).To(Equal(24))
   })
})