package main

// 4156. Number of Subarrays With Bitwise AND Equal to GCD II
// You are given an integer array nums and a 2D integer array queries, where queries[i] = [l_{i}, r_{i}].

// For each query i, find the number of subarrays a contained entirely within the inclusive range nums[l_{i}..r_{i}] in which the bitwise AND of all elements in a equals gcd(a).

// Return an array ans where ans[i] is the answer to the i^{th} query.

// A subarray is a contiguous non-empty sequence of elements within an array. 
// Two subarrays are different if they start or end at different indices.

// The term gcd(a) denotes the greatest common divisor of all elements in the array a.

// Example 1:
// Input: nums = [2,6,3], queries = [[0,2],[1,2],[0,1]]
// Output: [4,2,3]
// Explanation:
// The subarrays of nums whose bitwise AND equals their GCD are [2], [6], [3], and [2, 6].
//     For queries[0] = [0, 2], all four subarrays lie within the range, so the count is 4.
//     For queries[1] = [1, 2], the valid subarrays are [6] and [3], so the count is 2.
//     For queries[2] = [0, 1], the valid subarrays are [2], [6], and [2, 6], so the count is 3.
// Therefore, ans = [4, 2, 3].

// Example 2:
// Input: nums = [1,3,7], queries = [[0,2],[1,2]]
// Output: [5,2]
// Explanation:
// The subarrays of nums whose bitwise AND equals their GCD are [1], [3], [7], [1, 3], and [1, 3, 7].
//     For queries[0] = [0, 2], all five subarrays lie within the range, so the count is 5.
//     For queries[1] = [1, 2], the valid subarrays are [3] and [7], so the count is 2.
// Therefore, ans = [5, 2].

// Example 3:
// Input: nums = [4,4,4], queries = [[0,2],[1,1],[1,2]]
// Output: [6,1,3]
// Explanation:
// Since all elements are equal, every subarray has bitwise AND and GCD equal to 4.
// The three query ranges contain 6, 1, and 3 non-empty subarrays, respectively. Therefore, ans = [6, 1, 3].

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{9}
//     1 <= queries.length <= 10^{5}
//     queries[i] = [l_{i}, r_{i}]
//     0 <= l_{i} <= r_{i} < nums.length

import "fmt"
import "slices"

// 支持区间加、区间求和
type Fenwick [][2]int

func newFenwickTree(n int) Fenwick {
    return make(Fenwick, n+1)
}

func (t Fenwick) _add(i, val int) {
    for iv := i * val; i < len(t); i += i & -i {
        t[i][0] += val
        t[i][1] += iv
    }
}

// a[l] 到 a[r] 都增加 val
// 1<=l<=r<=n
func (t Fenwick) add(l, r, val int) {
    t._add(l, val)
    t._add(r+1, -val)
}

// 求前缀和 a[1] + ... + a[i]
// 1<=i<=n
func (t Fenwick) pre(i0 int) int {
    s0, s1 := 0, 0
    for i := i0; i > 0; i &= i - 1 {
        s0 += t[i][0]
        s1 += t[i][1]
    }
    return (i0 + 1) * s0 - s1
}

// 求区间和 a[l] + ... + a[r]
// 1<=l<=r<=n
func (t Fenwick) query(l, r int) int {
    return t.pre(r) - t.pre(l-1)
}

func countSubarrays(nums []int, queries [][]int) []int64 {
    n := len(nums)
    // 离线：把询问按照右端点分组
    type Pair struct{ l, qid int }
    groups := make([][]Pair, n)
    for i, q := range queries {
        l, r := q[0], q[1]
        groups[r] = append(groups[r], Pair{l, i})   
    }
    gcd := func (x, y int) int { for y != 0 { x, y = y, x % y; }; return x; }
    type Tuple struct{ and, gcd, left int } // 子数组与值，子数组 GCD，最小左端点
    data := []Tuple{}
    f := newFenwickTree(n)
    res := make([]int64, len(queries))
    for i, x := range nums {
        // 计算右端点为 i 的子数组与值和 GCD
        for j := range data {
            data[j].and &= x
            data[j].gcd = gcd(data[j].gcd, x)
        }
        // x 单独一个数作为子数组
        data = append(data, Tuple{x, x, i})
        // 原地去重（相同与值和 GCD 只保留最左边的）
        data = slices.CompactFunc(data, func(p, q Tuple) bool {
            return p.and == q.and && p.gcd == q.gcd
        })
        for k, t := range data {
            // 对于左端点在 [t.left, right]，右端点为 i 的子数组，与值都是 t.and，GCD 都是 t.gcd
            if t.and == t.gcd {
                right := i
                if k < len(data)-1 {
                    right = data[k+1].left - 1
                }
                f.add(t.left+1, right+1, 1) // 树状数组的下标从 1 开始
            }
        }
        for _, q := range groups[i] {
            res[q.qid] = int64(f.query(q.l+1, i+1)) // 树状数组的下标从 1 开始
        }
    }
    return res
}

