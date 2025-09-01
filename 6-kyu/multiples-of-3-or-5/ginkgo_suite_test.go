package multiplesof3or5_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMultiplesOf3Or5(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "MultiplesOf3Or5 Suite")
}