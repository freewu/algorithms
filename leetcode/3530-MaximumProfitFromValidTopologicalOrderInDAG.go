package main

// 3530. Maximum Profit from Valid Topological Order in DAG
// You are given a Directed Acyclic Graph (DAG) with n nodes labeled from 0 to n - 1, 
// represented by a 2D array edges, where edges[i] = [ui, vi] indicates a directed edge from node ui to vi. 
// Each node has an associated score given in an array score, where score[i] represents the score of node i.

// You must process the nodes in a valid topological order. 
// Each node is assigned a 1-based position in the processing order.

// The profit is calculated by summing up the product of each node's score and its position in the ordering.

// Return the maximum possible profit achievable with an optimal topological order.

// A topological order of a DAG is a linear ordering of its nodes such that for every directed edge u → v, node u comes before v in the ordering.

// Example 1:
// Input: n = 2, edges = [[0,1]], score = [2,3]
// Output: 8
// Explanation:
// <img src="https://assets.leetcode.com/uploads/2025/03/10/screenshot-2025-03-11-at-021131.png" />
// Node 1 depends on node 0, so a valid order is [0, 1].
// Node	Processing Order	Score	Multiplier	Profit Calculation
// 0	1st	2	1	2 × 1 = 2
// 1	2nd	3	2	3 × 2 = 6
// The maximum total profit achievable over all valid topological orders is 2 + 6 = 8.

// Example 2:
// Input: n = 3, edges = [[0,1],[0,2]], score = [1,6,3]
// Output: 25
// Explanation:
// <img src="https://assets.leetcode.com/uploads/2025/03/10/screenshot-2025-03-11-at-023558.png" />
// Nodes 1 and 2 depend on node 0, so the most optimal valid order is [0, 2, 1].
// Node	Processing Order	Score	Multiplier	Profit Calculation
// 0	1st	1	1	1 × 1 = 1
// 2	2nd	3	2	3 × 2 = 6
// 1	3rd	6	3	6 × 3 = 18
// The maximum total profit achievable over all valid topological orders is 1 + 6 + 18 = 25.

// Constraints:
//     1 <= n == score.length <= 22
//     1 <= score[i] <= 10^5
//     0 <= edges.length <= n * (n - 1) / 2
//     edges[i] == [ui, vi] denotes a directed edge from ui to vi.
//     0 <= ui, vi < n
//     ui != vi
//     The input graph is guaranteed to be a DAG.
//     There are no duplicate edges.

import "fmt"
import "math/bits"
import "slices"

func maxProfit(n int, edges [][]int, score []int) int {
    prefix := make([]int, n)
    for _, e := range edges {
        u, v := e[0], e[1]
        prefix[v] |= 1 << u
    }
    m, inf := 1 << n, 1 << 31
    dp := make([]int, m)
    for i := range dp {
        dp[i] = -inf
    }
    dp[0] = 0
    for mask := 0; mask < m; mask++ {
        if dp[mask] == -inf {  continue }
        pos := bits.OnesCount(uint(mask)) + 1
        for v := 0; v < n; v++ {
            if (mask & (1 << v)) != 0 { continue }
            if (mask & prefix[v]) == prefix[v] {
                nm := mask | (1 << v)
                val := dp[mask] + int(score[v] * pos)
                if val > dp[nm] {
                    dp[nm] = val
                }
            }
        }
    }
    return int(dp[m - 1])
}

func maxProfit1(n int, edges [][]int, score []int) int {
    size := 1 << n
    dp := make([]int, size)
    for i := 0; i < size; i++ {
        dp[i] = -1
    }
    bit := make([]int, n)
    for _, e := range edges {
        bit[e[1]] |= 1 << e[0]
    }
    dp[size - 1] = 0
    var dfs func(arr []int, mask int, n int) int
    dfs = func(arr []int, mask int, n int) int {
        if dp[mask] != -1 { return dp[mask] }
        ord := bits.OnesCount(uint(mask)) + 1
        res := 0
        for u := 0; u < n; u++ {
            if (mask >> u) & 1 == 1    { continue }
            if mask & bit[u] != bit[u] { continue }
            candidate := ord * arr[u] + dfs(arr, mask | (1 << u), n)
            if candidate > res {
                res = candidate
            }
        }
        dp[mask] = res
        return res
    }
    return dfs(score, 0, n)
}

const MX = 22

type State struct{ mask, avail uint32 }

var dp [1 << MX]uint32
var queue [1 << 10]State

