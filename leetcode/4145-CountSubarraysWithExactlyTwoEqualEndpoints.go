package main

// 4145. Count Subarrays With Exactly Two Equal Endpoints
// You are given an integer array nums.

// A subarray is called valid if its first and last elements are equal, and that value occurs exactly twice in the subarray.

// Return the number of valid subarrays in nums.

// A subarray is a contiguous non-empty sequence of elements within an array.

// Example 1:
// Input: nums = [1,2,1,2,1]
// Output: 3
// Explanation:
// The subarrays nums[0..2] = [1, 2, 1], nums[1..3] = [2, 1, 2], and nums[2..4] = [1, 2, 1] are the valid subarrays.

// Example 2:
// Input: nums = [2,2,2]
// Output: 2
// Explanation:
// The subarrays nums[0..1] = [2, 2] and nums[1..2] = [2, 2] are the valid subarrays.

// Example 3:
// Input: nums = [1,2,3]
// Output: 0
// Explanation:
// There are no valid subarrays.

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{9}

import "fmt"

func countSubarrays(nums []int) int {
    set := map[int]bool{}
    for _, v := range nums {
        set[v] = true
    }
    return len(nums) - len(set)
}

func countSubarrays1(nums []int) int {
    res, set := 0, make(map[int]bool)
    for _, v := range nums {
        if set[v] {
            res++
        } else {
            set[v] = true
        }
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [1,2,1,2,1]
    // Output: 3
    // Explanation:
    // The subarrays nums[0..2] = [1, 2, 1], nums[1..3] = [2, 1, 2], and nums[2..4] = [1, 2, 1] are the valid subarrays.
    fmt.Println(countSubarrays([]int{1,2,1,2,1})) // 3
    // Example 2:
    // Input: nums = [2,2,2]
    // Output: 2
    // Explanation:
    // The subarrays nums[0..1] = [2, 2] and nums[1..2] = [2, 2] are the valid subarrays.
    fmt.Println(countSubarrays([]int{2,2,2})) // 2
    // Example 3:
    // Input: nums = [1,2,3]
    // Output: 0
    // Explanation:
    // There are no valid subarrays.
    fmt.Println(countSubarrays([]int{1,2,3})) // 0

    fmt.Println(countSubarrays([]int{1,2,3,4,5,6,7,8,9})) // 0
    fmt.Println(countSubarrays([]int{9,8,7,6,5,4,3,2,1})) // 0

    fmt.Println(countSubarrays1([]int{1,2,1,2,1})) // 3
    fmt.Println(countSubarrays1([]int{2,2,2})) // 2
    fmt.Println(countSubarrays1([]int{1,2,3})) // 0
    fmt.Println(countSubarrays1([]int{1,2,3,4,5,6,7,8,9})) // 0
    fmt.Println(countSubarrays1([]int{9,8,7,6,5,4,3,2,1})) // 0
}