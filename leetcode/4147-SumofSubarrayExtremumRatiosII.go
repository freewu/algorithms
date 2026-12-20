package main

// 4147. Sum of Subarray Extremum Ratios II
// You are given an integer array nums.

// For a subarray, let:
//     1. mx be the maximum value of the subarray.
//     2. mn be the minimum value of the subarray.

// The extremum ratio of a subarray is defined as mx / mn, where the division is performed exactly without rounding. 
// For example, 3 / 2 = 1.5 and 7 / 4 = 1.75.

// Return the sum of the extremum ratios of all subarrays of nums.

// Answers with a relative error of at most 10^{-5} will be accepted. 
// Standard 64-bit floating-point types, such as double in C++ and Java, Number in JavaScript, and float in Python, provide sufficient precision to meet this tolerance.

// A subarray is a contiguous, non-empty sequence of elements within an array.

// Example 1:
// Input: nums = [1,3,2]
// Output: 10.50000
// Explanation:
//  Subarray Values Maximum Value Minimum Value Extremum Ratio
//  nums[0..0] [1] 1 1 1 / 1 = 1
//  nums[0..1] [1, 3] 3 1 3 / 1 = 3
//  nums[0..2] [1, 3, 2] 3 1 3 / 1 = 3
//  nums[1..1] [3] 3 3 3 / 3 = 1
//  nums[1..2] [3, 2] 3 2 3 / 2 = 1.5
//  nums[2..2] [2] 2 2 2 / 2 = 1
// The sum of the extremum ratios of all 6 subarrays is 1 + 3 + 3 + 1 + 1.5 + 1 = 10.5.

// Example 2:
// Input: nums = [3,7]
// Output: 4.33333
// Explanation:
//  Subarray Values Maximum Value Minimum Value Extremum Ratio
//  nums[0..0] [3] 3 3 3 / 3 = 1
//  nums[0..1] [3, 7] 7 3 7 / 3 ≈ 2.33333
//  nums[1..1] [7] 7 7 7 / 7 = 1
// The sum of the extremum ratios of all 3 subarrays is 1 + 7 / 3 + 1 ≈ 4.33333.

// Example 3:
// Input: nums = [6,6,6,6,6]
// Output: 15.00000
// Explanation:
//     All 15 subarrays have a maximum value of 6 and a minimum value of 6. 
//     Thus, each subarray has an extremum ratio of 6 / 6 = 1.
//     Therefore, the sum of the extremum ratios of all subarrays is 15.

// Constraints:
//     1 <= nums.length <= 5 * 10^{4}
//     1 <= nums[i] <= 5 * 10^{4}

import "fmt"

func extremumRatioSum(nums []int) float64 {
    res := float64(0.0)
    var solve func(l, r int)
    solve = func(l, r int) {
        if l == r {
            res++
            return
        }
        mid := (l + r) / 2
        solve(l, mid)
        solve(mid+1, r)
        // 预处理右半的前缀最大值、前缀最小值、三个前缀和
        size := r - mid
        rMax := make([]int, size+1)
        rMin := make([]int, size+1)
        sumMax := make([]int, size+1)
        sumMin := make([]float64, size+1)
        sumMaxMin := make([]float64, size+1)
        mx, mn := 0, 1 << 31
        for i := 1; i <= size; i++ {
            x := nums[mid+i]
            mx = max(mx, x)
            mn = min(mn, x)
            rMax[i] = mx
            rMin[i] = mn
            sumMax[i] = sumMax[i-1] + mx
            sumMin[i] = sumMin[i-1] + 1/float64(mn)
            sumMaxMin[i] = sumMaxMin[i-1] + float64(mx)/float64(mn)
        }
        p, q := 0, 0
        mx, mn = 0, 1 << 31
        for i := mid; i >= l; i-- {
            mx = max(mx, nums[i])
            for p < size && rMax[p+1] <= mx {
                p++
            }
            mn = min(mn, nums[i])
            for q < size && rMin[q+1] >= mn {
                q++
            }
            // 最大值和最小值都来自左半
            res += float64(min(p, q)*mx) / float64(mn)
            if p < q {
                // 最大值来自右半，最小值来自左半
                res += float64(sumMax[q]-sumMax[p]) / float64(mn)
            } else if q < p {
                // 最大值来自左半，最小值来自右半
                res += float64(mx) * (sumMin[p] - sumMin[q])
            }
            // 最大值和最小值都来自右半
            res += sumMaxMin[size] - sumMaxMin[max(p, q)]
        }
    }
    solve(0, len(nums)-1)
    return res
}

