package main

// 4157. Maximum Length of Stable Subarray After One Swap
// You are given an integer array nums.

// You may perform at most one operation:
//     1. Choose two distinct indices i and j, and swap nums[i] with nums[j].

// A subarray is called stable if the absolute difference between every pair of adjacent elements in it is at most 1.

// Return the maximum possible length of a stable subarray of nums after performing at most one swap.

// Example 1:
// Input: nums = [1,9,2,3]
// Output: 3
// Explanation:
// Swap nums[0] = 1 with nums[1] = 9, resulting in [9, 1, 2, 3].
// The subarray [1, 2, 3] is stable and has length 3, which is the maximum possible.

// Example 2:
// Input: nums = [4,2,5,7]
// Output: 2
// Explanation:
// Swap nums[0] = 4 with nums[1] = 2, resulting in [2, 4, 5, 7].
// The subarray [4, 5] is stable and has length 2, which is the maximum possible.

// Example 3:
// Input: nums = [3,6,8]
// Output: 1
// Explanation:
// Every pair of values differs by more than 1, so the maximum length of a stable subarray is 1.
 
// Constraints:
//     1 <= nums.length <= 10^5
//     -10^9 <= nums[i] <= 10^9

import "fmt"

func maxLengthSubarray(nums []int) int {
    abs := func(x int) int { if x < 0 { return -x; }; return x; }
    // 给定数组，求它里面最长稳定子数组长度
    longestStable := func(arr []int) int {
        n := len(arr)
        if n <= 1 {
            return n
        }
        res, curr := 1, 1
        for i := 1; i < n; i++ {
            if abs(arr[i]-arr[i-1]) <= 1 {
                curr++
                if curr > res {
                    res = curr
                }
            } else {
                curr = 1
            }
        }
        return res
    }
    n := len(nums)
    res := longestStable(nums) // 不交换的情况
    // 枚举所有全局交换 p,q
    for p := 0; p < n; p++ {
        for q := p + 1; q < n; q++ {
            // 复制一份并交换
            cp := make([]int, n)
            copy(cp, nums)
            cp[p], cp[q] = cp[q], cp[p]
            val := longestStable(cp)
            if val > res {
                res = val
            }
        }
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [1,9,2,3]
    // Output: 3
    // Explanation:
    // Swap nums[0] = 1 with nums[1] = 9, resulting in [9, 1, 2, 3].
    // The subarray [1, 2, 3] is stable and has length 3, which is the maximum possible.
    fmt.Println(maxLengthSubarray([]int{1,9,2,3})) // 3
    // Example 2:
    // Input: nums = [4,2,5,7]
    // Output: 2
    // Explanation:
    // Swap nums[0] = 4 with nums[1] = 2, resulting in [2, 4, 5, 7].
    // The subarray [4, 5] is stable and has length 2, which is the maximum possible.
    fmt.Println(maxLengthSubarray([]int{4,2,5,7})) // 2
    // Example 3:
    // Input: nums = [3,6,8]
    // Output: 1
    // Explanation:
    // Every pair of values differs by more than 1, so the maximum length of a stable subarray is 1.
    fmt.Println(maxLengthSubarray([]int{3,6,8})) // 1

    fmt.Println(maxLengthSubarray([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(maxLengthSubarray([]int{9,8,7,6,5,4,3,2,1})) // 9
}