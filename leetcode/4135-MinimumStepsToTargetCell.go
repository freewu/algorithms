package main

// 4135. Minimum Steps to Target Cell
// You are given a 2D integer array grid of size m × n and an integer array target of length 2, where target = [tr, tc] represents the target cell.

// Each cell (r, c) has four directions: Up, Down, Left, and Right. 
// An open direction indicates a side of the cell through which movement is allowed, while a closed direction prevents movement. 
// These directions are defined by a 4-bit integer mask grid[r][c], where a set bit indicates that the direction is open:
 
// Bit Position | Value | Direction
// -------------|-------|------------
//  0           | 1     | Up
//  1           | 2     | Right
//  2           | 4     | Down
//  3           | 8     | Left

// You can move from a cell to an adjacent cell through an open direction. 
// For any two adjacent cells, their shared side is either open in both cells or closed in both cells.

// You can enter the grid only through a boundary cell that has an open direction pointing outside the grid. 
// Entering the grid or moving between adjacent cells costs 1 step.

// Return the minimum number of steps required to reach cell target, or -1 if it cannot be reached.

// Example 1:
// <img alt="" src="https://assets.leetcode.com/uploads/2026/12/03/4803_1_fix3.png" style="height: 250px; width: 324px;">​​​​​​​
// Input: grid = [[3,12,0],[0,3,8]], target = [1,2]
// Output: 4
// Explanation:
// The open directions for relevant cells along the path are:
//     grid[0][0] = 3 (0011) → Up, Right. Because row 0 is the top boundary, the Up direction points outside the grid, allowing an entrance here.
//     grid[0][1] = 12 (1100) → Down, Left.
//     grid[1][1] = 3 (0011) → Up, Right.
//     grid[1][2] = 8 (1000) → Left.
// The optimal path to reach target = [1, 2] is:
// 1. Enter cell (0, 0) from outside through its Up opening (1 step).
// 2. Move Right to cell (0, 1) (1 step).
// 3. Move Down to cell (1, 1) (1 step).
// 4. Move Right to cell (1, 2) (1 step).
// Thus, the answer is 4.

// Example 2:
// <img alt="" src="https://assets.leetcode.com/uploads/2026/12/03/4803_2_fix.png" style="height: 200px; width: 230px;">​​​​​​​
// Input: grid = [[6,12],[3,9]], target = [1,1]
// Output: -1
// Explanation:
// The open directions for each cell are:
//     grid[0][0] = 6 (0110) → Right, Down.
//     grid[0][1] = 12 (1100) → Down, Left.
//     grid[1][0] = 3 (0011) → Up, Right.
//     grid[1][1] = 9 (1001) → Up, Left.
// All open directions connect adjacent cells, and none point outside the grid. 
// With no valid entrance, the target cell cannot be reached.

// Example 3:
// Input: grid = [[1]], target = [0,0]
// Output: 1
// Explanation:
// Cell (0, 0) has value 1 (Up direction). 
// Because row 0 is the top boundary, this direction points outside the grid. 
// Entering directly into this cell reaches the target in 1 step.

// Constraints:
//     1 <= m == grid.length, n == grid[i].length <= 1000
//     1 <= m * n <= 10^{5}
//     0 <= grid[r][c] <= 15
//     target = [tr, tc]
//     0 <= tr < m
//     0 <= tc < n
//     For any two adjacent cells, their shared side is either open in both cells or closed in both cells.

import "fmt"

func minStepsToTarget(grid [][]int, target []int) int {
    dirs := []struct{ x, y int }{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} // 上右下左
    m, n := len(grid), len(grid[0])
    visited := make([][]bool, m)
    for i := range visited {
        visited[i] = make([]bool, n)
    }
    type Pair struct{ x, y int }
    q := []Pair{}
    for i, row := range grid {
        for j, mask := range row {
            if i == 0 && mask&1 > 0 ||
                j == n-1 && mask&2 > 0 ||
                i == m-1 && mask&4 > 0 ||
                j == 0 && mask&8 > 0 {
                q = append(q, Pair{i, j}) // 可以从 (i,j) 进入网格图
                visited[i][j] = true
            }
        }
    }
    tar := Pair{target[0], target[1]}
    for step := 1; len(q) > 0; step++ {
        tmp := q
        q = nil
        for _, p := range tmp {
            if p == tar {
                return step
            }
            mask := grid[p.x][p.y]
            for i, d := range dirs {
                x, y := p.x+d.x, p.y+d.y
                if mask>>i&1 > 0 && 0 <= x && x < m && 0 <= y && y < n && !visited[x][y] {
                    visited[x][y] = true
                    q = append(q, Pair{x, y})
                }
            }
        }
    }
    return -1
}

