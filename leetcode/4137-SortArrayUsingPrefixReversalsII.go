package main

// 4137. Sort Array Using Prefix Reversals II
// You are given an integer array nums of length n, where nums is a permutation of the integers in the range [0, n - 1].

// You are also given two integer arrays pre and cost of the same length.

// In one operation, choose an index i, reverse the prefix of nums of length pre[i], and pay cost[i]. 
// You may perform any number of operations.

// For example, reversing the first 3 elements of [3, 0, 2, 1] results in [2, 0, 3, 1].

// Return the minimum total cost required to sort the array in ascending order.
// If it is impossible to sort the array, return -1.

// Example 1:
// Input: nums = [3,2,0,1], pre = [2,3,4], cost = [2,3,7]
// Output: 9
// Explanation:
//     Reverse pre[2] = 4 elements with cost[2] = 7 to get nums = [1, 0, 2, 3].
//     Reverse pre[0] = 2 elements with cost[0] = 2 to get nums = [0, 1, 2, 3].
//     The total cost is 7 + 2 = 9.

// Example 2:
// Input: nums = [2,1,0], pre = [2,1], cost = [5,8]
// Output: -1
// Explanation:
// It is impossible to sort the array using the given prefix lengths, so the answer is -1.
// Example 3:
// Input: nums = [0,1,3,2], pre = [2,3,4], cost = [1,1,9]
// Output: 12
// Explanation:
//     Reverse pre[1] = 3 elements with cost[1] = 1 to get nums = [3, 1, 0, 2].
//     Reverse pre[2] = 4 elements with cost[2] = 9 to get nums = [2, 0, 1, 3].
//     Reverse pre[1] = 3 elements with cost[1] = 1 to get nums = [1, 0, 2, 3].
//     Reverse pre[0] = 2 elements with cost[0] = 1 to get nums = [0, 1, 2, 3].
//     The total cost is 1 + 9 + 1 + 1 = 12.

// Constraints:
//     1 <= n == nums.length <= 8
//     0 <= nums[i] <= n - 1
//     1 <= pre.length == cost.length <= n
//     1 <= pre[i] <= n
//     1 <= cost[i] <= 10^{5}
//     nums is a permutation of integers from 0 to n - 1.
//     pre consists of unique integers.

import "fmt"
// import "slices"
import "container/heap"
import "strings"
import "math/bits"

// type Pair struct {
//     d int
//     x string
// }
// type MinHeap []Pair

// func (h MinHeap) Len() int           { return len(h) }
// func (h MinHeap) Less(i, j int) bool { return h[i].d < h[j].d }
// func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
// func (h *MinHeap) Push(v any)        { *h = append(*h, v.(Pair)) }
// func (h *MinHeap) Pop() any          { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }

// // Wrong Answer 982 / 1000 testcases passed
// func sortArray(nums []int, pre []int, cost []int) int {
//     n := len(nums)
//     _start, _target := make([]byte, n), make([]byte, n)
//     for i, x := range nums {
//         _start[i], _target[i] = byte(x), byte(i)
//     }
//     start, target := string(_start), string(_target)
//     mp := map[string]int{start: 0}
//     h := &MinHeap{{0, start}}
//     for h.Len() > 0 {
//         curr := heap.Pop(h).(Pair)
//         d, x := curr.d, curr.x
//         if x == target {
//             return d
//         }
//         if d > mp[x] {
//             continue
//         }
//         for i, k := range pre {
//             t := []byte(x)
//             slices.Reverse(t[:k])
//             y := string(t)
//             newD := d + cost[i]
//             if oldD, ok := mp[y]; !ok || newD < oldD {
//                 mp[y] = newD
//                 h.Push(Pair{newD, y})
//             }
//         }
//     }
//     return -1
// }

