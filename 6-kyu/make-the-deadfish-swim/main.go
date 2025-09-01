package makethedeadfishswim

func Parse(data string) []int {
  result := make([]int, 0)
  value := 0
  for _, ch := range data {
    switch ch {
    case 'i':
      value++
    case 'd':
      value--
    case 's':
      value = value * value
    case 'o':
      result = append(result, value)
    }
  }
  return result
}
