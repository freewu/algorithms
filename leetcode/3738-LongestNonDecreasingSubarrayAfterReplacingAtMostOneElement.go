package main

// 3738. Longest Non-Decreasing Subarray After Replacing at Most One Element
// You are given an integer array nums.

// You are allowed to replace at most one element in the array with any other integer value of your choice.

// Return the length of the longest non-decreasing subarray that can be obtained after performing at most one replacement.

// A subarray is a contiguous sequence of elements within an array.

// An array is said to be non-decreasing if each element is greater than or equal to its previous one (if it exists).

// Example 1:
// Input: nums = [1,2,3,1,2]
// Output: 4
// Explanation:
// Replacing nums[3] = 1 with 3 gives the array [1, 2, 3, 3, 2].
// The longest non-decreasing subarray is [1, 2, 3, 3], which has a length of 4.

// Example 2:
// Input: nums = [2,2,2,2,2]
// Output: 5
// Explanation:
// All elements in nums are equal, so it is already non-decreasing and the entire nums forms a subarray of length 5.

// Constraints:
//     1 <= nums.length <= 10^5
//     -10^9 <= nums[i] <= 10^9​​​​​​​

import "fmt"
import "slices"

func longestSubarray(nums []int) int {
    n := len(nums)
    left, right := make([]int, n), make([]int, n)
    for i := 0; i < n; i++ {
        left[i], right[i]  = 1, 1 // fill 1
    }
    for i := 1; i < n; i++ {
        if (nums[i - 1] <= nums[i]) {
            left[i] = left[i - 1] + 1
        }
    }
    for i := n - 2; i >= 0; i-- {
        if nums[i] <= nums[i + 1] {
            right[i] = right[i + 1] + 1
        }
    }
    res := min(n, slices.Max(left) + 1)
    for i := 1; i < n - 1; i++ {
        if nums[i - 1] <= nums[i + 1] {
            res = max(res, left[i - 1] + 1 + right[i + 1])
        }
    }
    return res
}

func longestSubarray1(nums []int) int {
    res, left, right, curr, merge := 1, 0, -1, 0, true
    for i := 1; i < len(nums); i++ {
        if nums[i] >= nums[i-1] {
            // OK
            res = max(res, i - curr + 1)
            // Can we merge the previous non-decreasing subarray?
            if right != -1 {
                // decrease nums[right] to nums[curr] is always viable
                res = max(res, i - curr + 1 + 1)
                if left == right {
                    // decrease nums[left] to nums[curr] is always viable
                    res = max(res, i - curr + 1 + 1)
                } else if merge {
                    if nums[right-1] <= nums[curr] { // decrease nums[right] to nums[right-1]
                        res = max(res, i-curr + 1 + right-left+1)
                    } else if nums[i] >= nums[right] { // increase nums[curr] to nums[right]
                        res = max(res, i - curr + 1 + right-left+1)
                    } else {
                        merge = false
                    }
                }
            }
        } else {
            left, right = curr, i - 1
            curr = i
            res = max(res, right - left + 2)
            merge = true
        }
    }
    return res
}

func longestSubarray2(nums []int) int {
    canJoin := func(nums []int, i, l, prevl int) bool {
        j := i - l - 2
        return 1 < l && 1 < prevl && (nums[j] <= nums[j+2] || nums[j+1] <= nums[j+3])
    }
    chooseMax := func(res int, nums []int, i, l, prevl int) int {
        res = max(res, l+1)
        if canJoin(nums, i, l, prevl) {
            return max(res, l+prevl)
        }
        return res
    }
    l, prevl, res := 1, 0, 0
    for i := 1; i < len(nums); i++ {
        if nums[i-1] <= nums[i] {
            l++
        } else {
            res = chooseMax(res, nums, i, l, prevl)
            l, prevl = 1, l
        }
    }
    if l == len(nums) {
        return l
    }
    return chooseMax(res, nums, len(nums), l, prevl)
}

func main() {
    // Example 1:
    // Input: nums = [1,2,3,1,2]
    // Output: 4
    // Explanation:
    // Replacing nums[3] = 1 with 3 gives the array [1, 2, 3, 3, 2].
    // The longest non-decreasing subarray is [1, 2, 3, 3], which has a length of 4.
    fmt.Println(longestSubarray([]int{1,2,3,1,2})) // 4
    // Example 2:
    // Input: nums = [2,2,2,2,2]
    // Output: 5
    // Explanation:
    // All elements in nums are equal, so it is already non-decreasing and the entire nums forms a subarray of length 5.
    fmt.Println(longestSubarray([]int{2,2,2,2,2})) // 5

    fmt.Println(longestSubarray([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(longestSubarray([]int{9,8,7,6,5,4,3,2,1})) // 2

    fmt.Println(longestSubarray1([]int{1,2,3,1,2})) // 4
    fmt.Println(longestSubarray1([]int{2,2,2,2,2})) // 5
    fmt.Println(longestSubarray1([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(longestSubarray1([]int{9,8,7,6,5,4,3,2,1})) // 2

    fmt.Println(longestSubarray2([]int{1,2,3,1,2})) // 4
    fmt.Println(longestSubarray2([]int{2,2,2,2,2})) // 5
    fmt.Println(longestSubarray2([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(longestSubarray2([]int{9,8,7,6,5,4,3,2,1})) // 2
}