type Item struct {
    cost int
    s    string
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int           { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool { return pq[i].cost < pq[j].cost }
func (pq PriorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }

func (pq *PriorityQueue) Push(x interface{}) {
    *pq = append(*pq, x.(*Item))
}

func (pq *PriorityQueue) Pop() interface{} {
    old := *pq
    n := len(old)
    item := old[n-1]
    *pq = old[:n-1]
    return item
}

func sortArray(nums []int, pre []int, cost []int) int {
    n := len(nums)
    var st strings.Builder
    for _, v := range nums {
        st.WriteString(string(byte('0' + v)))
    }
    start := st.String()
    var target strings.Builder
    for i := 0; i < n; i++ {
        target.WriteString(string(byte('0' + i)))
    }
    tgt := target.String()
    dist := make(map[string]int)
    pq := &PriorityQueue{}
    heap.Init(pq)
    dist[start] = 0
    heap.Push(pq, &Item{cost: 0, s: start})
    for pq.Len() > 0 {
        top := heap.Pop(pq).(*Item)
        d, curr := top.cost, top.s
        if curr == tgt {
            return d
        }
        if dist[curr] < d {
            continue
        }
        for idx, p := range pre {
            c := cost[idx]
            buf := []byte(curr)
            // reverse prefix length p
            for l, r := 0, p-1; l < r; l, r = l+1, r-1 {
                buf[l], buf[r] = buf[r], buf[l]
            }
            nxt := string(buf)
            nd := d + c
            old, ok := dist[nxt]
            if !ok || nd < old {
                dist[nxt] = nd
                heap.Push(pq, &Item{cost: nd, s: nxt})
            }
        }
    }
    return -1
}

var dist [40320]int // 8!
var gen int

func flip(s uint32, p int) uint32 {
    r := bits.ReverseBytes32(s)
    r = r>>4&0x0F0F0F0F | r&0x0F0F0F0F<<4
    sh := 32 - 4*p
    return r>>sh | s&^(^uint32(0)>>sh)
}

func rank(s uint32, n int) (r int) {
    var used uint
    for i := range n {
        x := s >> (4 * i) & 15
        r = r*(n-i) + int(x) - bits.OnesCount(used&(1<<x-1))
        used |= 1 << x
    }
    return
}

func sortArray1(nums []int, pre []int, cost []int) int {
    gen += 1 << 33
    var s uint32
    for i, v := range nums {
        s |= uint32(v) << (4 * i)
    }
    goal := uint32(0x76543210) & (^uint32(0) >> (32 - 4*len(nums)))
    n := len(nums)
    dist[rank(s, n)] = gen
    h := []uint64{uint64(s)}
    for len(h) > 0 {
        top, v := h[0], h[len(h)-1]
        h = h[:len(h)-1]
        i := 0
        for c := 1; c < len(h); c = 2*i + 1 {
            if c+1 < len(h) && h[c+1] < h[c] {
                c++
            }
            if v <= h[c] {
                break
            }
            h[i], i = h[c], c
        }
        if len(h) > 0 {
            h[i] = v
        }
        d, u := int(top>>32), uint32(top)
        if u == goal {
            return d
        }
        if d > dist[rank(u, n)]-gen {
            continue
        }
        for k, p := range pre {
            w, nd := flip(u, p), d+cost[k]
            r := rank(w, n)
            if uint(dist[r]-gen) <= uint(nd) {
                continue
            }
            dist[r] = gen + nd
            e := uint64(nd)<<32 | uint64(w)
            j := len(h)
            h = append(h, e)
            for j > 0 && h[(j-1)/2] > e {
                h[j], j = h[(j-1)/2], (j-1)/2
            }
            h[j] = e
        }
    }
    return -1
}

func main() {
    // Example 1:
    // Input: nums = [3,2,0,1], pre = [2,3,4], cost = [2,3,7]
    // Output: 9
    // Explanation:
    //     Reverse pre[2] = 4 elements with cost[2] = 7 to get nums = [1, 0, 2, 3].
    //     Reverse pre[0] = 2 elements with cost[0] = 2 to get nums = [0, 1, 2, 3].
    //     The total cost is 7 + 2 = 9.
    fmt.Println(sortArray([]int{3,2,0,1}, []int{2,3,4}, []int{2,3,7})) // 9
    // Example 2:
    // Input: nums = [2,1,0], pre = [2,1], cost = [5,8]
    // Output: -1
    // Explanation:
    // It is impossible to sort the array using the given prefix lengths, so the answer is -1.
    // Example 3:
    // Input: nums = [0,1,3,2], pre = [2,3,4], cost = [1,1,9]
    // Output: 12
    // Explanation:
    //     Reverse pre[1] = 3 elements with cost[1] = 1 to get nums = [3, 1, 0, 2].
    //     Reverse pre[2] = 4 elements with cost[2] = 9 to get nums = [2, 0, 1, 3].
    //     Reverse pre[1] = 3 elements with cost[1] = 1 to get nums = [1, 0, 2, 3].
    //     Reverse pre[0] = 2 elements with cost[0] = 1 to get nums = [0, 1, 2, 3].
    //     The total cost is 1 + 9 + 1 + 1 = 12.
    fmt.Println(sortArray([]int{0,1,3,2}, []int{2,3,4}, []int{1,1,9})) // 12

    fmt.Println(sortArray([]int{0,2,1}, []int{3,1,2}, []int{69852,17760,22670})) // 115192
    fmt.Println(sortArray([]int{1,2,3,4,5,6,7,8}, []int{2,3,4}, []int{2,3,7})) // -1
    fmt.Println(sortArray([]int{9,8,7,6,5,4,3,2}, []int{2,3,4}, []int{2,3,7})) // -1


    fmt.Println(sortArray1([]int{3,2,0,1}, []int{2,3,4}, []int{2,3,7})) // 9
    fmt.Println(sortArray1([]int{0,1,3,2}, []int{2,3,4}, []int{1,1,9})) // 12
    fmt.Println(sortArray1([]int{0,2,1}, []int{3,1,2}, []int{69852,17760,22670})) // 115192
    fmt.Println(sortArray1([]int{1,2,3,4,5,6,7,8}, []int{2,3,4}, []int{2,3,7})) // -1
    fmt.Println(sortArray1([]int{9,8,7,6,5,4,3,2}, []int{2,3,4}, []int{2,3,7})) // -1
}