package main

// 4143. Minimum Moves to Reach Target With a Pawn
// You are given two integer arrays start and target, where start = [startRow, startCol] represents the pawn's starting position, and target = [targetRow, targetCol] represents the target cell on an 8 × 8 chessboard.

// Rows are numbered from 1 to 8 from bottom to top, and columns are numbered from 1 to 8 from left to right.

// The board contains no other pieces.

// The pawn starts at (startRow, startCol) and must reach (targetRow, targetCol) using the following rules:
//     1. The pawn can only move forward, meaning its row number increases.
//     2. The pawn moves forward in the same column. 
//        On its first move, if startRow == 2, it can move forward by one or two rows; 
//        otherwise, it moves forward by exactly one row.
//     3. A pawn cannot move diagonally.
//     4. When the pawn reaches the 8th row, it is immediately promoted to one of a Rook, Knight, Bishop, or Queen of the player's choice.

// The promoted pieces move in the following ways:
// <img alt="Rook" src="https://assets.leetcode.com/uploads/2026/09/13/image-20260914083058-2.png" style="width: 300px; height: 300px;">
// Rook moves
// <img alt="Knight" src="https://assets.leetcode.com/uploads/2026/09/13/image-20260914082957-1.png" style="width: 300px; height: 300px;">
// Knight moves
// <img alt="Bishop" src="https://assets.leetcode.com/uploads/2026/09/13/image-20260914083155-3.png" style="width: 300px; height: 300px;">
// Bishop moves
// <img alt="Queen" src="https://assets.leetcode.com/uploads/2026/09/13/image-20260914083229-5.png" style="width: 300px; height: 300px;">
// Queen moves
// Return the minimum number of moves to reach the target cell.

// Example 1:
// Input: start = [2,1], target = [6,2]
// Output: 6
// Explanation:
//     Since startRow = 2, the pawn can move forward by two rows on its first move.
//     It takes 5 pawn moves to reach row 8: [2, 1] -> [4, 1] -> [5, 1] -> [6, 1] -> [7, 1] -> [8, 1].
//     The optimal choice is to promote the pawn to a Knight.
//     The Knight can then move from [8, 1] to [6, 2] in 1 move.
//     Thus, the answer is 6.

// Example 2:
// Input: start = [7,4], target = [2,8]
// Output: 3
// Explanation:
//     The pawn starts at row 7, so it needs 1 move to reach row 8.
//     The optimal choice is to promote the pawn to a Queen.
//     The Queen can reach [2, 8] from [8, 4] in 2 moves: [8, 4] -> [8, 8] -> [2, 8].
//     Thus, the answer is 3.

// Example 3:
// Input: start = [8,5], target = [6,3]
// Output: 1
// Explanation:
//     Since the pawn is already on row 8, it can be promoted without using a move.
//     The optimal choice is to promote the pawn to a Bishop.
//     The Bishop can move from [8, 5] to [6, 3] in 1 move.
//     Thus, the answer is 1.

// Example 4:
// Input: start = [3,4], target = [6,4]
// Output: 3
// Explanation:
//     Since the target is in the same column and ahead of the pawn, no promotion is needed.
//     The pawn can move directly from row 3 to row 6 in 3 moves.
//     Thus, the answer is 3.

// Constraints:
//     start = [startRow, startCol]
//     target = [targetRow, targetCol]
//     2 <= startRow <= 8
//     1 <= startCol, targetRow, targetCol <= 8

import "fmt"

func minMoves(start []int, target []int) int {
    startRow, startCol, targetRow, targetCol := start[0], start[1], target[0], target[1]
    pawnStepsUpward := func(fromRow, toRow int) int {
        distance := toRow - fromRow
        doubleStepAvailable := fromRow == 2 && distance >= 2
        if doubleStepAvailable {
            return distance - 1
        }
        return distance
    }
    promotedPieceSteps := func(rowGap, columnGap int) int {
        if rowGap == 0 && columnGap == 0 {
            return 0
        }
        knightOne := (rowGap == 1 && columnGap == 2) || (rowGap == 2 && columnGap == 1)
        if knightOne {
            return 1
        }
        queenOne := rowGap == 0 || columnGap == 0 || rowGap == columnGap
        if queenOne {
            return 1
        }
        return 2
    }
    abs := func(x int) int { if x < 0 { return -x; }; return x; }
    climbToPromotion := pawnStepsUpward(startRow, 8)
    rowGap := 8 - targetRow
    colGap := abs(startCol - targetCol)
    res := climbToPromotion + promotedPieceSteps(rowGap, colGap)
    sameCol := startCol == targetCol
    targetAhead := targetRow >= startRow
    walkStraightUp := 1 << 31
    if sameCol && targetAhead {
        walkStraightUp = pawnStepsUpward(startRow, targetRow)
    }
    if walkStraightUp < res {
        res = walkStraightUp
    }
    return res
}

func main() {
    // Example 1:
    // Input: start = [2,1], target = [6,2]
    // Output: 6
    // Explanation:
    //     Since startRow = 2, the pawn can move forward by two rows on its first move.
    //     It takes 5 pawn moves to reach row 8: [2, 1] -> [4, 1] -> [5, 1] -> [6, 1] -> [7, 1] -> [8, 1].
    //     The optimal choice is to promote the pawn to a Knight.
    //     The Knight can then move from [8, 1] to [6, 2] in 1 move.
    //     Thus, the answer is 6.
    fmt.Println(minMoves([]int{2,1}, []int{6,2})) // 6
    // Example 2:
    // Input: start = [7,4], target = [2,8]
    // Output: 3
    // Explanation:
    //     The pawn starts at row 7, so it needs 1 move to reach row 8.
    //     The optimal choice is to promote the pawn to a Queen.
    //     The Queen can reach [2, 8] from [8, 4] in 2 moves: [8, 4] -> [8, 8] -> [2, 8].
    //     Thus, the answer is 3.
    fmt.Println(minMoves([]int{7,4}, []int{2,8})) // 3
    // Example 3:
    // Input: start = [8,5], target = [6,3]
    // Output: 1
    // Explanation:
    //     Since the pawn is already on row 8, it can be promoted without using a move.
    //     The optimal choice is to promote the pawn to a Bishop.
    //     The Bishop can move from [8, 5] to [6, 3] in 1 move.
    //     Thus, the answer is 1.
    fmt.Println(minMoves([]int{8,5}, []int{6,3})) // 1
    // Example 4:
    // Input: start = [3,4], target = [6,4]
    // Output: 3
    // Explanation:
    //     Since the target is in the same column and ahead of the pawn, no promotion is needed.
    //     The pawn can move directly from row 3 to row 6 in 3 moves.
    //     Thus, the answer is 3.
    fmt.Println(minMoves([]int{3,4}, []int{6,4})) // 3
}