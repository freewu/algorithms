package main

// 4149. Sum of Subarray Extremum Ratios III
// You are given an integer array nums.

// For a subarray, let:
//     1. mn be the minimum value of the subarray.
//     2. mx be the maximum value of the subarray.

// The extremum ratio of a subarray is defined as mn / mx, where the division is rounded down to the nearest integer. 
// For example, 2 / 5 = 0 and 4 / 4 = 1.

// Return the sum of the extremum ratios of all subarrays of nums.

// A subarray is a contiguous, non-empty sequence of elements within an array.

// Example 1:
// Input: nums = [2,2,5]
// Output: 4
// Explanation:
//  Subarray Values Minimum Value Maximum Value Extremum Ratio
//  nums[0..0] [2] 2 2 2 / 2 = 1
//  nums[0..1] [2, 2] 2 2 2 / 2 = 1
//  nums[0..2] [2, 2, 5] 2 5 2 / 5 = 0
//  nums[1..1] [2] 2 2 2 / 2 = 1
//  nums[1..2] [2, 5] 2 5 2 / 5 = 0
//  nums[2..2] [5] 5 5 5 / 5 = 1
// The sum of the extremum ratios of all 6 subarrays is 1 + 1 + 0 + 1 + 0 + 1 = 4.

// Example 2:
// Input: nums = [4,8]
// Output: 2
// Explanation:
//  Subarray Values Minimum Value Maximum Value Extremum Ratio
//  nums[0..0] [4] 4 4 4 / 4 = 1
//  nums[0..1] [4, 8] 4 8 4 / 8 = 0
//  nums[1..1] [8] 8 8 8 / 8 = 1
// The sum of the extremum ratios of all 3 subarrays is 1 + 0 + 1 = 2.

// Example 3:
// Input: nums = [1]
// Output: 1
// Explanation:
// The only subarray is [1], whose extremum ratio is 1 / 1 = 1. Therefore, the answer is 1.

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{9}

import "fmt"

func extremumRatioSum(nums []int) int64 {
    res, count := int64(0), 0
    for i, v := range nums { // 统计有多少个所有元素都相同的子数组
        if i == 0 || v != nums[i-1] {
            count = 1
        } else {
            count++
        }
        res += int64(count)
    }
    return res
}

func extremumRatioSum1(nums []int) int64 {
    res, i, n := int64(0), 0, len(nums)
    for i < n {
        j := i
        for j < n && nums[j] == nums[i] {
            j++
        }
        k := int64(j - i)
        res += (1 + k) * k / 2
        i = j
    }
    return res
}

func extremumRatioSum2(nums []int) int64 {
    res, run := int64(0), int64(0)
    for i, v := range nums {
        if i > 0 && v == nums[i-1] {
            run++
        } else {
            run = 1
        }
        // 以 i 结尾、所有元素相等的子数组共有 run 个
        res += run
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [2,2,5]
    // Output: 4
    // Explanation:
    //  Subarray Values Minimum Value Maximum Value Extremum Ratio
    //  nums[0..0] [2] 2 2 2 / 2 = 1
    //  nums[0..1] [2, 2] 2 2 2 / 2 = 1
    //  nums[0..2] [2, 2, 5] 2 5 2 / 5 = 0
    //  nums[1..1] [2] 2 2 2 / 2 = 1
    //  nums[1..2] [2, 5] 2 5 2 / 5 = 0
    //  nums[2..2] [5] 5 5 5 / 5 = 1
    // The sum of the extremum ratios of all 6 subarrays is 1 + 1 + 0 + 1 + 0 + 1 = 4.
    fmt.Println(extremumRatioSum([]int{2,2,5})) // 4
    // Example 2:
    // Input: nums = [4,8]
    // Output: 2
    // Explanation:
    //  Subarray Values Minimum Value Maximum Value Extremum Ratio
    //  nums[0..0] [4] 4 4 4 / 4 = 1
    //  nums[0..1] [4, 8] 4 8 4 / 8 = 0
    //  nums[1..1] [8] 8 8 8 / 8 = 1
    // The sum of the extremum ratios of all 3 subarrays is 1 + 0 + 1 = 2.
    fmt.Println(extremumRatioSum([]int{4,8})) // 2
    // Example 3:
    // Input: nums = [1]
    // Output: 1
    // Explanation:
    // The only subarray is [1], whose extremum ratio is 1 / 1 = 1. Therefore, the answer is 1.
    fmt.Println(extremumRatioSum([]int{1})) // 1

    fmt.Println(extremumRatioSum([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(extremumRatioSum([]int{9,8,7,6,5,4,3,2,1})) // 9

    fmt.Println(extremumRatioSum1([]int{2,2,5})) // 4
    fmt.Println(extremumRatioSum1([]int{4,8})) // 2
    fmt.Println(extremumRatioSum1([]int{1})) // 1
    fmt.Println(extremumRatioSum1([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(extremumRatioSum1([]int{9,8,7,6,5,4,3,2,1})) // 9

    fmt.Println(extremumRatioSum2([]int{2,2,5})) // 4
    fmt.Println(extremumRatioSum2([]int{4,8})) // 2
    fmt.Println(extremumRatioSum2([]int{1})) // 1
    fmt.Println(extremumRatioSum2([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(extremumRatioSum2([]int{9,8,7,6,5,4,3,2,1})) // 9
}