package main

// 4131. Decrypt the Message
// You are given a string s representing an encrypted message consisting of one or more tokens.

// Each token consists of lowercase English letters, followed by '#' and an integer representing its encryption key. 
// The tokens are separated by single spaces.

// To decrypt a token, shift each letter backward by the number of positions specified by its key. 
// The alphabet wraps around, so shifting 'a' backward by one position produces 'z'.

// Return the decrypted message, with the keys removed and the decrypted words in their original order, separated by single spaces.

// Example 1:
// Input: s = "abc#1"
// Output: "zab"
// Explanation:
//     The token "abc#1" has a key of 1, so each letter is shifted backward by one position.
//     The letter 'a' wraps around to 'z', while 'b' and 'c' become 'a' and 'b', respectively.
//     Thus, the decrypted message is "zab".

// Example 2:
// Input: s = "az#2 bcd#27"
// Output: "yx abc"
// Explanation:
//     The token "az#2" has a key of 2, so its letters are shifted backward by two positions, becoming "yx".
//     The token "bcd#27" has a key of 27, which is equivalent to shifting backward by one position. Its letters become "abc".
//     Thus, the decrypted message is "yx abc".

// Constraints:
//     1 <= s.length <= 10^{5}
//     s consists of lowercase English letters, '#', digits, and spaces.
//     Tokens are separated by exactly one space, with no leading or trailing spaces.
//     Each token contains one or more lowercase English letters, followed by '#' and an integer in the range [1, 10^{9}] without leading zeros.

import "fmt"
import "strings"

func decryptMessage(s string) string {
    var res strings.Builder
    res.Grow(len(s))
    for i := 0; i < len(s); {
        start := i
        for s[i] != '#' {
            i++
        }
        end := i
        i++
        key := 0
        for i < len(s) && s[i] != ' ' {
            key = key*10 + int(s[i]-'0')
            i++
        }
        shift := byte(key % 26)
        for j := start; j < end; j++ {
            c := s[j] - shift
            if c < 'a' {
                c += 26
            }
            res.WriteByte(c)
        }
        if i < len(s) {
            res.WriteByte(' ')
            i++
        }
    }
    return res.String()
}

func main() {
    // Example 1:
    // Input: s = "abc#1"
    // Output: "zab"
    // Explanation:
    //     The token "abc#1" has a key of 1, so each letter is shifted backward by one position.
    //     The letter 'a' wraps around to 'z', while 'b' and 'c' become 'a' and 'b', respectively.
    //     Thus, the decrypted message is "zab".
    fmt.Println(decryptMessage("abc#1")) // zab
    // Example 2:
    // Input: s = "az#2 bcd#27"
    // Output: "yx abc"
    // Explanation:
    //     The token "az#2" has a key of 2, so its letters are shifted backward by two positions, becoming "yx".
    //     The token "bcd#27" has a key of 27, which is equivalent to shifting backward by one position. Its letters become "abc".
    //     Thus, the decrypted message is "yx abc".
    fmt.Println(decryptMessage("az#2 bcd#27")) // yx abc

    fmt.Println(decryptMessage("bluefrog#1")) // aktdeqnf
    fmt.Println(decryptMessage("leetcode#1")) // kddsbncd
    fmt.Println(decryptMessage("freewu#1")) // eqddvt
}