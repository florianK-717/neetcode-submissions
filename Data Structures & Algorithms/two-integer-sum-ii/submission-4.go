func twoSum(numbers []int, target int) []int {
    numbersMap := make(map[int]int)

    for i, v := range numbers {
        missing := target - v

        if j, ok := numbersMap[missing]; ok {
            return []int{j + 1, i + 1}
        }

        numbersMap[v] = i
    }

    return []int{}
}