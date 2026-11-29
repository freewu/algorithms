package main

// 4128. Weighted Range Sum Queries
// You are given an integer array nums of length n and a 2D integer array queries.

// Process the queries in order:
//     1. [1, idx_{i}, val_{i}]: Set nums[idx_{i}] to val_{i}.
//     2. [2, l_{i}, r_{i}]: Calculate the weighted sum of the subarray from l_{i} to r_{i} (inclusive):
//         2.1 nums[l_{i}] + 2 * nums[l_{i} + 1] + ... + (r_{i} - l_{i} + 1) * nums[r_{i}].

// Return an integer array containing the results of all type 2 queries in order.

// Example 1:
// Input: nums = [1,2,3,4,5], queries = [[2,0,2],[1,2,6],[2,1,3],[2,3,4]]
// Output: [14,26,14]
// Explanation:
//  i | queries[i] | Action               | nums            | Result
//  0 | [2, 0, 2]  | 1*1 + 2*2 + 3*3 = 14 | [1, 2, 3, 4, 5] | 14
//  1 | [1, 2, 6]  | Update nums[2] = 6   | [1, 2, 6, 4, 5] | -
//  2 | [2, 1, 3]  | 1*2 + 2*6 + 3*4 = 26 | [1, 2, 6, 4, 5] | 26
//  3 | [2, 3, 4]  | 1*4 + 2*5 = 14       | [1, 2, 6, 4, 5] | 14
// Thus, answer = [14, 26, 14].

// Example 2:
// Input: nums = [10,20], queries = [[1,0,5],[1,1,15]]
// Output: []
// Explanation:
//  i | queries[i] | Action               | nums            | Result
//  0 | [1, 0, 5]  | Update nums[0] = 5   | [5, 20]         | -
//  1 | [1, 1, 15] | Update nums[1] = 15  | [5, 15]         | -
// Thus, answer = [].

// Example 3:
// Input: nums = [2,3,3,6], queries = [[2,0,3],[2,3,3],[1,3,4],[2,0,3],[2,1,3]]
// Output: [41,6,33,21]
// Explanation:
//  i | queries[i] | Action                     | nums             | Result
//  0 | [2, 0, 3]  | 1*2 + 2*3 + 3*3 + 4*6 = 41 | [2, 3, 3, 6]     | 41
//  1 | [2, 3, 3]  | 1*6 = 6                    | [2, 3, 3, 6]     | 6
//  2 | [1, 3, 4]  | Update nums[3] = 4         | [2, 3, 3, 4]     | -
//  3 | [2, 0, 3]  | 1*2 + 2*3 + 3*3 + 4*4 = 33 | [2, 3, 3, 4]     | 33
//  4 | [2, 1, 3]  | 1*3 + 2*3 + 3*4 = 21       | [2, 3, 3, 4]     | 21
// Thus, answer = [41, 6, 33, 21].

// Constraints:
//     1 <= n == nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{5}
//     1 <= queries.length <= 10^{5}
//     queries[i] = [1, idx_{i}, val_{i}] or queries[i] = [2, l_{i}, r_{i}]
//     0 <= idx_{i} <= n - 1
//     1 <= val_{i} <= 10^{5}
//     0 <= l_{i} <= r_{i} <= n - 1

import "fmt"
import "slices"

type Fenwick [][2]int

func (t Fenwick) update(i, v int) {
    iv := i * v
    for ; i < len(t); i += i & -i {
        t[i][0] += v
        t[i][1] += iv
    }
}

func (t Fenwick) pre(i int) (res [2]int) {
    for ; i > 0; i &= i - 1 {
        res[0] += t[i][0]
        res[1] += t[i][1]
    }
    return
}

func rangeWeightedSum(nums []int, queries [][]int) []int64 {
    res, t := make([]int64, 0), make(Fenwick, len(nums) + 1)
    for i, x := range nums {
        t.update(i+1, x)
    }
    for _, q := range queries {
        if q[0] == 1 {
            i, v := q[1], q[2]
            t.update(i+1, v-nums[i])
            nums[i] = v
        } else {
            l, r := q[1], q[2]
            sl := t.pre(l)
            sr := t.pre(r + 1)
            res = append(res, int64(sr[1]-sl[1]-l*(sr[0]-sl[0])))
        }
    }
    return res
}

var bit [100_001][2]int

