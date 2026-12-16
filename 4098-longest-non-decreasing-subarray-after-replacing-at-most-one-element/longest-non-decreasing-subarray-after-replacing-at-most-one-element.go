func longestSubarray(nums []int) int {
	n := len(nums)
	if n <= 2 {
		return n
	}

	left := make([]int, n)
	right := make([]int, n)

	left[0] = 1
	for i := 1; i < n; i++ {
		if nums[i] >= nums[i-1] {
			left[i] = left[i-1] + 1
		} else {
			left[i] = 1
		}
	}

	right[n-1] = 1
	for i := n - 2; i >= 0; i-- {
		if nums[i] <= nums[i+1] {
			right[i] = right[i+1] + 1
		} else {
			right[i] = 1
		}
	}

	best := 0
	for i := range nums {
		// Replace nums[i] to extend the left run or the right run by 1
		if i > 0 {
			best = max(best, left[i-1]+1)
		}
		if i+1 < n {
			best = max(best, right[i+1]+1)
		}
		// Replace nums[i] to bridge left[i-1] and right[i+1]
		if i > 0 && i+1 < n && nums[i-1] <= nums[i+1] {
			best = max(best, left[i-1]+1+right[i+1])
		}
	}

	return best
}
