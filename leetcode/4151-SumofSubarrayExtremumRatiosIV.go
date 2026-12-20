package main

// 4151. Sum of Subarray Extremum Ratios IV
// You are given an integer array nums consisting of distinct integers.

// For a subarray, let:
//     1. mx be the maximum value of the subarray.
//     2. mn be the minimum value of the subarray.

// The extremum ratio of a subarray is defined as mx / mn, where the division is rounded down to the nearest integer. 
// For example, 4 / 3 = 1 and 13 / 5 = 2.

// Return the sum of the extremum ratios of all subarrays of nums.

// A subarray is a contiguous, non-empty sequence of elements within an array.

// Example 1:
// Input: nums = [2,5,3]
// Output: 8
// Explanation:
//  Subarray Values Maximum Value Minimum Value Extremum Ratio
//  nums[0..0] [2] 2 2 2 / 2 = 1
//  nums[0..1] [2, 5] 5 2 5 / 2 = 2
//  nums[0..2] [2, 5, 3] 5 2 5 / 2 = 2
//  nums[1..1] [5] 5 5 5 / 5 = 1
//  nums[1..2] [5, 3] 5 3 5 / 3 = 1
//  nums[2..2] [3] 3 3 3 / 3 = 1
// The sum of the extremum ratios of all 6 subarrays is 1 + 2 + 2 + 1 + 1 + 1 = 8.

// Example 2:
// Input: nums = [2,10]
// Output: 7
// Explanation:
//  Subarray Values Maximum Value Minimum Value Extremum Ratio
//  nums[0..0] [2] 2 2 2 / 2 = 1
//  nums[0..1] [2, 10] 10 2 10 / 2 = 5
//  nums[1..1] [10] 10 10 10 / 10 = 1
// The sum of the extremum ratios of all 3 subarrays is 1 + 5 + 1 = 7.

// Example 3:
// Input: nums = [1]
// Output: 1
// Explanation:
// The only subarray is [1], whose extremum ratio is 1 / 1 = 1. 
// Therefore, the answer is 1.

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{5}
//     All integers in nums are distinct.

import "fmt"
import "math/bits"
import "slices"

type SegmentTree []int

func newSegmentTree(nums []int) SegmentTree {
    n := len(nums)
    t := make(SegmentTree, 2 << bits.Len(uint(n-1)))
    t.build(nums, 1, 0, n-1)
    return t
}

func (t SegmentTree) build(nums []int, node, l, r int) {
    if l == r {
        t[node] = nums[l]
        return
    }
    m := (l + r) >> 1
    t.build(nums, node*2, l, m)
    t.build(nums, node*2+1, m+1, r)
    t[node] = max(t[node*2], t[node*2+1])
}

// 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
func (t SegmentTree) findFirst(node, l, r, ql, qr, target int) int {
    if l > qr || r < ql || t[node] < target {
        return qr + 1
    }
    if l == r {
        return l
    }
    m := (l + r) >> 1
    i := t.findFirst(node*2, l, m, ql, qr, target)
    if i > qr {
        i = t.findFirst(node*2+1, m+1, r, ql, qr, target)
    }
    return i
}

// 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
func (t SegmentTree) findLast(node, l, r, ql, qr, target int) int {
    if l > qr || r < ql || t[node] < target {
        return ql - 1
    }
    if l == r {
        return l
    }
    m := (l + r) >> 1
    i := t.findLast(node*2+1, m+1, r, ql, qr, target)
    if i < ql {
        i = t.findLast(node*2, l, m, ql, qr, target)
    }
    return i
}

func extremumRatioSum(nums []int) int64 {
    n := len(nums)
    // 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
    // 左侧若不存在则为 -1，右侧若不存在则为 n
    left, right, st := make([]int, n), make([]int, n), []int{-1} // 哨兵
    for i, x := range nums {
        for len(st) > 1 && nums[st[len(st)-1]] >= x {
            right[st[len(st)-1]] = i
            st = st[:len(st)-1]
        }
        left[i] = st[len(st)-1]
        st = append(st, i)
    }
    for _, i := range st[1:] {
        right[i] = n
    }
    t := newSegmentTree(nums)
    mx := slices.Max(nums)
    res := n * (n + 1) / 2 * mx
    for i, x := range nums {
        l, r := left[i], right[i]
        for y := x * 2; y <= mx; y += x {
            // 找到左右两侧最近的 >= y 的位置
            p := t.findLast(1, 0, n-1, l+1, i, y)
            q := t.findFirst(1, 0, n-1, i, r-1, y)
            // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
            res -= (i - p) * (q - i)
        }
        // 对于 k > mx/x 的情况，这些子数组都不合法
        res -= (i - l) * (r - i) * (mx - mx/x)
    }
    return int64(res)
}

