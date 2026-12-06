package main

// 4134. K-Step Array Simulation
// You are given an integer array nums of length n and an integer k.

// Initially, updated is a copy of nums.

// In each step, updated is modified using nums. For each index i, independently apply the following rules:
//     1. If i > 0 and nums[i] > nums[i - 1], increment updated[i] by 1.
//     2. If i < n - 1 and nums[i] <= nums[i + 1], decrement updated[i] by 1.

// All updates are performed simultaneously, using only the values from the current array nums to determine the changes.

// After computing the updated array for the current step, set nums = updated for the next step.

// Return nums after exactly k steps.

// Example 1:
// Input: nums = [3,1,2,4,2], k = 1
// Output: [3,0,2,5,2]
// Explanation:
// Initially, updated = nums = [3, 1, 2, 4, 2]. The Step 1 updates are as follows:
//  i nums[i] nums[i] > nums[i - 1] nums[i] <= nums[i + 1] Change updated[i]
//  0 3 No left neighbor False 0 3
//  1 1 False True -1 0
//  2 2 True True (+1) + (-1) = 0 2
//  3 4 True False +1 5
//  4 2 False No right neighbor 0 2
// After Step 1, nums = updated = [3, 0, 2, 5, 2]. Since k = 1, we return [3, 0, 2, 5, 2].

// Example 2:
// Input: nums = [1,1,2,2], k = 2
// Output: [-1,-1,2,2]
// Explanation:
// Initially, updated = nums = [1, 1, 2, 2]. The Step 1 updates are as follows:
//  i nums[i] nums[i] > nums[i - 1] nums[i] <= nums[i + 1] Change updated[i]
//  0 1 No left neighbor True -1 0
//  1 1 False True -1 0
//  2 2 True True (+1) + (-1) = 0 2
//  3 2 False No right neighbor 0 2
// After Step 1, nums = updated = [0, 0, 2, 2]. The Step 2 updates are as follows:
//  i nums[i] nums[i] > nums[i - 1] nums[i] <= nums[i + 1] Change updated[i]
//  0 0 No left neighbor True -1 -1
//  1 0 False True -1 -1
//  2 2 True True (+1) + (-1) = 0 2
//  3 2 False No right neighbor 0 2
// After Step 2, nums = updated = [-1, -1, 2, 2]. Since k = 2, we return [-1, -1, 2, 2].

// Constraints:
//     2 <= n == nums.length <= 100
//     1 <= nums[i] <= 100
//     1 <= k <= 100

import "fmt"

func simulateArray(nums []int, k int) []int {
    n := len(nums)
    temp := make([]int, n)   // holds the values of the current step
    for j := 0; j < k; j++ {
        for i := 0; i < n; i++ {
            temp[i] = nums[i] // default: no change
            if i > 0 && nums[i] > nums[i - 1] { // left neighbour is smaller
                temp[i]++
            }   
            if i < n - 1 && nums[i] <= nums[i + 1] { // right neighbour is greater or equal
                temp[i]--
            }   
        }
        // apply the step: new values become the input of the next step
        for i := 0; i < n; i++ {
            nums[i] = temp[i]
        }
    }
    return nums
}

func simulateArray1(nums []int, k int) []int {
    for _, t := range [2]int{min(k, 1), k - 1} {
        up := 0 // 1 if nums[i] > nums[i-1], using old values
        for i := range nums {
            d, next := up, 0
            if i+1 < len(nums) {
                if nums[i] <= nums[i+1] {
                    d--
                }
                if nums[i] < nums[i+1] {
                    next = 1
                }
            }
            nums[i] += d * t
            up = next
        }
    }
    return nums
}

func main() {
    // Example 1:
    // Input: nums = [3,1,2,4,2], k = 1
    // Output: [3,0,2,5,2]
    // Explanation:
    // Initially, updated = nums = [3, 1, 2, 4, 2]. The Step 1 updates are as follows:
    //  i nums[i] nums[i] > nums[i - 1] nums[i] <= nums[i + 1] Change updated[i]
    //  0 3 No left neighbor False 0 3
    //  1 1 False True -1 0
    //  2 2 True True (+1) + (-1) = 0 2
    //  3 4 True False +1 5
    //  4 2 False No right neighbor 0 2
    // After Step 1, nums = updated = [3, 0, 2, 5, 2]. Since k = 1, we return [3, 0, 2, 5, 2].
    fmt.Println(simulateArray([]int{3,1,2,4,2}, 1)) // [3,0,2,5,2]
    // Example 2:
    // Input: nums = [1,1,2,2], k = 2
    // Output: [-1,-1,2,2]
    // Explanation:
    // Initially, updated = nums = [1, 1, 2, 2]. The Step 1 updates are as follows:
    //  i nums[i] nums[i] > nums[i - 1] nums[i] <= nums[i + 1] Change updated[i]
    //  0 1 No left neighbor True -1 0
    //  1 1 False True -1 0
    //  2 2 True True (+1) + (-1) = 0 2
    //  3 2 False No right neighbor 0 2
    // After Step 1, nums = updated = [0, 0, 2, 2]. The Step 2 updates are as follows:
    //  i nums[i] nums[i] > nums[i - 1] nums[i] <= nums[i + 1] Change updated[i]
    //  0 0 No left neighbor True -1 -1
    //  1 0 False True -1 -1
    //  2 2 True True (+1) + (-1) = 0 2
    //  3 2 False No right neighbor 0 2
    // After Step 2, nums = updated = [-1, -1, 2, 2]. Since k = 2, we return [-1, -1, 2, 2].
    fmt.Println(simulateArray([]int{1,1,2,2}, 2)) // [-1,-1,2,2]

    fmt.Println(simulateArray([]int{1,2,3,4,5,6,7,8,9}, 2)) // [-1 2 3 4 5 6 7 8 11]
    fmt.Println(simulateArray([]int{9,8,7,6,5,4,3,2,1}, 2)) // [9 8 7 6 5 4 3 2 1]

    fmt.Println(simulateArray1([]int{3,1,2,4,2}, 1)) // [3,0,2,5,2]
    fmt.Println(simulateArray1([]int{1,1,2,2}, 2)) // [-1,-1,2,2]
    fmt.Println(simulateArray1([]int{1,2,3,4,5,6,7,8,9}, 2)) // [-1 2 3 4 5 6 7 8 11]
    fmt.Println(simulateArray1([]int{9,8,7,6,5,4,3,2,1}, 2)) // [9 8 7 6 5 4 3 2 1]
}