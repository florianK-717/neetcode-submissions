func twoSum(numbers []int, target int) []int {
	numbersMap := map[int][]int{}
	
	output := make([]int, 2)
	for i, v := range numbers {
		val,_ := numbersMap[v]
		val = append(val, i)
		numbersMap[v] = val
	}

	for i := 0; i<len(numbers);i++ {
		first := numbers[i]
		missing := target - first
		val, ok := numbersMap[missing]
		if ok {
			second := 0
			if missing == first {
				second = val[1]
			} else {
				second = val[0]
			}
			output[0] = i+1
			output[1] = second+1
			return output
		}
	}

	return output
} 
