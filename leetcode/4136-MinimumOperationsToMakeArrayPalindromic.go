package main

// 4136. Minimum Operations to Make Array Palindromic
// You are given an integer array nums.

// You may perform the following operation any number of times, including zero times:
//     1. Choose two integers x and y, and replace every occurrence of x in nums with y.

// Return the minimum number of operations required to transform nums into a palindromic array.

// Example 1:
// Input: nums = [1,2,3,3,1,4]
// Output: 2
// Explanation:
// One sequence of operations to transform nums into a palindromic array is:
//     Choose x = 1 and y = 4 to transform nums into [4, 2, 3, 3, 4, 4].
//     Choose x = 2 and y = 4 to transform nums into [4, 4, 3, 3, 4, 4], which is a palindromic array.

// Example 2:
// Input: nums = [1,2,3,4,5]
// Output: 2
// Explanation:
// One sequence of operations to transform nums into a palindromic array is:
//     Choose x = 1 and y = 5 to transform nums into [5, 2, 3, 4, 5].
//     Choose x = 4 and y = 2 to transform nums into [5, 2, 3, 2, 5], which is a palindromic array.

// Example 3:
// Input: nums = [3,4,3]
// Output: 0
// Explanation:
// nums is already a palindromic array.

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{9}

import "fmt"

// 并查集
func minOperations(nums []int) int {
    res, parent := 0, map[int]int{}
    var find func(int) int
    find = func(x int) int {
        if _, ok := parent[x]; !ok {
            parent[x] = x
        }
        if parent[x] != x {
            parent[x] = find(parent[x])
        }
        return parent[x]
    }
    for i := range len(nums) / 2 {
        x, y := find(nums[i]), find(nums[len(nums) - 1 - i])
        if x != y {
            parent[x] = y
            res++
        }
    }
    return res
}

func minOperations1(nums []int) int {
    uf := map[int32]int32{} // uf[i] <= i
    for i, j := 0, len(nums)-1; i < j; i, j = i+1, j-1 {
        x, y := int32(nums[i]), int32(nums[j])
        for x != y {
            if x > y {
                x, y = y, x
            }
            p, ok := uf[x]
            uf[x] = y
            if !ok {
                break
            }
            x = p
        }
    }
    return len(uf)
}

func main() {
    // Example 1:
    // Input: nums = [1,2,3,3,1,4]
    // Output: 2
    // Explanation:
    // One sequence of operations to transform nums into a palindromic array is:
    //     Choose x = 1 and y = 4 to transform nums into [4, 2, 3, 3, 4, 4].
    //     Choose x = 2 and y = 4 to transform nums into [4, 4, 3, 3, 4, 4], which is a palindromic array.
    fmt.Println(minOperations([]int{1,2,3,3,1,4})) // 2
    // Example 2:
    // Input: nums = [1,2,3,4,5]
    // Output: 2
    // Explanation:
    // One sequence of operations to transform nums into a palindromic array is:
    //     Choose x = 1 and y = 5 to transform nums into [5, 2, 3, 4, 5].
    //     Choose x = 4 and y = 2 to transform nums into [5, 2, 3, 2, 5], which is a palindromic array.
    fmt.Println(minOperations([]int{1,2,3,4,5})) // 2
    // Example 3:
    // Input: nums = [3,4,3]
    // Output: 0
    // Explanation:
    // nums is already a palindromic array.
    fmt.Println(minOperations([]int{3,4,3})) // 0

    fmt.Println(minOperations([]int{1,2,3,4,5,6,7,8,9})) // 4
    fmt.Println(minOperations([]int{9,8,7,6,5,4,3,2,1})) // 4

    fmt.Println(minOperations1([]int{1,2,3,3,1,4})) // 2
    fmt.Println(minOperations1([]int{1,2,3,4,5})) // 2
    fmt.Println(minOperations1([]int{3,4,3})) // 0
    fmt.Println(minOperations1([]int{1,2,3,4,5,6,7,8,9})) // 4
    fmt.Println(minOperations1([]int{9,8,7,6,5,4,3,2,1})) // 4
}