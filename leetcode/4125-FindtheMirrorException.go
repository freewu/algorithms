package main 

// 4125. Find the Mirror Exception
// You are given an integer array nums.

// An integer in nums is a Mirror Exception if reversing its digits (ignoring leading zeros) produces an integer that is not in nums.

// Return the value of the Mirror Exception, or -1 if none exists.

// It is guaranteed that at most one distinct value in nums is a Mirror Exception, even if it appears multiple times.

// Example 1:
// Input: nums = [19,18,18,18,91]
// Output: 18
// Explanation:
//     The distinct integers in nums are 18, 19, and 91.
//     The reverse of 19 is 91, which is present in nums.
//     The reverse of 91 is 19, which is present in nums.
//     The reverse of 18 is 81, which is not present in nums.
//     Therefore, 18 is the Mirror Exception.

// Example 2:
// Input: nums = [7]
// Output: -1
// Explanation:
//     The reverse of 7 is 7 itself, which is present in nums.
//     Therefore, no Mirror Exception exists, and we return -1.

// Constraints:
//     1 <= nums.length <= 100
//     1 <= nums[i] <= 100
//     It is guaranteed that at most one distinct value in nums is a Mirror Exception.

import "fmt"

func findMirrorException(nums []int) int {
    mp := map[int]bool{}
    for _, v := range nums {
        mp[v] = true
    }
    for _, v := range nums {
        rev := 0
        for v := v; v > 0; v /= 10 {
            rev = rev*10 + v % 10
        }
        if !mp[rev] {
            return v
        }
    }
    return -1
}

func findMirrorException1(nums []int) int {
    mp := make([]bool, 101)
    for _, v := range nums {
        mp[v] = true
    }
    for _, v := range nums {
        rev := 0
        for v := v; v > 0; v /= 10 {
            rev = rev * 10 + v % 10
        }
        if!mp[rev] {
            return v
        }
    }
    return -1
}

func main() {
    // Example 1:
    // Input: nums = [19,18,18,18,91]
    // Output: 18
    // Explanation:
    //     The distinct integers in nums are 18, 19, and 91.
    //     The reverse of 19 is 91, which is present in nums.
    //     The reverse of 91 is 19, which is present in nums.
    //     The reverse of 18 is 81, which is not present in nums.
    //     Therefore, 18 is the Mirror Exception.
    fmt.Println(findMirrorException([]int{19,18,18,18,91})) // 18
    // Example 2:
    // Input: nums = [7]
    // Output: -1
    // Explanation:
    //     The reverse of 7 is 7 itself, which is present in nums.
    //     Therefore, no Mirror Exception exists, and we return -1.
    fmt.Println(findMirrorException([]int{7})) // -1

    fmt.Println(findMirrorException([]int{1,2,3,4,5,6,7,8,9})) // -1
    fmt.Println(findMirrorException([]int{9,8,7,6,5,4,3,2,1})) // -1

    fmt.Println(findMirrorException1([]int{19,18,18,18,91})) // 18
    fmt.Println(findMirrorException1([]int{7})) // -1
    fmt.Println(findMirrorException1([]int{1,2,3,4,5,6,7,8,9})) // -1
    fmt.Println(findMirrorException1([]int{9,8,7,6,5,4,3,2,1})) // -1
}