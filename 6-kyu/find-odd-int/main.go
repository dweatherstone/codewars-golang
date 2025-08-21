package findoddint

func FindOdd(seq []int) int {
	counts := make(map[int] int)
	for _, val := range seq {
		counts[val]++
	}
	for val, count := range counts {
		if count % 2 == 1 {
			return val
		}
	}
	return 0
}