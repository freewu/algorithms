package main

// 4141. Longest Subsequence With Prime Differences II
// You are given an integer array nums.

// A subsequence of nums is called good if the absolute difference between every pair of adjacent elements in the subsequence is a prime number.

// In other words, if a subsequence is [nums[i_{1}], nums[i_{2}], ..., nums[i_{k}]], where i_{1} < i_{2} < ... < i_{k}, 
// then abs(nums[i_{j}] - nums[i_{j-1}]) must be prime for every 2 <= j <= k.

// A subsequence consisting of a single element is always considered good.

// Return the length of the longest good subsequence of nums.

// Notes:
//     1. A subsequence is an array that can be derived from another array by deleting some 
//        or no elements without changing the order of the remaining elements.
//     2. A prime number is a natural number greater than 1 with only two factors, 1 and itself.
//     3. Here, abs(x - y) represents the absolute difference between x and y.

// Example 1:
// Input: nums = [1,4,6,10]
// Output: 3
// Explanation:
//     One of the longest good subsequences of nums is [1, 4, 6].
//     The absolute differences between adjacent elements are abs(4 - 1) = 3 and abs(6 - 4) = 2. Both 3 and 2 are prime numbers.
//     Thus, the answer is 3.

// Example 2:
// Input: nums = [1,4,10,9,6]
// Output: 4
// Explanation:
//     One of the longest good subsequences of nums is [1, 4, 9, 6].
//     The absolute differences between adjacent elements are abs(4 - 1) = 3, abs(9 - 4) = 5 and abs(6 - 9) = 3. All of them are prime numbers.
//     Thus, the answer is 4.

// Constraints:
//     2 <= nums.length <= 1000
//     1 <= nums[i] <= 10^{7}

import "fmt"

func longestGoodSubsequence(nums []int) int {
    res, n, mn, mx  := 1, len(nums),  nums[0], nums[0]
    for _, v := range nums {
        mn, mx = min(mn, v), max(mx, v)
    }
    limit := mx - mn
    prime := make([]bool, limit + 1)
    for i := range prime {
        prime[i] = true
    }
    prime[0] = false
    if limit >= 1 {
        prime[1] = false
    }
    for i := 2; i <= limit / i; i++ {
        if prime[i] {
            for j := i * i; j <= limit; j += i {
                prime[j] = false
            }
        }
    }
    abs := func(x int) int { if x < 0 { return -x; }; return x; }
    dp := make([]int, n)
    for i := 0; i < n; i++ {
        dp[i] = 1
        for j := 0; j < i; j++ {
            diff := abs(nums[i] - nums[j])
            if prime[diff] && dp[j]+1 > dp[i] {
                dp[i] = dp[j] + 1
            }
        }
        if dp[i] > res {
            res = dp[i]
        }
    }
    return res
}

const MX = 10_000_007

var isPrime []bool

func init() {
    isPrime = make([]bool, MX)
    for i := range isPrime {
        isPrime[i] = true
    }
    isPrime[0], isPrime[1] = false, false
    for i := 2; i < MX; i++ {
        if isPrime[i] {
            for j := i * i; j < MX; j += i {
                isPrime[j] = false
            }
        }
    }
}

func longestGoodSubsequence1(nums []int) int {
    res, n := 1, len(nums)
    f := make([]int, n)
    abs := func(x int) int { if x < 0 { return -x; }; return x; }
    for i := range n {
        f[i] = 1
        for j := range i {
            d := abs(nums[i] - nums[j])
            if isPrime[d] {
                f[i] = max(f[i], f[j]+1)
            }
        }
        res = max(res, f[i])
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [1,4,6,10]
    // Output: 3
    // Explanation:
    //     One of the longest good subsequences of nums is [1, 4, 6].
    //     The absolute differences between adjacent elements are abs(4 - 1) = 3 and abs(6 - 4) = 2. Both 3 and 2 are prime numbers.
    //     Thus, the answer is 3.
    fmt.Println(longestGoodSubsequence([]int{1,4,6,10})) // 3
    // Example 2:
    // Input: nums = [1,4,10,9,6]
    // Output: 4
    // Explanation:
    //     One of the longest good subsequences of nums is [1, 4, 9, 6].
    //     The absolute differences between adjacent elements are abs(4 - 1) = 3, abs(9 - 4) = 5 and abs(6 - 9) = 3. All of them are prime numbers.
    //     Thus, the answer is 4.
    fmt.Println(longestGoodSubsequence([]int{1,4,10,9,6})) // 4

    fmt.Println(longestGoodSubsequence([]int{1,2,3,4,5,6,7,8,9})) // 5
    fmt.Println(longestGoodSubsequence([]int{9,8,7,6,5,4,3,2,1})) // 5

    fmt.Println(longestGoodSubsequence1([]int{1,4,6,10})) // 3
    fmt.Println(longestGoodSubsequence1([]int{1,4,10,9,6})) // 4
    fmt.Println(longestGoodSubsequence1([]int{1,2,3,4,5,6,7,8,9})) // 5
    fmt.Println(longestGoodSubsequence1([]int{9,8,7,6,5,4,3,2,1})) // 5
}