func productExceptSelf(nums []int) []int {
	withoutZeroProduct := 1
	output := make([]int, len(nums))
	containsZeros := make([]int, 2) 
	for i, v := range nums {
		if v == 0 {
			containsZeros[0] = containsZeros[0] +1 
			if containsZeros[0] > 1 {
				return output
			} else {
				containsZeros[1] = i
			}
			continue
		} 
		withoutZeroProduct = withoutZeroProduct * v 
	}

	if containsZeros[0] > 0 {
		output[containsZeros[1]] = withoutZeroProduct
		return output
	}
	for i := 0; i< len(nums); i++ {
		output[i] = withoutZeroProduct/nums[i]
	}

	return output
}
