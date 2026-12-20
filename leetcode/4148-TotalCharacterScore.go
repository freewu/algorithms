package main

// 4148. Total Character Score
// You are given two strings word and chars, and an integer array limits of the same length as chars.

// For each index i, the first limits[i] occurrences of chars[i] in word each earn 1 point.

// Any further occurrences of chars[i] earn 0 points. Characters of word that are not in chars also earn 0 points.

// Return the total score of word, which is the sum of the points earned by all its characters.

// Example 1:
// Input: word = "aabbc", chars = "abc", limits = [2,1,3]
// Output: 4
// Explanation:
//     Both occurrences of 'a' earn 1 point each.
//     The first occurrence of 'b' earns 1 point, and the second earns 0 points.
//     The only occurrence of 'c' earns 1 point.
// Therefore, the total score is 2 + 1 + 1 = 4.

// Example 2:
// Input: word = "aba", chars = "abc", limits = [1,2,5]
// Output: 2
// Explanation:
//     The first occurrence of 'a' earns 1 point, and the second earns 0 points.
//     The only occurrence of 'b' earns 1 point.
//     'c' does not appear in word, so it earns 0 points.
// Therefore, the total score is 1 + 1 + 0 = 2.

// Example 3:
// Input: word = "leetcode", chars = "etc", limits = [2,1,2]
// Output: 4
// Explanation:
//     The first 2 occurrences of 'e' earn 1 point each, and the third earns 0 points.
//     The only occurrence of 't' earns 1 point.
//     The only occurrence of 'c' earns 1 point.
//     The remaining characters ('l', 'o', 'd') are not in chars, so they earn 0 points.
// Therefore, the total score is 2 + 1 + 1 = 4.

// Constraints:
//     1 <= word.length <= 100
//     1 <= chars.length == limits.length <= 26
//     1 <= limits[i] <= 100
//     word and chars consist of lowercase English letters.
//     All characters in chars are unique.

import "fmt"

func calculateScore(word, chars string, limits []int) int {
    res, count := 0, make([]int, 26)
    for _, v := range word {
        count[v - 'a']++
    }
    for i, limit := range limits {
        res += min(count[chars[i]-'a'], limit)
    }
    return res
}

func calculateScore1(word string, chars string, limits []int) int {
    res := 0
    for i := 0; i < len(chars); i++ {
        count := 0
        for j := 0; j < len(word); j++ {
            if word[j] == chars[i] {
                count++
            }
        }
        res += min(count, limits[i])
    }
    return res
}

func main() {
    // Example 1:
    // Input: word = "aabbc", chars = "abc", limits = [2,1,3]
    // Output: 4
    // Explanation:
    //     Both occurrences of 'a' earn 1 point each.
    //     The first occurrence of 'b' earns 1 point, and the second earns 0 points.
    //     The only occurrence of 'c' earns 1 point.
    // Therefore, the total score is 2 + 1 + 1 = 4.
    fmt.Println(calculateScore("aabbc", "abc", []int{2,1,3})) // 4 
    // Example 2:
    // Input: word = "aba", chars = "abc", limits = [1,2,5]
    // Output: 2
    // Explanation:
    //     The first occurrence of 'a' earns 1 point, and the second earns 0 points.
    //     The only occurrence of 'b' earns 1 point.
    //     'c' does not appear in word, so it earns 0 points.
    // Therefore, the total score is 1 + 1 + 0 = 2.
    fmt.Println(calculateScore("aba", "abc", []int{1,2,5})) // 2
    // Example 3:
    // Input: word = "leetcode", chars = "etc", limits = [2,1,2]
    // Output: 4
    // Explanation:
    //     The first 2 occurrences of 'e' earn 1 point each, and the third earns 0 points.
    //     The only occurrence of 't' earns 1 point.
    //     The only occurrence of 'c' earns 1 point.
    //     The remaining characters ('l', 'o', 'd') are not in chars, so they earn 0 points.
    // Therefore, the total score is 2 + 1 + 1 = 4.
    fmt.Println(calculateScore("leetcode", "etc", []int{2,1,2})) // 4 

    fmt.Println(calculateScore("leetcode", "abc", []int{2,1,2})) // 1
    fmt.Println(calculateScore("bluefrog", "abc", []int{2,1,2})) // 1 
    fmt.Println(calculateScore("freewu", "abc", []int{2,1,2})) // 0

    fmt.Println(calculateScore1("aabbc", "abc", []int{2,1,3})) // 4 
    fmt.Println(calculateScore1("aba", "abc", []int{1,2,5})) // 2
    fmt.Println(calculateScore1("leetcode", "etc", []int{2,1,2})) // 4 
    fmt.Println(calculateScore1("leetcode", "abc", []int{2,1,2})) // 1
    fmt.Println(calculateScore1("bluefrog", "abc", []int{2,1,2})) // 1 
    fmt.Println(calculateScore1("freewu", "abc", []int{2,1,2})) // 0
}