var queue [100_000]int

func minStepsToTarget1(grid [][]int, target []int) int {
    m, n := len(grid), len(grid[0])
    dirs := [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
    queue[0] = target[0] * n + target[1]
    grid[target[0]][target[1]] |= 16
    for q, head, steps := 1, 0, 1; head < q; steps++ {
        for end := q; head < end; head++ {
            r, c := queue[head]/n, queue[head]%n
            for d, v := range dirs {
                if grid[r][c]>>d&1 == 0 {
                    continue
                }
                x, y := r+v[0], c+v[1]
                if uint(x) >= uint(m) || uint(y) >= uint(n) {
                    return steps // open side to the outside
                }
                if grid[x][y] < 16 {
                    grid[x][y] |= 16
                    queue[q] = x*n + y
                    q++
                }
            }
        }
    }
    return -1
}

func main() {
    // Example 1:
    // <img alt="" src="https://assets.leetcode.com/uploads/2026/12/03/4803_1_fix3.png" style="height: 250px; width: 324px;">​​​​​​​
    // Input: grid = [[3,12,0],[0,3,8]], target = [1,2]
    // Output: 4
    // Explanation:
    // The open directions for relevant cells along the path are:
    //     grid[0][0] = 3 (0011) → Up, Right. Because row 0 is the top boundary, the Up direction points outside the grid, allowing an entrance here.
    //     grid[0][1] = 12 (1100) → Down, Left.
    //     grid[1][1] = 3 (0011) → Up, Right.
    //     grid[1][2] = 8 (1000) → Left.
    // The optimal path to reach target = [1, 2] is:
    // 1. Enter cell (0, 0) from outside through its Up opening (1 step).
    // 2. Move Right to cell (0, 1) (1 step).
    // 3. Move Down to cell (1, 1) (1 step).
    // 4. Move Right to cell (1, 2) (1 step).
    // Thus, the answer is 4.
    fmt.Println(minStepsToTarget([][]int{{3,12,0},{0,3,8}}, []int{1,2})) // 4
    // Example 2:
    // <img alt="" src="https://assets.leetcode.com/uploads/2026/12/03/4803_2_fix.png" style="height: 200px; width: 230px;">​​​​​​​
    // Input: grid = [[6,12],[3,9]], target = [1,1]
    // Output: -1
    // Explanation:
    // The open directions for each cell are:
    //     grid[0][0] = 6 (0110) → Right, Down.
    //     grid[0][1] = 12 (1100) → Down, Left.
    //     grid[1][0] = 3 (0011) → Up, Right.
    //     grid[1][1] = 9 (1001) → Up, Left.
    // All open directions connect adjacent cells, and none point outside the grid. 
    // With no valid entrance, the target cell cannot be reached.
    fmt.Println(minStepsToTarget([][]int{{6,12},{3,9}}, []int{1,1})) // -1
    // Example 3:
    // Input: grid = [[1]], target = [0,0]
    // Output: 1
    // Explanation:
    // Cell (0, 0) has value 1 (Up direction). 
    // Because row 0 is the top boundary, this direction points outside the grid. 
    // Entering directly into this cell reaches the target in 1 step.
    fmt.Println(minStepsToTarget([][]int{{1}}, []int{0,0})) // 1

    fmt.Println(minStepsToTarget1([][]int{{3,12,0},{0,3,8}}, []int{1,2})) // 4
    fmt.Println(minStepsToTarget1([][]int{{6,12},{3,9}}, []int{1,1})) // -1
    fmt.Println(minStepsToTarget1([][]int{{1}}, []int{0,0})) // 1
}