func extremumRatioSum1(nums []int) float64 {
    var dfs func(int, int) float64
    dfs = func(l, r int) float64 {
        if l == r {
            return 1
        }
        mid := (l + r) / 2
        res := dfs(l, mid) + dfs(mid+1, r)
        m := r - mid
        mx, mn := make([]int, m), make([]int, m)
        inv, sumMx, ratio := make([]float64, m+1), make([]float64, m+1), make([]float64, m+1)
        high, low := 0, 2147483647
        for j := 0; j < m; j++ {
            v := nums[mid + 1 + j]
            if v > high {
                high = v
            }
            if v < low {
                low = v
            }
            mx[j], mn[j] = high, low
            inv[j+1] = inv[j] + 1/float64(low)
            sumMx[j+1] = sumMx[j] + float64(high)
            ratio[j+1] = ratio[j] + float64(high)/float64(low)
        }
        high, low = 0, 1 << 31
        p, q := 0, 0
        for i := mid; i >= l; i-- {
            if nums[i] > high {
                high = nums[i]
            }
            if nums[i] < low {
                low = nums[i]
            }
            for p < m && mx[p] <= high {
                p++
            }
            for q < m && mn[q] >= low {
                q++
            }
            small, big := p, q
            if p > q {
                small, big = q, p
            }
            res += float64(small) * float64(high) / float64(low)
            if q < p {
                res += float64(high) * (inv[p] - inv[q])
            }
            if p < q {
                res += (sumMx[q] - sumMx[p]) / float64(low)
            }
            res += ratio[m] - ratio[big]
        }
        return res
    }
    return dfs(0, len(nums)-1)
}

func main() {
    // Example 1:
    // Input: nums = [1,3,2]
    // Output: 10.50000
    // Explanation:
    //  Subarray Values Maximum Value Minimum Value Extremum Ratio
    //  nums[0..0] [1] 1 1 1 / 1 = 1
    //  nums[0..1] [1, 3] 3 1 3 / 1 = 3
    //  nums[0..2] [1, 3, 2] 3 1 3 / 1 = 3
    //  nums[1..1] [3] 3 3 3 / 3 = 1
    //  nums[1..2] [3, 2] 3 2 3 / 2 = 1.5
    //  nums[2..2] [2] 2 2 2 / 2 = 1
    // The sum of the extremum ratios of all 6 subarrays is 1 + 3 + 3 + 1 + 1.5 + 1 = 10.5.
    fmt.Println(extremumRatioSum([]int{1,3,2})) // 10.50000
    // Example 2:
    // Input: nums = [3,7]
    // Output: 4.33333
    // Explanation:
    //  Subarray Values Maximum Value Minimum Value Extremum Ratio
    //  nums[0..0] [3] 3 3 3 / 3 = 1
    //  nums[0..1] [3, 7] 7 3 7 / 3 ≈ 2.33333
    //  nums[1..1] [7] 7 7 7 / 7 = 1
    // The sum of the extremum ratios of all 3 subarrays is 1 + 7 / 3 + 1 ≈ 4.33333.
    fmt.Println(extremumRatioSum([]int{3,7})) // 4.33333
    // Example 3:
    // Input: nums = [6,6,6,6,6]
    // Output: 15.00000
    // Explanation:
    //     All 15 subarrays have a maximum value of 6 and a minimum value of 6. 
    //     Thus, each subarray has an extremum ratio of 6 / 6 = 1.
    //     Therefore, the sum of the extremum ratios of all subarrays is 15.
    fmt.Println(extremumRatioSum([]int{6,6,6,6,6})) // 15.00000

    fmt.Println(extremumRatioSum([]int{1,2,3,4,5,6,7,8,9})) // 109.30357142857143
    fmt.Println(extremumRatioSum([]int{9,8,7,6,5,4,3,2,1})) // 109.30357142857143

    fmt.Println(extremumRatioSum1([]int{1,3,2})) // 10.50000
    fmt.Println(extremumRatioSum1([]int{3,7})) // 4.33333
    fmt.Println(extremumRatioSum1([]int{6,6,6,6,6})) // 15.00000
    fmt.Println(extremumRatioSum1([]int{1,2,3,4,5,6,7,8,9})) // 109.30357142857143
    fmt.Println(extremumRatioSum1([]int{9,8,7,6,5,4,3,2,1})) // 109.30357142857143
}