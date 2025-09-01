package rgbtohexconversion_test

import (
    "testing"

    . "github.com/onsi/ginkgo/v2"
    . "github.com/onsi/gomega"
)

func TestRGBToHexConversion(t *testing.T) {
    RegisterFailHandler(Fail)
    RunSpecs(t, "RGBToHexConversion Suite")
}