var left, right, uf, end, next [100_000]int32   
var head, pos [100_001]int32
var stack = [100_001]int32{-1}

func find(v int32) int32 {
    for uf[v] != v {
        uf[v] = uf[uf[v]]
        v = uf[v]
    }
    return v
}

func extremumRatioSum1(nums []int) int64 {
    n, mx, st := int32(len(nums)), slices.Max(nums), 1
    sum := len(nums) * (len(nums) + 1) / 2
    for i := range n {
        v := nums[i]
        pos[v] = i + 1
        for st > 1 && nums[stack[st-1]] > v {
            right[stack[st-1]] = i
            st--
        }
        left[i], right[i] = stack[st-1], n
        stack[st] = i
        st++
        if 2*v <= mx {
            next[i], head[2*v] = head[2*v], i+1
        }
    }
    for t := 2; t <= mx; t++ {
        if p := pos[t-1]; p != 0 {
            j := p - 1
            uf[j], end[j] = j, j
            if j > 0 && nums[j-1] < t-1 {
                r := find(j - 1)
                uf[j], end[r] = r, j
            }
            if j+1 < n && nums[j+1] < t-1 {
                r := find(j)
                uf[j+1], end[r] = r, end[j+1]
            }
        }
        for p := head[t]; p != 0; {
            i := p - 1
            p = next[i]
            L, R := left[i], right[i]
            r := find(i)
            lo, hi := max(r, L+1), min(end[r], R-1)
            sum += int(i-L)*int(R-i) - int(i-lo+1)*int(hi-i+1)
            if v := nums[i]; (lo > L+1 || hi < R-1) && t+v <= mx {
                next[i], head[t+v] = head[t+v], i+1
            }
        }
        head[t] = 0
    }
    clear(pos[:mx+1])
    return int64(sum)
}

func main() {
    // Example 1:
    // Input: nums = [2,5,3]
    // Output: 8
    // Explanation:
    //  Subarray Values Maximum Value Minimum Value Extremum Ratio
    //  nums[0..0] [2] 2 2 2 / 2 = 1
    //  nums[0..1] [2, 5] 5 2 5 / 2 = 2
    //  nums[0..2] [2, 5, 3] 5 2 5 / 2 = 2
    //  nums[1..1] [5] 5 5 5 / 5 = 1
    //  nums[1..2] [5, 3] 5 3 5 / 3 = 1
    //  nums[2..2] [3] 3 3 3 / 3 = 1
    // The sum of the extremum ratios of all 6 subarrays is 1 + 2 + 2 + 1 + 1 + 1 = 8.
    fmt.Println(extremumRatioSum([]int{2,5,3})) // 8
    // Example 2:
    // Input: nums = [2,10]
    // Output: 7
    // Explanation:
    //  Subarray Values Maximum Value Minimum Value Extremum Ratio
    //  nums[0..0] [2] 2 2 2 / 2 = 1
    //  nums[0..1] [2, 10] 10 2 10 / 2 = 5
    //  nums[1..1] [10] 10 10 10 / 10 = 1
    // The sum of the extremum ratios of all 3 subarrays is 1 + 5 + 1 = 7.
    fmt.Println(extremumRatioSum([]int{2,10})) // 7
    // Example 3:
    // Input: nums = [1]
    // Output: 1
    // Explanation:
    // The only subarray is [1], whose extremum ratio is 1 / 1 = 1. 
    // Therefore, the answer is 1.
    fmt.Println(extremumRatioSum([]int{1})) // 1

    fmt.Println(extremumRatioSum([]int{1,2,3,4,5,6,7,8,9})) // 100
    fmt.Println(extremumRatioSum([]int{9,8,7,6,5,4,3,2,1})) // 100

    fmt.Println(extremumRatioSum1([]int{2,5,3})) // 8
    fmt.Println(extremumRatioSum1([]int{2,10})) // 7
    fmt.Println(extremumRatioSum1([]int{1})) // 1
    fmt.Println(extremumRatioSum1([]int{1,2,3,4,5,6,7,8,9})) // 100
    fmt.Println(extremumRatioSum1([]int{9,8,7,6,5,4,3,2,1})) // 100
}