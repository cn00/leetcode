/**
/**
给你一个字符串 s，找到 s 中最长的回文子串。



 示例 1：


输入：s = "babad"
输出："bab"
解释："aba" 同样是符合题意的答案。


 示例 2：


输入：s = "cbbd"
输出："bb"




 提示：


 1 <= s.length <= 1000
 s 仅由数字和英文字母组成

 Related Topics 字符串 动态规划 👍 5449 👎 0

*/

package main

import "fmt"

func main() {
	// "cdbbd" i=2 2:3 1:4
	// "dbabd" i=2 2:2 1:3 0:4
	//fmt.Println(longestPalindrome("cdbbd"))
	fmt.Println(longestPalindrome("aaaaa"))
}

//leetcode submit region begin(Prohibit modification and deletion)
func longestPalindrome(s string) (sb string) {
	ml, mr := 0, 0
	for i := 0; i < len(s); {
		l, r := i, i
		for ; r < len(s)-1 && s[r] == s[r+1]; r++ {
		}
		i = r + 1
		for l > 0 && r < len(s)-1 && s[l-1] == s[r+1] {
			l--
			r++
		}
		if r-l > mr-ml {
			mr, ml = r, l
		}
	}
	return s[ml : mr+1]
}

func longestPalindrome2(s string) (sb string) {
	if len(s) <= 1 {
		return s
	}
	mi, mj := 0, -1
	for i := 0; i < len(s); i++ {
		if mj-mi > 2*(len(s)-i) {
			break
		}
		// odd
		for l := 0; i-l >= 0 && i+l < len(s) && s[i-l] == s[i+l]; l++ {
			if 2*l+1 > mj-mi {
				//fmt.Println("odd il:", i, l, mj-mi, s[i-l:i+l+1])
				mi, mj = i-l, i+l
			}
		}
		// event
		for l := 0; i+1-l >= 0 && i+1-l < len(s) && i+l < len(s) && s[i+1-l] == s[i+l]; l++ {
			if 2*l > mj-mi {
				//fmt.Println("event il:", i, l, s[i+1-l:i+l+1])
				mi, mj = i+1-l, i+l
			}
		}

	}
	return s[mi : mj+1]
}

func longestPalindrome1(s string) (sb string) {
	mi, mj := 99, -1
	for i := 0; i < (len(s)); i++ {
		if mj-mi > len(s)-i {
			break
		}
		for j := len(s) - 1; j >= i; j-- {
			half := (j - i + 1) / 2
			for k := 0; k <= half; k++ {
				if k == half {
					//fmt.Println("ij:", i, j, s[i:j+1])
					if j-i > mj-mi {
						mi, mj = i, j
						break
					}
				}
				if s[i+k] != s[j-k] {
					break
				}
			}
		}
	}
	return s[mi : mj+1]
}

//leetcode submit region end(Prohibit modification and deletion)
