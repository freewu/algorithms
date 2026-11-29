package main

// 4127. Maximum Billboard Revenue
// You are given a strictly increasing integer array positions, 
// where positions[i] is the location of city i on a straight line, and an integer array revenue, where revenue[i] is the revenue from a normal billboard at city i.

// You are also given two integers gap and boost.

// You may build at most one billboard per city. 
// Any two billboards must be at least gap apart, where the distance between cities i and j is abs(positions[i] - positions[j]).

// You may make at most one of the built billboards digital. 
// A digital billboard at city i earns boost * revenue[i] instead of revenue[i], 
// but must be at least 2 * gap from every other billboard.

// Return the maximum total revenue.

// Example 1:
// Input: positions = [1,5,9], revenue = [2,3,4], gap = 4, boost = 2
// Output: 10
// Explanation:
//     Build a digital billboard at positions[2] = 9, earning boost * revenue[2] = 2 * 4 = 8.
//     Every other billboard must be at least 2 * gap = 8 away from it:
//     positions[2] - positions[1] = 9 - 5 = 4, which is less than 8, so this city is not used.
//     positions[2] - positions[0] = 9 - 1 = 8, which is allowed.
//     Build a normal billboard at positions[0] = 1, earning revenue[0] = 2.
//     Total is 8 + 2 = 10.

// Example 2:
// Input: positions = [1,3,5], revenue = [2,6,3], gap = 2, boost = 2
// Output: 12
// Explanation:
//     Build a digital billboard at positions[1] = 3, earning boost * revenue[1] = 2 * 6 = 12.
//     Every other billboard must be at least 2 * gap = 4 away from it:
//     positions[1] - positions[0] = 3 - 1 = 2, which is less than 4, so this city is not used.
//     positions[2] - positions[1] = 5 - 3 = 2, which is less than 4, so this city is not used.
//     Total is 12, from this single billboard.

// Example 3:
// Input: positions = [1,3,5], revenue = [2,3,2], gap = 2, boost = 2
// Output: 7
// Explanation:
//     Build normal billboards at all three cities, which is allowed since no digital billboard is required:
//     positions[1] - positions[0] = 3 - 1 = 2, which is at least gap = 2.
//     positions[2] - positions[1] = 5 - 3 = 2, which is at least gap = 2.
//     Total is 2 + 3 + 2 = 7.

// Constraints:
//     1 <= positions.length == revenue.length <= 10^{5}
//     1 <= positions[i], revenue[i] <= 10^{5}
//     1 <= gap, boost <= 10^{5}
//     positions is sorted in strictly increasing order

import "fmt"
import "sort"

// 三指针
func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
    k, k2, n := 0, 0, len(positions)
    f := make([][3]int, n + 1)
    for i, p := range positions {
        for positions[k] <= p-gap {
            k++
        }
        for positions[k2] <= p-gap*2 {
            k2++
        }
        r := revenue[i]
        f[i+1][0] = max(f[i][0], f[k][0]+r)
        f[i+1][1] = max(f[i][1], f[k2][0]+boost*r)
        f[i+1][2] = max(f[i][2], max(f[k][2], f[k2][1])+r)
    }
    return int64(max(f[n][1], f[n][2]))
}

// 二分查找
func maxRevenue1(positions []int, revenue []int, gap int, boost int) int64 {
    n := len(positions)
    f := make([][3]int, n + 1)
    for i, p := range positions {
        k := sort.SearchInts(positions[:i], p-gap+1)
        k2 := sort.SearchInts(positions[:i], p-gap*2+1)
        r := revenue[i]
        // 状态转移中，为什么是 k 不是 k+1：上面算出了 > p-gap 的下标，-1 后得到 <= p-gap 的下标，但由于转移方程中还要 +1，抵消了
        f[i+1][0] = max(f[i][0], f[k][0]+r)
        f[i+1][1] = max(f[i][1], f[k2][0]+boost*r)
        f[i+1][2] = max(f[i][2], max(f[k][2], f[k2][1])+r)
    }
    return int64(max(f[n][1], f[n][2]))
}

var dp [100_001][3]int

func maxRevenue2(positions []int, revenue []int, gap int, boost int) int64 {
    curr := [3]int{}
    near, far := 0, 0
    for i, p := range positions {
        for p-positions[near] >= gap {
            near++
        }
        for p-positions[far] >= 2*gap {
            far++
        }
        r := revenue[i]
        curr[0] = max(curr[0], dp[near][0]+r)
        curr[1] = max(curr[1], dp[far][0]+boost*r)
        curr[2] = max(curr[2], max(dp[near][2], dp[far][1])+r)
        dp[i+1] = curr
    }
    return int64(max(curr[0], curr[1], curr[2]))
}

