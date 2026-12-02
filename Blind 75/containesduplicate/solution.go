package main

func containsDuplicate(nums []int) bool {
	numsSet := make(map[int]bool)
	for _, num := range nums {
		// check if num is present in numsSet or not
		if _, ok := numsSet[num]; ok {
			return true
		}

		numsSet[num] = true
	}

	return false
}
