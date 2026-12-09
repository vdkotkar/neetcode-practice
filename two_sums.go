func twoSum(nums []int, target int) []int {
	numMap := make(map[int]int) // val -> index

	for i, n := range nums {
		diff := target - n
		if idx, found := numMap[diff]; found {
			return []int{idx, i}
		}
		numMap[n] = i
	}

	return nil
}