func main() {
    // Example 1:
    // Input: positions = [1,5,9], revenue = [2,3,4], gap = 4, boost = 2
    // Output: 10
    // Explanation:
    //     Build a digital billboard at positions[2] = 9, earning boost * revenue[2] = 2 * 4 = 8.
    //     Every other billboard must be at least 2 * gap = 8 away from it:
    //     positions[2] - positions[1] = 9 - 5 = 4, which is less than 8, so this city is not used.
    //     positions[2] - positions[0] = 9 - 1 = 8, which is allowed.
    //     Build a normal billboard at positions[0] = 1, earning revenue[0] = 2.
    //     Total is 8 + 2 = 10.
    fmt.Println(maxRevenue([]int{1,5,9}, []int{2,3,4}, 4, 2)) // 10
    // Example 2:
    // Input: positions = [1,3,5], revenue = [2,6,3], gap = 2, boost = 2
    // Output: 12
    // Explanation:
    //     Build a digital billboard at positions[1] = 3, earning boost * revenue[1] = 2 * 6 = 12.
    //     Every other billboard must be at least 2 * gap = 4 away from it:
    //     positions[1] - positions[0] = 3 - 1 = 2, which is less than 4, so this city is not used.
    //     positions[2] - positions[1] = 5 - 3 = 2, which is less than 4, so this city is not used.
    //     Total is 12, from this single billboard.
    fmt.Println(maxRevenue([]int{1,3,5}, []int{2,6,3}, 2, 2)) // 12
    // Example 3:
    // Input: positions = [1,3,5], revenue = [2,3,2], gap = 2, boost = 2
    // Output: 7
    // Explanation:
    //     Build normal billboards at all three cities, which is allowed since no digital billboard is required:
    //     positions[1] - positions[0] = 3 - 1 = 2, which is at least gap = 2.
    //     positions[2] - positions[1] = 5 - 3 = 2, which is at least gap = 2.
    //     Total is 2 + 3 + 2 = 7. 
    fmt.Println(maxRevenue([]int{1,3,5}, []int{2,3,2}, 2, 2)) // 7

    fmt.Println(maxRevenue([]int{1,2,3,4,5,6,7,8,9}, []int{1,2,3,4,5,6,7,8,9}, 2, 2)) // 27
    fmt.Println(maxRevenue([]int{1,2,3,4,5,6,7,8,9}, []int{9,8,7,6,5,4,3,2,1}, 2, 2)) // 27
    fmt.Println(maxRevenue([]int{9,8,7,6,5,4,3,2,1}, []int{1,2,3,4,5,6,7,8,9}, 2, 2)) // 18
    fmt.Println(maxRevenue([]int{9,8,7,6,5,4,3,2,1}, []int{9,8,7,6,5,4,3,2,1}, 2, 2)) // 18

    fmt.Println(maxRevenue1([]int{1,5,9}, []int{2,3,4}, 4, 2)) // 10
    fmt.Println(maxRevenue1([]int{1,3,5}, []int{2,6,3}, 2, 2)) // 12
    fmt.Println(maxRevenue1([]int{1,3,5}, []int{2,3,2}, 2, 2)) // 7
    fmt.Println(maxRevenue1([]int{1,2,3,4,5,6,7,8,9}, []int{1,2,3,4,5,6,7,8,9}, 2, 2)) // 27
    fmt.Println(maxRevenue1([]int{1,2,3,4,5,6,7,8,9}, []int{9,8,7,6,5,4,3,2,1}, 2, 2)) // 27
    fmt.Println(maxRevenue1([]int{9,8,7,6,5,4,3,2,1}, []int{1,2,3,4,5,6,7,8,9}, 2, 2)) // 18
    fmt.Println(maxRevenue1([]int{9,8,7,6,5,4,3,2,1}, []int{9,8,7,6,5,4,3,2,1}, 2, 2)) // 18

    fmt.Println(maxRevenue2([]int{1,5,9}, []int{2,3,4}, 4, 2)) // 10
    fmt.Println(maxRevenue2([]int{1,3,5}, []int{2,6,3}, 2, 2)) // 12
    fmt.Println(maxRevenue2([]int{1,3,5}, []int{2,3,2}, 2, 2)) // 7
    fmt.Println(maxRevenue2([]int{1,2,3,4,5,6,7,8,9}, []int{1,2,3,4,5,6,7,8,9}, 2, 2)) // 27
    fmt.Println(maxRevenue2([]int{1,2,3,4,5,6,7,8,9}, []int{9,8,7,6,5,4,3,2,1}, 2, 2)) // 27
    fmt.Println(maxRevenue2([]int{9,8,7,6,5,4,3,2,1}, []int{1,2,3,4,5,6,7,8,9}, 2, 2)) // 18
    fmt.Println(maxRevenue2([]int{9,8,7,6,5,4,3,2,1}, []int{9,8,7,6,5,4,3,2,1}, 2, 2)) // 18
}