type Segment struct{ and, gcd, l int }

var st [32]Segment
var bit [100_001][2]int
var head, next [100_000]uint32

func countSubarrays1(nums []int, queries [][]int) []int64 {
    n := len(nums)
    res := make([]int64, len(queries))
    clear(head[:n])
    clear(bit[:n+1])
    for i, q := range queries {
        next[i] = head[q[1]]
        head[q[1]] = uint32(i + 1)
    }
    update := func(i, v int) {
        for k := i + 1; k <= n; k += k & -k {
            bit[k][0] += v
            bit[k][1] += v * i
        }
    }
    total, c := 0, 0
    add := func(from, end int) {
        update(from, 1)
        update(end, -1)
        total += end - from
    }
    for r, x := range nums {
        st[c] = Segment{x, x, r}
        m, from := 0, -1
        for _, s := range st[:c+1] {
            s.and &= x
            if s.and == 0 {
                continue
            }
            for b := x; b != 0; {
                s.gcd, b = b, s.gcd%b
            }
            if s.and != s.gcd {
                if from >= 0 {
                    add(from, s.l)
                    from = -1
                }
            } else if from < 0 {
                from = s.l
            }
            if m == 0 || st[m-1].and != s.and || st[m-1].gcd != s.gcd {
                st[m] = s
                m++
            }
        }
        c = m
        if from >= 0 {
            add(from, r+1)
        }
        for j := head[r]; j > 0; j = next[j-1] {
            L := queries[j-1][0]
            a, b := 0, 0
            for k := L; k > 0; k &= k - 1 {
                a += bit[k][0]
                b += bit[k][1]
            }
            res[j-1] = int64(total - (a*L - b))
        }
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [2,6,3], queries = [[0,2],[1,2],[0,1]]
    // Output: [4,2,3]
    // Explanation:
    // The subarrays of nums whose bitwise AND equals their GCD are [2], [6], [3], and [2, 6].
    //     For queries[0] = [0, 2], all four subarrays lie within the range, so the count is 4.
    //     For queries[1] = [1, 2], the valid subarrays are [6] and [3], so the count is 2.
    //     For queries[2] = [0, 1], the valid subarrays are [2], [6], and [2, 6], so the count is 3.
    // Therefore, ans = [4, 2, 3].
    fmt.Println(countSubarrays([]int{2,6,3}, [][]int{{0,2},{1,2},{0,1}})) // [4,2,3]
    // Example 2:
    // Input: nums = [1,3,7], queries = [[0,2],[1,2]]
    // Output: [5,2]
    // Explanation:
    // The subarrays of nums whose bitwise AND equals their GCD are [1], [3], [7], [1, 3], and [1, 3, 7].
    //     For queries[0] = [0, 2], all five subarrays lie within the range, so the count is 5.
    //     For queries[1] = [1, 2], the valid subarrays are [3] and [7], so the count is 2.
    // Therefore, ans = [5, 2].
    fmt.Println(countSubarrays([]int{1,3,7}, [][]int{{0,2},{1,2}})) // [5,2]
    // Example 3:
    // Input: nums = [4,4,4], queries = [[0,2],[1,1],[1,2]]
    // Output: [6,1,3]
    // Explanation:
    // Since all elements are equal, every subarray has bitwise AND and GCD equal to 4.
    // The three query ranges contain 6, 1, and 3 non-empty subarrays, respectively. Therefore, ans = [6, 1, 3].
    fmt.Println(countSubarrays([]int{4,4,4}, [][]int{{0,2},{1,1},{1,2}})) // [6,1,3]

    fmt.Println(countSubarrays([]int{1,2,3,4,5,6,7,8,9}, [][]int{{0,2},{1,2},{0,1}})) // [3 2 2]
    fmt.Println(countSubarrays([]int{9,8,7,6,5,4,3,2,1}, [][]int{{0,2},{1,2},{0,1}})) // [3 2 2]

    fmt.Println(countSubarrays1([]int{2,6,3}, [][]int{{0,2},{1,2},{0,1}})) // [4,2,3]
    fmt.Println(countSubarrays1([]int{1,3,7}, [][]int{{0,2},{1,2}})) // [5,2]
    fmt.Println(countSubarrays1([]int{4,4,4}, [][]int{{0,2},{1,1},{1,2}})) // [6,1,3]
    fmt.Println(countSubarrays1([]int{1,2,3,4,5,6,7,8,9}, [][]int{{0,2},{1,2},{0,1}})) // [3 2 2]
    fmt.Println(countSubarrays1([]int{9,8,7,6,5,4,3,2,1}, [][]int{{0,2},{1,2},{0,1}})) // [3 2 2]
}