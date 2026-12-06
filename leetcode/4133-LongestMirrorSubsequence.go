package main

// 4133. Longest Mirror Subsequence
// You are given an integer array nums.

// A non-empty subsequence is called a mirror subsequence if the sum of its first half is equal to the sum of its second half.

// For subsequences of odd length, the middle element is ignored when comparing the two halves. 
// In particular, a subsequence of length 1 is always a mirror subsequence.

// Return an integer denoting the length of the longest mirror subsequence in nums.

// Example 1:
// Input: nums = [4,-5,9,2,3,-4]
// Output: 5
// Explanation:
//     One longest mirror subsequence is [4, -5, 9, 3, -4].
//     Its first half is [4, -5], with sum 4 + (-5) = -1.
//     The middle element 9 is ignored.
//     Its second half is [3, -4], with sum 3 + (-4) = -1.
//     Thus, this subsequence is a mirror subsequence of length 5.

// Example 2:
// Input: nums = [1,2,1,2]
// Output: 4
// Explanation:
//     The entire array is a mirror subsequence.
//     Its first half is [1, 2], with sum 1 + 2 = 3.
//     Its second half is [1, 2], with sum 1 + 2 = 3.
//     Since both sums are equal, the answer is 4.

// Example 3:
// Input: nums = [1,2,3]
// Output: 1
// Explanation:
// There is no mirror subsequence of length 2 or 3, so the answer is 1.

// Constraints:
//     1 <= nums.length <= 50
//     -20 <= nums[i] <= 20

import "fmt"
import "math/bits"
import "maps"

func longestMirrorSubsequence(nums []int) int {
    res, n := 1, len(nums)
    suffix := make([]map[int]int, n + 1)
    suffix[n] = map[int]int{ 0: 1 }
    for i := n - 1; i > 0; i-- {
        x := nums[i]
        suffix[i] = maps.Clone(suffix[i+1])
        for s, mask := range suffix[i+1] {
            // 刷表法：从 s 转移到 s+x
            suffix[i][s+x] |= mask << 1 // mask 中的长度都加一
        }
    }
    mp := map[int]int{ 0: 1 }
    for i, x := range nums[:n-1] {
        nf := maps.Clone(mp)
        for s, mask := range mp {
            nf[s+x] |= mask << 1
        }
        mp = nf
        for s, mask := range mp {
            // 偶数长度
            if t, ok := suffix[i+1][s]; ok {
                mxl := bits.Len(uint(mask & t)) - 1
                res = max(res, mxl * 2)
            }
            // 奇数长度
            if t, ok := suffix[i+2][s]; ok {
                mxl := bits.Len(uint(mask & t)) - 1
                res = max(res, mxl * 2 + 1)
            }
        }
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [4,-5,9,2,3,-4]
    // Output: 5
    // Explanation:
    //     One longest mirror subsequence is [4, -5, 9, 3, -4].
    //     Its first half is [4, -5], with sum 4 + (-5) = -1.
    //     The middle element 9 is ignored.
    //     Its second half is [3, -4], with sum 3 + (-4) = -1.
    //     Thus, this subsequence is a mirror subsequence of length 5.
    fmt.Println(longestMirrorSubsequence([]int{4,-5,9,2,3,-4})) // 5
    // Example 2:
    // Input: nums = [1,2,1,2]
    // Output: 4
    // Explanation:
    //     The entire array is a mirror subsequence.
    //     Its first half is [1, 2], with sum 1 + 2 = 3.
    //     Its second half is [1, 2], with sum 1 + 2 = 3.
    //     Since both sums are equal, the answer is 4.
    fmt.Println(longestMirrorSubsequence([]int{1,2,1,2})) // 4
    // Example 3:
    // Input: nums = [1,2,3]
    // Output: 1
    // Explanation:
    // There is no mirror subsequence of length 2 or 3, so the answer is 1.
    fmt.Println(longestMirrorSubsequence([]int{1,2,3})) // 1

    fmt.Println(longestMirrorSubsequence([]int{1,2,3,4,5,6,7,8,9})) // 1
    fmt.Println(longestMirrorSubsequence([]int{9,8,7,6,5,4,3,2,1})) // 1
}