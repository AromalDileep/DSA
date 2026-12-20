func subArrayRanges(nums []int) int64 {
    var total int64 

    for i, val := range nums{
        maximum, minimum := val, val

        for _, v := range nums[i+1:]{
            maximum = max(maximum, v)
            minimum = min(minimum, v)

            total += int64(maximum) - int64(minimum)
        }
    }
    return total
}