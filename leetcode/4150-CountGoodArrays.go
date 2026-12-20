package main

// 4150. Count Good Arrays
// You are given an integer array nums of length n.

// Replace every nums[i] with any integer in the range [1, nums[i]] (inclusive).

// An array is good if the absolute difference between every pair of adjacent elements is at most 1. 
// An array of length 1 is always good.

// Return the number of distinct good arrays that can be obtained.

// Since the answer may be very large, return it modulo 10^{9} + 7.

// Example 1:
// Input: nums = [1,100,3]
// Output: 5
// Explanation:
// The good arrays are [1, 1, 1], [1, 1, 2], [1, 2, 1], [1, 2, 2] and [1, 2, 3]. Thus, the answer is 5.

// Example 2:
// Input: nums = [100,1,2]
// Output: 4
// Explanation:
// The good arrays are [1, 1, 1], [1, 1, 2], [2, 1, 1] and [2, 1, 2]. Thus, the answer is 4.

// Example 3:
// Input: nums = [2,100,2]
// Output: 9
// Explanation:
// The good arrays are [1, 1, 1], [1, 1, 2], [1, 2, 1], [1, 2, 2], [2, 1, 1], [2, 1, 2], [2, 2, 1], [2, 2, 2] and [2, 3, 2]. 
// Thus, the answer is 9.

// Constraints:
//     1 <= n == nums.length <= 10^{5}
//     1 <= nums[i] <= 100

import "fmt"
import "slices"

func countGoodArrays(nums []int) int {
    res, mx, mod := 0, slices.Max(nums), 1_000_000_007
    dp := make([]int, mx+2)
    for i := 1; i <= nums[0]; i++ {
        dp[i] = 1
    }
    for _, v := range nums[1:] {
        pre := 0 // dp[i-1][j]
        for j := 1; j <= v; j++ {
            tmp := dp[j]
            dp[j] = (pre + dp[j] + dp[j+1]) % mod
            pre = tmp
        }
        clear(dp[v+1:]) // 上界可以优化为 nums[i-1]
    }
    for _, v := range dp[1 : nums[len(nums)-1]+1] {
        res += v
    }
    return res % mod
}

func main() {
    // Example 1:
    // Input: nums = [1,100,3]
    // Output: 5
    // Explanation:
    // The good arrays are [1, 1, 1], [1, 1, 2], [1, 2, 1], [1, 2, 2] and [1, 2, 3]. Thus, the answer is 5.
    fmt.Println(countGoodArrays([]int{1,100,3})) // 5
    // Example 2:
    // Input: nums = [100,1,2]
    // Output: 4
    // Explanation:
    // The good arrays are [1, 1, 1], [1, 1, 2], [2, 1, 1] and [2, 1, 2]. Thus, the answer is 4.
    fmt.Println(countGoodArrays([]int{100,1,2})) // 4
    // Example 3:
    // Input: nums = [2,100,2]
    // Output: 9
    // Explanation:
    // The good arrays are [1, 1, 1], [1, 1, 2], [1, 2, 1], [1, 2, 2], [2, 1, 1], [2, 1, 2], [2, 2, 1], [2, 2, 2] and [2, 3, 2]. 
    // Thus, the answer is 9.
    fmt.Println(countGoodArrays([]int{2,100,2})) // 9

    fmt.Println(countGoodArrays([]int{1,2,3,4,5,6,7,8,9})) // 2123
    fmt.Println(countGoodArrays([]int{9,8,7,6,5,4,3,2,1})) // 2123
}