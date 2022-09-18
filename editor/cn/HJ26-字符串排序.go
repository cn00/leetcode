//编写一个程序，将输入字符串中的字符按如下规则排序。
//
// 规则 1 ：英文字母从 A 到 Z 排列，不区分大小写。
//
// 如，输入： Type 输出： epTy
//
// 规则 2 ：同一个英文字母的大小写同时存在时，按照输入顺序排列。
//
// 如，输入： BabA 输出： aABb
//
// 规则 3 ：非英文字母的其它字符保持原来的位置。
//
// 如，输入： By?e 输出： Be?y
// 数据范围：输入的字符串长度满足
//
// Related Topics 字符串 排序
//示例:
//输入:A Famous Saying: Much Ado About Nothing (2012/8).
//输出:A aaAAbc dFgghh: iimM nNn oooos Sttuuuy (2012/8).
//

package main

import (
	"bufio"
	"fmt"
	"os"
)

func isLetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}
func Sort(s string) (ss string) {
	b := []byte(s)
	compare := func(i, j int) int {
		//return b[j]<b[i]
		if isLetter(b[i]) {
			if b[i] >= 'A' && b[i] <= 'Z' {
				if b[j] >= 'A' && b[j] <= 'Z' {
					return int(b[i]) - int(b[j])
				}
				if b[j] >= 'a' && b[j] <= 'z' {
					return int(b[i]|0x20) - int(b[j])
				}
			} else if b[i] >= 'a' && b[i] <= 'z' {
				if b[j] >= 'A' && b[j] <= 'Z' {
					return int(b[i]) - int(b[j]|0x20)
				}
				if b[j] >= 'a' && b[j] <= 'z' {
					return int(b[i]) - int(b[j])
				}
			} else {
				return 0 // j 不是字母
			}
		} else {
			return -1 // i 不是字母
		}
		return 0
	}
	for i := 0; i < len(b); i++ {
		if isLetter(b[i]) {
			t := i
			for j := i + 1; j < len(b); j++ {
				f := compare(t, j)
				if f > 0 {
					t = j // min
				}
			}
			// keep order of b[i] & B[i]; move b[i] b[i]|0x20 right
			// ..i..k..K..t..
			// ..i..k..t..K..
			// ..i..t..k..K..
			// ..t..i..k..K..
			for k := t; k > i; k-- {
				if isLetter(b[k]) && (b[k] == b[i] || b[k] == b[i]-0x20 || b[k]-0x20 == b[i]) {
					b[k], b[t] = b[t], b[k]
					fmt.Println(i, t, k, string(b))
					t = k
				}
			}
			b[i], b[t] = b[t], b[i]
		}
	}
	fmt.Println(string(b))

	return string(b)
}

func main() {
	fmt.Println("字符串排序")
	sc := bufio.NewScanner(os.Stdin)
	sc.Scan()
	fmt.Println(Sort(sc.Text()))
}
