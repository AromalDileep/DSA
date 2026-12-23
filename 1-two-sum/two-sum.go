func twoSum(nums []int, target int) []int {
    seen := make(map[int]int)

    for i, val := range nums{
        complement := target - val

        if j, ok := seen[complement]; ok{
            return []int{i, j}
        }
        seen[val] = i
    }
    return nil
}