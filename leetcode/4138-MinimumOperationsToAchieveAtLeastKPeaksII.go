package main

// 4138. Minimum Operations to Achieve at Least K Peaks II
// You are given a circular integer array nums of length n and an integer k.

// An index i is a peak if its value is strictly greater than its neighbors:
//     1. The previous neighbor of i is nums[i - 1] if i > 0, otherwise nums[n - 1].
//     2. The next neighbor of i is nums[i + 1] if i < n - 1, otherwise nums[0].

// You are allowed to perform the following operation any number of times:
//     1. Choose any index i and increase or decrease nums[i] by 1.

// Return an integer denoting the minimum number of operations required to make the array contain at least k peaks. 
// If it is impossible, return -1.

// Example 1:
// Input: nums = [1,6,9,6,2], k = 2
// Output: 4
// Explanation:
//     To achieve at least k = 2 peaks, we can decrease nums[2] = 9 to 5.
//     After these operations, nums[1] = 6 is strictly greater than its neighbors nums[0] = 1 and nums[2] = 5.
//     Also, nums[3] = 6 is strictly greater than its neighbors nums[4] = 2 and nums[2] = 5.
//     Therefore, the minimum number of operations required is 4.

// Example 2:
// Input: nums = [2,1,2], k = 1
// Output: 1
// Explanation:
//     To achieve at least k = 1 peak, we can increase nums[2] = 2 to 3.
//     After this operation, nums[2] = 3 is strictly greater than its neighbors nums[0] = 2 and nums[1] = 1.
//     Therefore, the minimum number of operations required is 1.

// Example 3:
// Input: nums = [3,7,3], k = 2
// Output: -1
// Explanation:
// It is impossible to have at least k = 2 peaks in this array. Therefore, return -1.

// Constraints:
//     2 <= n == nums.length <= 100
//     -10^{5} <= nums[i] <= 10^{5}
//     0 <= k <= n​​​​​​​

import "fmt"
import  "math"

const (
	CAND  = 7
	OPT   = CAND + 1
	STATES = 1 + 2*CAND
	INF   = math.MaxInt64 / 4
)

