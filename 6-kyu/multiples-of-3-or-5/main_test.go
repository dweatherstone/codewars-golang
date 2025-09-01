package multiplesof3or5

import "testing"

func TestMultiple3And5(t *testing.T) {
  got := Multiple3And5(10)
  want := 23

  if got != want {
    t.Errorf("Multiple3And5(10) = %d; want %d", got, want)
  }
}
