package main

// 4142. Smallest Balanced Split Queries
// You are given a string s of length n consisting of lowercase English letters, and an array of strings queries, 
// where queries[j] = "c_{j}d_{j}" is a string of two characters with c_{j} <= d_{j}.
//     1. For a query queries[j], only letters that fall in the range from c_{j} to d_{j} inclusive are counted. 
//        Every other letter of s is ignored.

// An index i, where 0 <= i < n - 1, is a balanced split for that query if the number of distinct letters in s[0..i] equals the number of distinct letters in s[i + 1..n - 1].

// Return an integer array ans, where ans[j] is the smallest balanced split for queries[j], or -1 if none exists.

// A substring is a contiguous non-empty sequence of characters within a string.

// Example 1:
// Input: s = "abcba", queries = ["ac","aa","bb","yz"]
// Output: [-1,0,1,0]
// Explanation:
// Ignored letters are shown as _.
//  Query i s[0..i] Left count s[i + 1..n - 1] Right count Answer
//  "ac" 0 "a" 1 "bcba" 3 -1
//  1 "ab" 2 "cba" 3
//  2 "abc" 3 "ba" 2
//  3 "abcb" 3 "a" 1
//  "aa" 0 "a" 1 "___a" 1 0
//  "bb" 1 "_b" 1 "_b_" 1 1
//  "yz" 0 "_" 0 "____" 0 0
// Thus, ans = [-1, 0, 1, 0].

// Example 2:
// Input: s = "aabbc", queries = ["ac","ab","cc","dz"]
// Output: [2,1,-1,0]
// Explanation:
//  Query i s[0..i] Left count s[i + 1..n - 1] Right count Answer
//  "ac" 2 "aab" 2 "bc" 2 2
//  "ab" 1 "aa" 1 "bb_" 1 1
//  "cc" 0 "_" 0 "___c" 1 -1
//  1 "__" 0 "__c" 1
//  2 "___" 0 "_c" 1
//  3 "____" 0 "c" 1
//  "dz" 0 "_" 0 "____" 0 0
// Thus, ans = [2, 1, -1, 0].

// Example 3:
// Input: s = "ab", queries = ["ab","aa","yz"]
// Output: [0,-1,0]
// Explanation:
//  Query i s[0..i] Left count s[i + 1..n - 1] Right count Answer
//  "ab" 0 "a" 1 "b" 1 0
//  "aa" 0 "a" 1 "_" 0 -1
//  "yz" 0 "_" 0 "_" 0 0
// Thus, ans = [0, -1, 0].

// Constraints:
//     2 <= n == s.length <= 10^{5}
//     s consists of lowercase English letters.
//     1 <= queries.length <= 10^{5}
//     queries[j].length == 2
//     queries[j] consists of lowercase English letters.
//     queries[j][0] <= queries[j][1]

import "fmt"
import "math/bits"
import "sort"

func balancedSplits(s string, queries []string) []int {
    n := len(s)
    res, prefix, suffix := make([]int, len(queries)), make([]int, n), make([]int, n + 1)
    prefix[0] = 1 << (s[0] - 'a')
    for i := 1; i < n; i++ {
        // 把集合 prefix[i-1] 与集合 {s[i]-'a'} 合并，得到集合 prefix[i] 
        prefix[i] = prefix[i-1] | 1<<(s[i]-'a')
    }
    for i := n - 1; i >= 0; i-- {
        suffix[i] = suffix[i+1] | 1<<(s[i]-'a')
    }
    memo := [26][26]int{}
    for k, q := range queries {
        l, r := q[0]-'a', q[1]-'a'
        if memo[l][r] == 0 {
            mask := (1<<(r+1) - 1) >> l << l // 由 [l, r] 中的字母组成的集合
            i := sort.Search(n-1, func(i int) bool {
                return bits.OnesCount(uint(prefix[i] & mask)) >= bits.OnesCount(uint(suffix[i+1] & mask))
            })
            if bits.OnesCount(uint(prefix[i] & mask)) > bits.OnesCount(uint(suffix[i+1] & mask)) {
                i = -1
            }
            memo[l][r] = i + 2 // 保证我们保存的是正数
        }
        res[k] = memo[l][r] - 2
    }
    return res
}

