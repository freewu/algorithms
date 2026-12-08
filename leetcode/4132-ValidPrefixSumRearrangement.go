package main

// 4132. Valid Prefix Sum Rearrangement
// You are given an integer array nums and an integer k.

// A rearrangement of nums is called valid if no prefix sum is equal to k.

// Return any valid rearrangement of nums. 
// If no valid rearrangement exists, return an empty array.

// Example 1:
// Input: nums = [3,1,4,2], k = 5
// Output: [1,2,3,4]
// Explanation:
//     One of the valid rearrangements of nums is [1, 2, 3, 4].
//     The prefix sums for this arrangement are 1, 3, 6, and 10, none of which are equal to k = 5.

// Example 2:
// Input: nums = [1,2,3], k = 6
// Output: []
// Explanation:
//     The sum of all elements of nums is 6, so the prefix sum of the entire array is always 6 regardless of the rearrangement.
//     Therefore, no valid rearrangement exists, so the answer is an empty array.

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{9}
//     1 <= k <= 10^{14}

import "fmt"
import "slices"

func rearrangeArray(nums []int, k int64) []int {
    // 找到最小值下标
    mni := 0
    for idx, v := range nums {
        if v < nums[mni] {
            mni = idx
        }
    }
    nums[0], nums[mni] = nums[mni], nums[0]
    // 找到最大值下标
    mxi := 0
    for idx, v := range nums {
        if v > nums[mxi] {
            mxi = idx
        }
    }
    nums[len(nums)-1], nums[mxi] = nums[mxi], nums[len(nums)-1]
    remaining, found, target  := k, false, 0
    for i, v := range nums {
        remaining -= int64(v)
        if remaining == 0 {
            target, found = i, true
            break
        }
    }
    if !found {
        return nums
    }
    n := len(nums)
    if target == n-1 || nums[0] == nums[n-1] {
        return []int{}
    }
    j := target
    if nums[target] >= nums[n-1] {
        j = 0
    }
    nums[j], nums[n-1] = nums[n-1], nums[j]
    return nums
}

func rearrangeArray1(nums []int, k int64) []int {
    n, sum := len(nums), 0
    mni := slices.Index(nums, slices.Min(nums))
    nums[mni], nums[0] = nums[0], nums[mni]
    mxi := slices.Index(nums, slices.Max(nums))
    nums[mxi], nums[n-1] = nums[n-1], nums[mxi]
    for i, v := range nums {
        sum += v
        if sum < int(k) {
            continue
        }
        if sum == int(k) {
            if i == n-1 || nums[0] == nums[n-1] {
                return nil
            }
            if nums[i] == nums[n-1] {
                nums[i], nums[0] = nums[0], nums[i]
            }
            nums[i], nums[n-1] = nums[n-1], nums[i]
        }
        break
    }
    return nums
}

func main() {
    // Example 1:
    // Input: nums = [3,1,4,2], k = 5
    // Output: [1,2,3,4]
    // Explanation:
    //     One of the valid rearrangements of nums is [1, 2, 3, 4].
    //     The prefix sums for this arrangement are 1, 3, 6, and 10, none of which are equal to k = 5.
    fmt.Println(rearrangeArray([]int{3,1,4,2}, 5)) // [1,2,3,4]
    // Example 2:
    // Input: nums = [1,2,3], k = 6
    // Output: []
    // Explanation:
    //     The sum of all elements of nums is 6, so the prefix sum of the entire array is always 6 regardless of the rearrangement.
    //     Therefore, no valid rearrangement exists, so the answer is an empty array.
    fmt.Println(rearrangeArray([]int{1,2,3}, 6)) // []

    fmt.Println(rearrangeArray([]int{1,2,3,4,5,6,7,8,9}, 2)) // [1 2 3 4 5 6 7 8 9]
    fmt.Println(rearrangeArray([]int{9,8,7,6,5,4,3,2,1}, 2)) // [1 8 7 6 5 4 3 2 9]

    fmt.Println(rearrangeArray1([]int{3,1,4,2}, 5)) // [1,2,3,4]
    fmt.Println(rearrangeArray1([]int{1,2,3}, 6)) // []
    fmt.Println(rearrangeArray1([]int{1,2,3,4,5,6,7,8,9}, 2)) // [1 2 3 4 5 6 7 8 9]
    fmt.Println(rearrangeArray1([]int{9,8,7,6,5,4,3,2,1}, 2)) // [1 8 7 6 5 4 3 2 9]
}