func minOperations(nums []int, k int) int {
	n := len(nums)
	if k == 0 {
		return 0
	}
	if k > n/2 {
		return -1
	}
	a := make([]int64, n)
	for i, v := range nums {
		a[i] = int64(v)
	}
	// n == 2 分支
	if n == 2 {
		up := a[1] + 1 - a[0]
		if up < 0 {
			up = 0
		}
		down := a[0] + 1 - a[1]
		if down < 0 {
			down = 0
		}
		if up < down {
			return int(up)
		}
		return int(down)
	}
	// n == 3 分支
	if n == 3 {
		best := int64(math.MaxInt64)
		for i := 0; i < 3; i++ {
			bl := a[(i+2)%3] + 1
			br := a[(i+1)%3] + 1
			for _, t := range []int64{a[i], bl, br} {
				c := abs64(t-a[i]) + max64(bl-t, 0) + max64(br-t, 0)
				if c < best {
					best = c
				}
			}
		}
		return int(best)
	}
	// 构造候选 cand
	cand := make([]int64, n*CAND)
	at := func(d int) int64 {
		idx := (d%n + n) % n
		return a[idx]
	}
	for i := 0; i < n; i++ {
		b := i * CAND
		cand[b+0] = a[i]
		cand[b+1] = at(i - 1) + 1
		cand[b+2] = at(i + 1) + 1
		cand[b+3] = at(i - 2)
		cand[b+4] = at(i - 3) + 1
		cand[b+5] = at(i + 2)
		cand[b+6] = at(i + 3) + 1
	}
	// pc: pc[i*OPT + o] o>0 是选中 o 的单点代价，o=0 无代价
	pc := make([]int64, n*OPT)
	for i := 0; i < n; i++ {
		for o := 1; o < OPT; o++ {
			pc[i*OPT+o] = abs64(cand[i*CAND+(o-1)] - a[i])
		}
	}
	val := func(i, o int) *int64 {
		if o == 0 {
			return nil
		}
		v := cand[i*CAND+(o-1)]
		return &v
	}
	vcost := func(b int64, l, r *int64) int64 {
		var m int64
		hasL := l != nil
		hasR := r != nil
		switch {
		case hasL && hasR:
			m = *l
			if *r < m {
				m = *r
			}
		case hasL:
			m = *l
		case hasR:
			m = *r
		default:
			return 0
		}
		return max64(b-m+1, 0)
	}
	sid := func(prev, prev2 int) int {
		if prev == 0 {
			return prev2
		}
		return CAND + prev
	}
	w := k + 1
	dp := make([]int64, STATES*w)
	nd := make([]int64, STATES*w)
	vc := make([]int64, OPT*OPT)
	ans := int64(INF)
	for optN := 0; optN < OPT; optN++ {
		for opt0 := 0; opt0 < OPT; opt0++ {
			if optN > 0 && opt0 > 0 {
				continue
			}
			base := pc[(n-1)*OPT+optN] + pc[0*OPT+opt0]
			fill(dp, INF)
			for opt1 := 0; opt1 < OPT; opt1++ {
				if opt1 > 0 && opt0 > 0 {
					continue
				}
				cnt := boolToInt(optN > 0) + boolToInt(opt0 > 0) + boolToInt(opt1 > 0)
				if cnt > k {
					cnt = k
				}
				var v0 int64
				if opt0 == 0 {
					v0 = vcost(a[0], val(n-1, optN), val(1, opt1))
				}
				c := base + pc[1*OPT+opt1] + v0
				idx := sid(opt1, opt0)*w + cnt
				if c < dp[idx] {
					dp[idx] = c
				}
			}
			for i := 2; i <= n-2; i++ {
				// precompute vc[p2 * OPT + o]
				for p2 := 0; p2 < OPT; p2++ {
					l := val(i-2, p2)
					for o := 0; o < OPT; o++ {
						vc[p2*OPT+o] = vcost(a[i-1], l, val(i, o))
					}
				}
				fill(nd, INF)

				hi := (i + 2) / 2
				if hi > k {
					hi = k
				}
				lo := k - ((n - i) / 2)
				if lo < 0 {
					lo = 0
				}
				up := hi
				if up > k-1 {
					up = k - 1
				}

				for s := 0; s < OPT; s++ {
					src := s * w
					for o := 0; o < OPT; o++ {
						var t int
						if o == 0 {
							t = 0
						} else {
							t = CAND + o
						}
						dst := t * w
						cost := pc[i*OPT+o] + vc[s*OPT+o]

						if o == 0 {
							for cnt := lo; cnt <= hi; cnt++ {
								if dp[src+cnt] == INF {
									continue
								}
								if dp[src+cnt]+cost < nd[dst+cnt] {
									nd[dst+cnt] = dp[src+cnt] + cost
								}
							}
						} else {
							for cnt := lo; cnt <= up; cnt++ {
								if dp[src+cnt] == INF {
									continue
								}
								if dp[src+cnt]+cost < nd[dst+cnt+1] {
									nd[dst+cnt+1] = dp[src+cnt] + cost
								}
							}
							if hi == k {
								if dp[src+k] == INF {
									continue
								}
								if dp[src+k]+cost < nd[dst+k] {
									nd[dst+k] = dp[src+k] + cost
								}
							}
						}
					}
				}

				for s := OPT; s < STATES; s++ {
					src := s * w
					dst := (s - CAND) * w
					for cnt := lo; cnt <= hi; cnt++ {
						if dp[src+cnt] == INF {
							continue
						}
						if dp[src+cnt] < nd[dst+cnt] {
							nd[dst+cnt] = dp[src+cnt]
						}
					}
				}

				dp, nd = nd, dp
			}

			for prev := 0; prev < OPT; prev++ {
				for prev2 := 0; prev2 < OPT; prev2++ {
					if prev > 0 && prev2 > 0 {
						continue
					}
					cur := dp[sid(prev, prev2)*w+k]
					if cur >= INF {
						continue
					}
					if prev > 0 && optN > 0 {
						continue
					}
					var t1, t2 int64
					if prev == 0 {
						t1 = vcost(a[n-2], val(n-3, prev2), val(n-1, optN))
					}
					if optN == 0 {
						t2 = vcost(a[n-1], val(n-2, prev), val(0, opt0))
					}
					if cur+t1+t2 < ans {
						ans = cur + t1 + t2
					}
				}
			}
		}
	}

	if ans >= INF {
		return -1
	}
	return int(ans)
}

func fill(s []int64, v int64) {
	for i := range s {
		s[i] = v
	}
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}


func main() {
    // Example 1:
    // Input: nums = [1,6,9,6,2], k = 2
    // Output: 4
    // Explanation:
    //     To achieve at least k = 2 peaks, we can decrease nums[2] = 9 to 5.
    //     After these operations, nums[1] = 6 is strictly greater than its neighbors nums[0] = 1 and nums[2] = 5.
    //     Also, nums[3] = 6 is strictly greater than its neighbors nums[4] = 2 and nums[2] = 5.
    //     Therefore, the minimum number of operations required is 4.
    fmt.Println(minOperations([]int{1,6,9,6,2}, 2)) // 4
    // Example 2:
    // Input: nums = [2,1,2], k = 1
    // Output: 1
    // Explanation:
    //     To achieve at least k = 1 peak, we can increase nums[2] = 2 to 3.
    //     After this operation, nums[2] = 3 is strictly greater than its neighbors nums[0] = 2 and nums[1] = 1.
    //     Therefore, the minimum number of operations required is 1.
    fmt.Println(minOperations([]int{2,1,2}, 1)) // 1
    // Example 3:
    // Input: nums = [3,7,3], k = 2
    // Output: -1
    // Explanation:
    // It is impossible to have at least k = 2 peaks in this array. Therefore, return -1.
    fmt.Println(minOperations([]int{3,7,3}, 2)) // -1

    fmt.Println(minOperations([]int{1,2,3,4,5,6,7,8,9}, 2)) // 2
    fmt.Println(minOperations([]int{9,8,7,6,5,4,3,2,1}, 2)) // 2
}