func rangeWeightedSum1(nums []int, queries [][]int) []int64 {
    n := len(nums)
    clear(bit[:n+1])
    for i := 1; i <= n; i++ {
        v := nums[i-1]
        bit[i][0] += v
        bit[i][1] += i * v
        if p := i + i&-i; p <= n {
            bit[p][0] += bit[i][0]
            bit[p][1] += bit[i][1]
        }
    }
    res := make([]int64, 0, len(queries))
    for i, q := range queries {
        if q[0] == 1 {
            idx, val := q[1], q[2]
            d := val - nums[idx]
            nums[idx] = val
            dw := (idx + 1) * d
            for i := idx + 1; i <= n; i += i & -i {
                bit[i][0] += d
                bit[i][1] += dw
            }
            continue
        }
        if i > 0 && slices.Equal(q, queries[i-1]) {
            res = append(res, res[len(res)-1])
            continue
        }
        l := q[1]
        sum, weight := 0, 0
        a, b := q[2]+1, l
        for ; a > b; a &= a - 1 {
            sum += bit[a][0]
            weight += bit[a][1]
        }
        for ; b > a; b &= b - 1 {
            sum -= bit[b][0]
            weight -= bit[b][1]
        }
        res = append(res, int64(weight - l * sum))
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [1,2,3,4,5], queries = [[2,0,2],[1,2,6],[2,1,3],[2,3,4]]
    // Output: [14,26,14]
    // Explanation:
    //  i queries[i] Action nums Result
    //  0 [2, 0, 2] 1*1 + 2*2 + 3*3 = 14 [1, 2, 3, 4, 5] 14
    //  1 [1, 2, 6] Update nums[2] = 6 [1, 2, 6, 4, 5] -
    //  2 [2, 1, 3] 1*2 + 2*6 + 3*4 = 26 [1, 2, 6, 4, 5] 26
    //  3 [2, 3, 4] 1*4 + 2*5 = 14 [1, 2, 6, 4, 5] 14
    // Thus, answer = [14, 26, 14].
    fmt.Println(rangeWeightedSum([]int{1,2,3,4,5}, [][]int{{2,0,2},{1,2,6},{2,1,3},{2,3,4}})) // [14,26,14]
    // Example 2:
    // Input: nums = [10,20], queries = [[1,0,5],[1,1,15]]
    // Output: []
    // Explanation:
    //  i queries[i] Action nums Result
    //  0 [1, 0, 5] Update nums[0] = 5 [5, 20] -
    //  1 [1, 1, 15] Update nums[1] = 15 [5, 15] -
    // Thus, answer = [].
    fmt.Println(rangeWeightedSum([]int{10,20}, [][]int{{1,0,5},{1,1,15}})) // []
    // Example 3:
    // Input: nums = [2,3,3,6], queries = [[2,0,3],[2,3,3],[1,3,4],[2,0,3],[2,1,3]]
    // Output: [41,6,33,21]
    // Explanation:
    //  i queries[i] Action nums Result
    //  0 [2, 0, 3] 1*2 + 2*3 + 3*3 + 4*6 = 41 [2, 3, 3, 6] 41
    //  1 [2, 3, 3] 1*6 = 6 [2, 3, 3, 6] 6
    //  2 [1, 3, 4] Update nums[3] = 4 [2, 3, 3, 4] -
    //  3 [2, 0, 3] 1*2 + 2*3 + 3*3 + 4*4 = 33 [2, 3, 3, 4] 33
    //  4 [2, 1, 3] 1*3 + 2*3 + 3*4 = 21 [2, 3, 3, 4] 21
    // Thus, answer = [41, 6, 33, 21].
    fmt.Println(rangeWeightedSum([]int{2,3,3,6}, [][]int{{2,0,3},{2,3,3},{1,3,4},{2,0,3},{2,1,3}})) // [41,6,33,21]

    fmt.Println(rangeWeightedSum([]int{1,2,3,4,5,6,7,8,9}, [][]int{{2,0,2},{1,2,6},{2,1,3},{2,3,4}})) // [14 26 14]
    fmt.Println(rangeWeightedSum([]int{9,8,7,6,5,4,3,2,1}, [][]int{{2,0,2},{1,2,6},{2,1,3},{2,3,4}})) // [46 38 16]

    fmt.Println(rangeWeightedSum1([]int{1,2,3,4,5}, [][]int{{2,0,2},{1,2,6},{2,1,3},{2,3,4}})) // [14,26,14]
    fmt.Println(rangeWeightedSum1([]int{10,20}, [][]int{{1,0,5},{1,1,15}})) // []
    fmt.Println(rangeWeightedSum1([]int{2,3,3,6}, [][]int{{2,0,3},{2,3,3},{1,3,4},{2,0,3},{2,1,3}})) // [41,6,33,21]
    fmt.Println(rangeWeightedSum1([]int{1,2,3,4,5,6,7,8,9}, [][]int{{2,0,2},{1,2,6},{2,1,3},{2,3,4}})) // [14 26 14]
    fmt.Println(rangeWeightedSum1([]int{9,8,7,6,5,4,3,2,1}, [][]int{{2,0,2},{1,2,6},{2,1,3},{2,3,4}})) // [46 38 16]
}