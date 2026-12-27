package main

// 4153. Maximum Reachable Level
// You are given four integers x, fastRate, slowRate, and t, where x is the current level and t is the total available time in minutes.

// Advancing from any level p to level p + 1 follows these rules:
//     1. It takes fastRate minutes if p < 70.
//     2. It takes slowRate minutes if p >= 70.
//     3. A level is gained only after its full required time has elapsed.
//     4. The level cannot exceed 100.

// Return the maximum level achievable within t minutes.

// Example 1:
// Input: x = 68, fastRate = 2, slowRate = 5, t = 9
// Output: 71
// Explanation:
//     Advancing from level 68 to level 70 takes 2 + 2 = 4 minutes.
//     Advancing from level 70 to level 71 takes another 5 minutes, bringing the total to 4 + 5 = 9 minutes.
//     All 9 minutes are used, so no further level can be gained.
//     Therefore, the maximum achievable level is 71.

// Example 2:
// Input: x = 70, fastRate = 2, slowRate = 5, t = 12
// Output: 72
// Explanation:
//     Advancing from level 70 to level 71 takes 5 minutes.
//     Advancing from level 71 to level 72 takes another 5 minutes, bringing the total to 5 + 5 = 10 minutes.
//     The remaining 2 minutes are insufficient to reach level 73.
//     Therefore, the maximum achievable level is 72.

// Constraints:
//     1 <= x <= 100
//     1 <= fastRate <= slowRate <= 100
//     1 <= t <= 1000

import "fmt"

func maxLevel(x, fastRate, slowRate, t int) int {
    if x < 70 {
        need := (70 - x) * fastRate
        if need >= t {
            return x + t/fastRate
        }
        t -= need
        x = 70
    }
    return min(x + t / slowRate, 100)
}

func main() {
    // Example 1:
    // Input: x = 68, fastRate = 2, slowRate = 5, t = 9
    // Output: 71
    // Explanation:
    //     Advancing from level 68 to level 70 takes 2 + 2 = 4 minutes.
    //     Advancing from level 70 to level 71 takes another 5 minutes, bringing the total to 4 + 5 = 9 minutes.
    //     All 9 minutes are used, so no further level can be gained.
    //     Therefore, the maximum achievable level is 71.
    fmt.Println(maxLevel(68, 2, 5, 9)) // 71
    // Example 2:
    // Input: x = 70, fastRate = 2, slowRate = 5, t = 12
    // Output: 72
    // Explanation:
    //     Advancing from level 70 to level 71 takes 5 minutes.
    //     Advancing from level 71 to level 72 takes another 5 minutes, bringing the total to 5 + 5 = 10 minutes.
    //     The remaining 2 minutes are insufficient to reach level 73.
    //     Therefore, the maximum achievable level is 72.
    fmt.Println(maxLevel(70, 2, 5, 12)) // 72
 
    fmt.Println(maxLevel(1, 1, 1, 1)) //2
    fmt.Println(maxLevel(1, 1, 1, 1000)) // 100
    fmt.Println(maxLevel(100, 1, 1, 1000)) // 100
    fmt.Println(maxLevel(100, 1, 100, 1000)) // 100
    fmt.Println(maxLevel(100, 100, 100, 1)) // 100
    fmt.Println(maxLevel(1, 100, 100, 1)) // 1
    fmt.Println(maxLevel(1, 1, 100, 1000)) // 79
    fmt.Println(maxLevel(1, 100, 100, 1000)) // 11
    fmt.Println(maxLevel(100, 100, 100, 1000)) // 100
}