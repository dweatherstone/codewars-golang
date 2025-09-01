package makethedeadfishswim_test

import (
  "testing"

  . "github.com/onsi/ginkgo/v2"
  . "github.com/onsi/gomega"
)

func TestMaketheDeadfishSwim (t *testing.T) {
  RegisterFailHandler(Fail)
  RunSpecs(t, "MaketheDeadfishSwim Suite")
}
