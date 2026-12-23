package main

// 4152. Maximum Score With Switching and Decay Penalties II
// You are given a 2D integer array events of size n × 3, a 3 × 3 integer matrix transitionCost, 
// and an integer array decay of length 3.

// There are n time steps, numbered 0 to n - 1. At each step you occupy exactly one of 3 states, labeled 0, 1, and 2. 

// Occupying state s at step i earns events[i][s] points.

// The state at step 0 is your free choice and costs nothing.

// For each step i from 1 to n - 1, let prev be the state at step i - 1 and cur be the state at step i. 
// You pay exactly one penalty at step i:
//     1. If cur != prev, you pay transitionCost[prev][cur].
//     2. If cur == prev, you pay decay[cur] * k, where k is the largest integer such that steps i - k through i - 1 are all in state cur.

// Your score is the sum of all points earned minus the sum of all penalties paid.

// Return the maximum score you can achieve.

// Note that transitionCost is not necessarily symmetric.

// Example 1:
// Input: events = [[9,2,1],[8,3,1],[2,7,1],[9,2,1]], transitionCost = [[0,1,6],[1,0,6],[6,6,0]], decay = [4,1,1]
// Output: 27
// Explanation:
// Choose the states [0, 0, 1, 0].
//  Step State Points Penalty Score
//  0 0 9 0 (free) 9
//  1 0 8 4 (stay, k = 1) 13
//  2 1 7 1 (switch) 19
//  3 0 9 1 (switch) 27
// Hence, the answer is 27.

// Example 2:
// Input: events = [[5,1,1],[1,8,1],[5,1,1]], transitionCost = [[0,2,9],[9,0,9],[9,9,0]], decay = [1,1,1]
// Output: 11
// Explanation:
// Choose the states [0, 1, 1].
//  Step State Points Penalty Score
//  0 0 5 0 (free) 5
//  1 1 8 2 (switch) 11
//  2 1 1 1 (stay, k = 1) 11
// Hence, the answer is 11.

// Example 3:
// Input: events = [[6,2,1],[6,2,1],[6,2,1]], transitionCost = [[0,9,9],[9,0,9],[9,9,0]], decay = [1,1,1]
// Output: 15
// Explanation:
// Choose the states [0, 0, 0].
//  Step State Points Penalty Score
//  0 0 6 0 (free) 6
//  1 0 6 1 (stay, k = 1) 11
//  2 0 6 2 (stay, k = 2) 15
// Hence, the answer is 15.

// Example 4:
// Input: events = [[-1,-4,-4],[-1,-4,-4]], transitionCost = [[0,5,5],[5,0,5],[5,5,0]], decay = [3,3,3]
// Output: -5
// Explanation:
// Choose the states [0, 0].
//  Step State Points Penalty Score
//  0 0 -1 0 (free) -1
//  1 0 -1 3 (stay, k = 1) -5
// Hence, the answer is -5.

// Constraints:
//     1 <= n == events.length <= 10^{5}
//     events[i].length == 3
//     -10^{5} <= events[i][j] <= 10^{5}
//     transitionCost.length == transitionCost[u].length == 3
//     0 <= transitionCost[u][v] <= 10^{9}
//     transitionCost[u][u] == 0 for 0 <= u < 3
//     decay.length == 3
//     0 <= decay[s] <= 10^{5}

import "fmt"
import "slices"

type Vec struct{ x, y int }

func (a Vec) sub(b Vec) Vec { return Vec{a.x - b.x, a.y - b.y} }
func (a Vec) dot(b Vec) int { return a.x * b.x + a.y * b.y }
func (a Vec) det(b Vec) int { return a.x * b.y - a.y * b.x }

// 斜率优化 DP
func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
    n := len(events)
    s, dp := make([][3]int, n+1), make([][3]int, n)
    qs := [3][]Vec{}
    for i, row := range events {
        for j, score := range row {
            s[i+1][j] = s[i][j] + score
            g := 0
            if i > 0 {
                g = -1 << 61
                for p := range 3 {
                    if p != j {
                        g = max(g, dp[i-1][p]-transitionCost[p][j])
                    }
                }
            }
            // 本题 x 最大可以是 i，所以要先入队
            d := decay[j]
            v := Vec{d * i, g - s[i][j] - d*i*(i-1)/2}
            q := qs[j]
            for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(v.sub(q[len(q)-1])) >= 0 {
                q = q[:len(q)-1]
            }
            q = append(q, v)
            p := Vec{i, 1}
            for len(q) > 1 && p.dot(q[0]) <= p.dot(q[1]) {
                q = q[1:]
            }
            dp[i][j] = s[i+1][j] - d*i*(i+1)/2 + p.dot(q[0])
            qs[j] = q
        }
    }
    return int64(slices.Max(dp[n-1][:]))
}

func main() {
    // Example 1:
    // Input: events = [[9,2,1],[8,3,1],[2,7,1],[9,2,1]], transitionCost = [[0,1,6],[1,0,6],[6,6,0]], decay = [4,1,1]
    // Output: 27
    // Explanation:
    // Choose the states [0, 0, 1, 0].
    //  Step State Points Penalty Score
    //  0 0 9 0 (free) 9
    //  1 0 8 4 (stay, k = 1) 13
    //  2 1 7 1 (switch) 19
    //  3 0 9 1 (switch) 27
    // Hence, the answer is 27.
    fmt.Println(maxScore([][]int{{9,2,1},{8,3,1},{2,7,1},{9,2,1}}, [][]int{{0,1,6},{1,0,6},{6,6,0}}, []int{4,1,1})) // 27
    // Example 2:
    // Input: events = [[5,1,1],[1,8,1],[5,1,1]], transitionCost = [[0,2,9],[9,0,9],[9,9,0]], decay = [1,1,1]
    // Output: 11
    // Explanation:
    // Choose the states [0, 1, 1].
    //  Step State Points Penalty Score
    //  0 0 5 0 (free) 5
    //  1 1 8 2 (switch) 11
    //  2 1 1 1 (stay, k = 1) 11
    // Hence, the answer is 11.
    fmt.Println(maxScore([][]int{{5,1,1},{1,8,1},{5,1,1}}, [][]int{{0,2,9},{9,0,9},{9,9,0}}, []int{1,1,1})) // 11
    // Example 3:
    // Input: events = [[6,2,1],[6,2,1],[6,2,1]], transitionCost = [[0,9,9],[9,0,9],[9,9,0]], decay = [1,1,1]
    // Output: 15
    // Explanation:
    // Choose the states [0, 0, 0].
    //  Step State Points Penalty Score
    //  0 0 6 0 (free) 6
    //  1 0 6 1 (stay, k = 1) 11
    //  2 0 6 2 (stay, k = 2) 15
    // Hence, the answer is 15.
    fmt.Println(maxScore([][]int{{6,2,1},{6,2,1},{6,2,1}}, [][]int{{0,9,9},{9,0,9},{9,9,0}}, []int{1,1,1})) // 15
    // Example 4:
    // Input: events = [[-1,-4,-4],[-1,-4,-4]], transitionCost = [[0,5,5],[5,0,5],[5,5,0]], decay = [3,3,3]
    // Output: -5
    // Explanation:
    // Choose the states [0, 0].
    //  Step State Points Penalty Score
    //  0 0 -1 0 (free) -1
    //  1 0 -1 3 (stay, k = 1) -5
    // Hence, the answer is -5.
    fmt.Println(maxScore([][]int{{-1,-4,-4},{-1,-4,-4}}, [][]int{{0,5,5},{5,0,5},{5,5,0}}, []int{3,3,3})) // -5
}