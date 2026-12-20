func subArrayRanges(nums []int) int64 {
    var total int64 

    for i := range len(nums){
        maximum, minimum := nums[i], nums[i]

        for j:=i+1; j<len(nums); j++{
            maximum = max(maximum, nums[j])
            minimum = min(minimum, nums[j])

            total += int64(maximum) - int64(minimum)
        }
    }
    return total
}