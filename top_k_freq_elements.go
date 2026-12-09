func topKFrequent(nums []int, k int) []int {
	// 1. Count the frequency of each number
	countMap := make(map[int]int)
	for _, num := range nums {
		countMap[num]++
	}

	// 2. Create buckets where index = frequency, value = slice of numbers
	// Length is len(nums) + 1 because max possible frequency is len(nums)
	buckets := make([][]int, len(nums)+1)
	for num, freq := range countMap {
		buckets[freq] = append(buckets[freq], num)
	}

	// 3. Iterate backwards from highest frequency to lowest until we collect k elements
	res := make([]int, 0, k)
	for i := len(buckets) - 1; i > 0 && len(res) < k; i-- {
		for _, num := range buckets[i] {
			res = append(res, num)
			if len(res) == k {
				return res
			}
		}
	}

	return res
}
