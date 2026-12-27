package main 

// 4155. Number of Subarrays With Bitwise AND Equal to GCD I
// You are given an integer array nums.

// Return the number of subarrays a of nums in which the bitwise AND of all elements in a equals gcd(a).

// A subarray is a contiguous non-empty sequence of elements within an array. 
// Two subarrays are different if they start or end at different indices.

// The term gcd(a) denotes the greatest common divisor of all elements in the array a.

// Example 1:
// Input: nums = [2,6,3]
// Output: 4
// Explanation:
// The following subarrays have equal bitwise AND and GCD:
//  Subarray Bitwise AND GCD
//  [2] 2 2
//  [6] 6 6
//  [3] 3 3
//  [2, 6] 2 2
// Therefore, the answer is 4.

// Example 2:
// Input: nums = [1,3,7]
// Output: 5
// Explanation:
// The following subarrays have equal bitwise AND and GCD:
//  Subarray Bitwise AND GCD
//  [1] 1 1
//  [3] 3 3
//  [7] 7 7
//  [1, 3] 1 1
//  [1, 3, 7] 1 1
// Therefore, the answer is 5.

// Example 3:
// Input: nums = [4,4,4]
// Output: 6
// Explanation:
// Since all elements are equal, every subarray has bitwise AND and GCD equal to 4. Therefore, the answer is 6.

// Constraints:
//     1 <= nums.length <= 10^{5}
//     1 <= nums[i] <= 10^{9}

import "fmt"
import "slices"

func countSubarrays(nums []int) int64 {
    type Tuple struct{ and, gcd, left int } // 子数组与值，子数组 GCD，最小左端点
    res, data := int64(0), []Tuple{}
    gcd := func (x, y int) int { for y != 0 { x, y = y, x % y; }; return x; }
    for i, v := range nums {
        // 计算右端点为 i 的子数组与值和 GCD
        for j := range data {
            data[j].and &= v
            data[j].gcd = gcd(data[j].gcd, v)   
        }
        // v 单独一个数作为子数组
        data = append(data, Tuple{v, v, i})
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
                res += int64(right - t.left + 1)
            }
        }
    }
    return res
}

func countSubarrays1(nums []int) int64 {
    type Segment struct{ and, g, count int }
    stack := make([]Segment, 32)
    res, n := int64(0), 0
    for _, x := range nums {
        stack[n] = Segment{x, x, 1}
        m := 0
        for _, s := range stack[:n+1] {
            s.and &= x
            if s.and == 0 {
                continue
            }
            for b := x; b != 0; {
                s.g, b = b, s.g % b
            }
            if s.and == s.g {
                res += int64(s.count)
            }
            if m > 0 && stack[m-1].and == s.and && stack[m-1].g == s.g {
                stack[m-1].count += s.count
            } else {
                stack[m] = s
                m++
            }
        }
        n = m
    }
    return res
}

func main() {
    // Example 1:
    // Input: nums = [2,6,3]
    // Output: 4
    // Explanation:
    // The following subarrays have equal bitwise AND and GCD:
    //  Subarray Bitwise AND GCD
    //  [2] 2 2
    //  [6] 6 6
    //  [3] 3 3
    //  [2, 6] 2 2
    // Therefore, the answer is 4.
    fmt.Println(countSubarrays([]int{2,6,3})) // 4
    // Example 2:
    // Input: nums = [1,3,7]
    // Output: 5
    // Explanation:
    // The following subarrays have equal bitwise AND and GCD:
    //  Subarray Bitwise AND GCD
    //  [1] 1 1
    //  [3] 3 3
    //  [7] 7 7
    //  [1, 3] 1 1
    //  [1, 3, 7] 1 1
    // Therefore, the answer is 5.
    fmt.Println(countSubarrays([]int{1,3,7})) // 5
    // Example 3:
    // Input: nums = [4,4,4]
    // Output: 6
    // Explanation:
    // Since all elements are equal, every subarray has bitwise AND and GCD equal to 4. Therefore, the answer is 6.
    fmt.Println(countSubarrays([]int{4,4,4})) // 6

    fmt.Println(countSubarrays([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(countSubarrays([]int{9,8,7,6,5,4,3,2,1})) // 9

    fmt.Println(countSubarrays1([]int{2,6,3})) // 4
    fmt.Println(countSubarrays1([]int{1,3,7})) // 5
    fmt.Println(countSubarrays1([]int{4,4,4})) // 6
    fmt.Println(countSubarrays1([]int{1,2,3,4,5,6,7,8,9})) // 9
    fmt.Println(countSubarrays1([]int{9,8,7,6,5,4,3,2,1})) // 9
}