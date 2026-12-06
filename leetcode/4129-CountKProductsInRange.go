package main

// 4129. Count K-Products in Range
// You are given 3 positive integers k, l, and r.

// A positive integer n is a k-product if n is a product of k distinct positive integers. 
// For example, 8 is a 3-product because 8 = 1 * 2 * 4.

// Return an integer denoting the number of k-products between l and r (inclusive).

// Example 1:
// Input: k = 3, l = 1, r = 12
// Output: 4
// Explanation:
// The 3-products are 6, 8, 10, 12.
//     6 = 1 * 2 * 3
//     8 = 1 * 2 * 4
//     10 = 1 * 2 * 5
//     12 = 1 * 3 * 4

// Example 2:
// Input: k = 4, l = 120, r = 128
// Output: 3
// Explanation:
// The 4-products are 120, 126, 128.
//     120 = 2 * 3 * 4 * 5
//     126 = 1 * 3 * 6 * 7
//     128 = 1 * 2 * 4 * 16

// Constraints:
//     3 <= k <= 100
//     1 <= l <= r <= 10^{6}

import "fmt"

// 超出时间限制 596 / 1224
func countKProducts(k int, l int, r int) int {
    factorial := func(n int) int {
        res := 1
        for i := 2; i <= n; i++ {
            res *= i
            // 溢出提前截断，大于 r 也没关系，上层判断
            if res > 1_000_000 {
                break
            }
        }
        return res
    }
    // 先算 k!，如果 k! > r 直接返回0
    minProd := factorial(k)
    if minProd > r {
        return 0
    }
    seen := make(map[int]bool)
    var dfs func(start, picked int, product int)
    dfs = func(start, picked int, product int) {
        if picked == k {
            if product >= l && product <= r {
                seen[product] = true
            }
            return
        }
        x := start
        for {
            next := product * x
            if next > r {
                break
            }
            dfs(x+1, picked+1, next)
            x++
        }
    }
    dfs(1, 0, 1)
    return len(seen)
}

const N = 1000001

var (
    fc    [N][]int
    dp    [][2]int
    rlis  [][7]int
)

func init() {
    // 筛法求每个数的真因子列表（>=2）
    for i := 2; i < N; i++ {
        for j := i; j < N; j += i {
            fc[j] = append(fc[j], i)
        }
    }
    dp = make([][2]int, N)
    dp[0] = [2]int{0, 0}
    dp[1] = [2]int{1, 1}
    for i := 2; i < N; i++ {
        a, b := 2, i
        for _, j := range fc[i] {
            k := i / j
            dkA, dkB := dp[k][0], dp[k][1]
            if dkB < j && (dkA >= a || (dkA == a-1 && j < b)) {
                a, b = dkA+1, j
            }
        }
        dp[i] = [2]int{a, b}
    }
    var ls [7]int
    rlis = make([][7]int, N)
    for idx := 0; idx < N; idx++ {
        iVal := dp[idx][0]
        if iVal >= 3 {
            for j := 0; j < iVal-2; j++ {
                ls[j]++
            }
        }
        rlis[idx] = ls
    }
}

func countKProducts1(k int, l int, r int) int {
    if k >= 10 {
        return 0
    }
    pos := k - 3
    if pos < 0 || pos >= 7 {
        return 0
    }
    if l == 0 {
        return rlis[r][pos]
    }
    return rlis[r][pos] - rlis[l-1][pos]
}

func main() {
    // Example 1:
    // Input: k = 3, l = 1, r = 12
    // Output: 4
    // Explanation:
    // The 3-products are 6, 8, 10, 12.
    //     6 = 1 * 2 * 3
    //     8 = 1 * 2 * 4
    //     10 = 1 * 2 * 5
    //     12 = 1 * 3 * 4
    fmt.Println(countKProducts(3,1,12)) // 4
    // Example 2:
    // Input: k = 4, l = 120, r = 128
    // Output: 3
    // Explanation:
    // The 4-products are 120, 126, 128.
    //     120 = 2 * 3 * 4 * 5
    //     126 = 1 * 3 * 6 * 7
    //     128 = 1 * 2 * 4 * 16
    fmt.Println(countKProducts(4,120,128)) // 3

    fmt.Println(countKProducts(3,1,1)) // 0
    fmt.Println(countKProducts(100,1,1)) // 0
    fmt.Println(countKProducts(3,1_000_000,1_000_000)) // 1
    fmt.Println(countKProducts(100,1_000_000,1_000_000)) // 0
    fmt.Println(countKProducts(100,1,1_000_000)) // 0
    fmt.Println(countKProducts(3,1,1_000_000)) // 921333

    fmt.Println(countKProducts1(3,1,12)) // 4
    fmt.Println(countKProducts1(4,120,128)) // 3
    fmt.Println(countKProducts1(3,1,1)) // 0
    fmt.Println(countKProducts1(100,1,1)) // 0
    fmt.Println(countKProducts1(3,1_000_000,1_000_000)) // 1
    fmt.Println(countKProducts1(100,1_000_000,1_000_000)) // 0
    fmt.Println(countKProducts1(100,1,1_000_000)) // 0
    fmt.Println(countKProducts1(3,1,1_000_000)) // 921333
}