func balancedSplits1(s string, queries []string) []int {
    f, l, dp := [26]int{}, [26]int{}, [26][26]int{}
    for i := range s {
        c := s[i] - 'a'
        if f[c] == 0 {
            f[c] = i + 1
        }
        l[c] = i + 1
    }
    for i := 0; i < 26; i++ {
        p := make([]int, 0, 52)
        v := 0
        for j := i; j < 26; j++ {
            if f[j] != 0 {
                p = append(p, f[j], l[j])
                sort.Ints(p)
                m := len(p) / 2
                v = p[m-1] - 1
                if p[m-1] == p[m] {
                    v = -1
                }
            }
            dp[i][j] = v
        }
    }
    res := make([]int, len(queries))
    for i, q := range queries {
        res[i] = dp[q[0]-'a'][q[1]-'a']
    }
    return res
}

func main() {
    // Example 1:
    // Input: s = "abcba", queries = ["ac","aa","bb","yz"]
    // Output: [-1,0,1,0]
    // Explanation:
    // Ignored letters are shown as _.
    //  Query i s[0..i] Left count s[i + 1..n - 1] Right count Answer
    //  "ac" 0 "a" 1 "bcba" 3 -1
    //  1 "ab" 2 "cba" 3
    //  2 "abc" 3 "ba" 2
    //  3 "abcb" 3 "a" 1
    //  "aa" 0 "a" 1 "___a" 1 0
    //  "bb" 1 "_b" 1 "_b_" 1 1
    //  "yz" 0 "_" 0 "____" 0 0
    // Thus, ans = [-1, 0, 1, 0].
    fmt.Println(balancedSplits("abcba", []string{"ac", "aa", "bb", "yz"})) // [-1,0,1,0]
    // Example 2:
    // Input: s = "aabbc", queries = ["ac","ab","cc","dz"]
    // Output: [2,1,-1,0]
    // Explanation:
    //  Query i s[0..i] Left count s[i + 1..n - 1] Right count Answer
    //  "ac" 2 "aab" 2 "bc" 2 2
    //  "ab" 1 "aa" 1 "bb_" 1 1
    //  "cc" 0 "_" 0 "___c" 1 -1
    //  1 "__" 0 "__c" 1
    //  2 "___" 0 "_c" 1
    //  3 "____" 0 "c" 1
    //  "dz" 0 "_" 0 "____" 0 0
    // Thus, ans = [2, 1, -1, 0].
    fmt.Println(balancedSplits("aabbc", []string{"ac", "ab", "cc", "dz"})) // [2,1,-1,0]
    // Example 3:
    // Input: s = "ab", queries = ["ab","aa","yz"]
    // Output: [0,-1,0]
    // Explanation:
    //  Query i s[0..i] Left count s[i + 1..n - 1] Right count Answer
    //  "ab" 0 "a" 1 "b" 1 0
    //  "aa" 0 "a" 1 "_" 0 -1
    //  "yz" 0 "_" 0 "_" 0 0
    // Thus, ans = [0, -1, 0].
    fmt.Println(balancedSplits("ab", []string{"ab", "aa", "yz"})) // [0,-1,0]

    fmt.Println(balancedSplits("bluefrog", []string{"ab", "aa", "yz"})) // [-1 0 0]
    fmt.Println(balancedSplits("leetcode", []string{"ab", "aa", "yz"})) // [0 0 0]
    fmt.Println(balancedSplits("freewu", []string{"ab", "aa", "yz"})) // [0 0 0]

    fmt.Println(balancedSplits1("abcba", []string{"ac", "aa", "bb", "yz"})) // [-1,0,1,0]
    fmt.Println(balancedSplits1("aabbc", []string{"ac", "ab", "cc", "dz"})) // [2,1,-1,0]
    fmt.Println(balancedSplits1("ab", []string{"ab", "aa", "yz"})) // [0,-1,0]
    fmt.Println(balancedSplits1("bluefrog", []string{"ab", "aa", "yz"})) // [-1 0 0]
    fmt.Println(balancedSplits1("leetcode", []string{"ab", "aa", "yz"})) // [0 0 0]
    fmt.Println(balancedSplits1("freewu", []string{"ab", "aa", "yz"})) // [0 0 0]
}