package makethedeadfishswim

import (
	"reflect"
	"testing"
)

func TestSolution(t *testing.T) {
  input := "iiisdoso"
  expected := []int{8, 64}
  result := Parse(input)
  if !reflect.DeepEqual(expected, result) {
    t.Errorf("Parse(%s) = %v. Got = %v", input, expected, result)
  }
  input = "iiisdosodddddiso"
  expected = []int{8, 64, 3600}
  result = Parse(input)
  if !reflect.DeepEqual(expected, result) {
    t.Errorf("Parse(%s) = %v. Got = %v", input, expected, result)
  }
}