func maxProfit2(n int, edges [][]int, score []int) int {
    var p, id [MX]int
    var s [MX]uint32
    var anc, des, need, succ, cover [MX]uint32
    // relabel by ascending score
    for i := range n {
        p[i] = i
    }
    slices.SortFunc(p[:n], func(a, b int) int { 
        return score[a] - score[b] 
    })
    for i, u := range p[:n] {
        id[u], s[i] = i, uint32(score[u])
    }
    // transitive closure
    for _, e := range edges {
        anc[id[e[1]]] |= 1 << id[e[0]]
    }
    for k := range n {
        for v := range n {
            if anc[v]>>k&1 != 0 {
                anc[v] |= anc[k]
            }
        }
    }
    for v := range n {
        for m := anc[v]; m != 0; m &= m - 1 {
            des[bits.TrailingZeros32(m)] |= 1 << v
        }
    }
    // dominance: force i before j (tests use the original closure only)
    for j := range n {
        need[j] = anc[j]
        for i := range j {
            if anc[i]&^anc[j] == 0 && des[j]&^des[i] == 0 {
                need[j] |= 1 << i
            }
        }
    }
    // successors, then transitive reduction
    var start uint32
    for v := range n {
        if need[v] == 0 {
            start |= 1 << v
        }
        for m := need[v]; m != 0; m &= m - 1 {
            succ[bits.TrailingZeros32(m)] |= 1 << v
        }
    }
    for v := range n {
        cover[v] = succ[v]
        for m := succ[v]; m != 0; m &= m - 1 {
            cover[v] &^= succ[bits.TrailingZeros32(m)]
        }
    }
    queue[0] = State{0, start}
    tail := 1
    for head := 0; head < tail; head++ {
        curr := queue[head]
        pos := uint32(bits.OnesCount32(curr.mask) + 1)
        base := dp[curr.mask]
        for a := curr.avail; a != 0; a &= a - 1 {
            v := bits.TrailingZeros32(a)
            next := curr.mask | 1<<v
            val := base + s[v]*pos
            if dp[next] == 0 {
                av := curr.avail &^ (1 << v)
                for m := cover[v]; m != 0; m &= m - 1 {
                    w := bits.TrailingZeros32(m)
                    if need[w]&^next == 0 {
                        av |= 1 << w
                    }
                }
                queue[tail] = State{next, av}
                tail++
            }
            dp[next] = max(dp[next], val)
        }
    }
    res := int(dp[1<<n-1])
    for _, st := range queue[:tail] {
        dp[st.mask] = 0
    }
    return res
}

func main() {
    // Example 1:
    // Input: n = 2, edges = [[0,1]], score = [2,3]
    // Output: 8
    // Explanation:
    // <img src="https://assets.leetcode.com/uploads/2025/03/10/screenshot-2025-03-11-at-021131.png" />
    // Node 1 depends on node 0, so a valid order is [0, 1].
    // Node	Processing Order	Score	Multiplier	Profit Calculation
    // 0	1st	2	1	2 × 1 = 2
    // 1	2nd	3	2	3 × 2 = 6
    // The maximum total profit achievable over all valid topological orders is 2 + 6 = 8.
    fmt.Println(maxProfit(2, [][]int{{0,1}}, []int{2,3})) // 8
    // Example 2:
    // Input: n = 3, edges = [[0,1],[0,2]], score = [1,6,3]
    // Output: 25
    // Explanation:
    // <img src="https://assets.leetcode.com/uploads/2025/03/10/screenshot-2025-03-11-at-023558.png" />
    // Nodes 1 and 2 depend on node 0, so the most optimal valid order is [0, 2, 1].
    // Node	Processing Order	Score	Multiplier	Profit Calculation
    // 0	1st	1	1	1 × 1 = 1
    // 2	2nd	3	2	3 × 2 = 6
    // 1	3rd	6	3	6 × 3 = 18
    // The maximum total profit achievable over all valid topological orders is 1 + 6 + 18 = 25.
    fmt.Println(maxProfit(3, [][]int{{0,1},{0,2}}, []int{1,6,3})) // 25

    fmt.Println(maxProfit1(2, [][]int{{0,1}}, []int{2,3})) // 8
    fmt.Println(maxProfit1(3, [][]int{{0,1},{0,2}}, []int{1,6,3})) // 25

    fmt.Println(maxProfit2(2, [][]int{{0,1}}, []int{2,3})) // 8
    fmt.Println(maxProfit2(3, [][]int{{0,1},{0,2}}, []int{1,6,3})) // 25
}