package main

// 4154. Permutation Difference Between Two Strings II
// You are given two strings s and t of the same length, 
// consisting of lowercase English letters, where t is an anagram of s.

// A pairing is valid if every index i of s is paired with exactly one index j of t such that s[i] == t[j], 
// and every index of t is used exactly once.

// The permutation difference of a pairing is the sum of |i - j| over all pairs (i, j), 
// where |i - j| denotes the absolute difference between i and j.

// Return the minimum possible permutation difference among all valid pairings.

// A string t is an anagram of a string s if t can be formed by rearranging the characters of s, 
// using all the original characters exactly once.

// Example 1:
// Input: s = "abc", t = "bac"
// Output: 2
// Explanation:
// Every character occurs exactly once, so only one pairing is possible:
//  Character Indices in s Indices in t Pairs Chosen Cost
//  'a' 0 1 (0, 1) |0 - 1| = 1
//  'b' 1 0 (1, 0) |1 - 0| = 1
//  'c' 2 2 (2, 2) |2 - 2| = 0
// The permutation difference is 1 + 1 + 0 = 2.

// Example 2:
// Input: s = "aab", t = "aba"
// Output: 2
// Explanation:
// The character 'a' occurs twice, so its two occurrences can be paired in two ways. The optimal one is shown below:
//  Character Indices in s Indices in t Pairs Chosen Cost
//  'a' 0, 1 0, 2 (0, 0), (1, 2) |0 - 0| + |1 - 2| = 1
//  'b' 2 1 (2, 1) |2 - 1| = 1
// The minimum permutation difference is 1 + 1 = 2.

// Example 3:
// Input: s = "abba", t = "baab"
// Output: 4
// Explanation:
// Both characters occur twice, so each can be paired in two ways. The optimal one is shown below:
//  Character Indices in s Indices in t Pairs Chosen Cost
//  'a' 0, 3 1, 2 (0, 1), (3, 2) |0 - 1| + |3 - 2| = 2
//  'b' 1, 2 0, 3 (1, 0), (2, 3) |1 - 0| + |2 - 3| = 2
// The minimum permutation difference is 2 + 2 = 4.

// Constraints:
//     1 <= s.length == t.length <= 5 * 10^{5}
//     s and t consist of lowercase English letters.
//     t is an anagram of s.

import "fmt"

// 贡献法
func findPermutationDifference(s, t string) int64 {
    d := [26]int{}
    res, sum := int64(0), 0
    for i, v := range s {
        if d[v-'a'] < 0 {
            sum--
        } else {
            sum++
        }
        d[v-'a']++
        d[t[i]-'a']--
        if d[t[i]-'a'] < 0 {
            sum++
        } else {
            sum--
        }
        res += int64(sum)
    }
    return res
}

func findPermutationDifference1(s string, t string) int64 {
    balance, res, curr := [26]int{}, 0, 0
    for i := range len(s) {
        a, b := s[i]-'a', t[i]-'a'
        curr += 1 | balance[a] >> 63
        balance[a]++
        curr += 1 | -balance[b] >> 63
        balance[b]--
        res += curr
    }
    return int64(res)
}

func main() {
    // Example 1:
    // Input: s = "abc", t = "bac"
    // Output: 2
    // Explanation:
    // Every character occurs exactly once, so only one pairing is possible:
    //  Character Indices in s Indices in t Pairs Chosen Cost
    //  'a' 0 1 (0, 1) |0 - 1| = 1
    //  'b' 1 0 (1, 0) |1 - 0| = 1
    //  'c' 2 2 (2, 2) |2 - 2| = 0
    // The permutation difference is 1 + 1 + 0 = 2.
    fmt.Println(findPermutationDifference("abc", "bac")) // 2 
    // Example 2:
    // Input: s = "aab", t = "aba"
    // Output: 2
    // Explanation:
    // The character 'a' occurs twice, so its two occurrences can be paired in two ways. The optimal one is shown below:
    //  Character Indices in s Indices in t Pairs Chosen Cost
    //  'a' 0, 1 0, 2 (0, 0), (1, 2) |0 - 0| + |1 - 2| = 1
    //  'b' 2 1 (2, 1) |2 - 1| = 1
    // The minimum permutation difference is 1 + 1 = 2.
    fmt.Println(findPermutationDifference("aab", "aba")) // 2 
    // Example 3:
    // Input: s = "abba", t = "baab"
    // Output: 4
    // Explanation:
    // Both characters occur twice, so each can be paired in two ways. The optimal one is shown below:
    //  Character Indices in s Indices in t Pairs Chosen Cost
    //  'a' 0, 3 1, 2 (0, 1), (3, 2) |0 - 1| + |3 - 2| = 2
    //  'b' 1, 2 0, 3 (1, 0), (2, 3) |1 - 0| + |2 - 3| = 2
    // The minimum permutation difference is 2 + 2 = 4.
    fmt.Println(findPermutationDifference("abba", "baab")) // 4

    fmt.Println(findPermutationDifference("bluefrog", "leetcode")) // 44
    fmt.Println(findPermutationDifference("leetcode", "bluefrog")) // 44
}