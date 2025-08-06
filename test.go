package main

import "fmt"

func searchRange(nums []int, target int) []int {
	lt, rt := 0, len(nums)-1
	result := []int{-1, -1}

	// Find the leftmost index
	for lt <= rt {
		mid := lt + (rt-lt)/2
		if nums[mid] < target {
			lt = mid + 1
		} else {
			rt = mid - 1
		}
	}
	if lt < len(nums) && nums[lt] == target {
		result[0] = lt
	}

	lt, rt = 0, len(nums)-1

	// Find the rightmost index
	for lt <= rt {
		mid := lt + (rt-lt)/2
		if nums[mid] <= target {
			lt = mid + 1
		} else {
			rt = mid - 1
		}
	}
	if rt >= 0 && nums[rt] == target {
		result[1] = rt
	}

	return result
}

func main() {
	nums := []int{5, 7, 7, 8, 8, 10}
	target := 8
	result := searchRange(nums, target)
	fmt.Println(result) // Output: [3, 4]
}
