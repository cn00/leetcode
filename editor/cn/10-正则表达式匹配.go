/**
给你一个字符串 s 和一个字符规律 p，请你来实现一个支持 '.' 和 '*' 的正则表达式匹配。


 '.' 匹配任意单个字符
 '*' 匹配零个或多个前面的那一个元素


 所谓匹配，是要涵盖 整个 字符串 s的，而不是部分字符串。


 示例 1：


输入：s = "aa", p = "a"
输出：false
解释："a" 无法匹配 "aa" 整个字符串。


 示例 2:


输入：s = "aa", p = "a*"
输出：true
解释：因为 '*' 代表可以匹配零个或多个前面的那一个元素, 在这里前面的元素就是 'a'。因此，字符串 "aa" 可被视为 'a' 重复了一次。


 示例 3：


输入：s = "ab", p = ".*"
输出：true
解释：".*" 表示可匹配零个或多个（'*'）任意字符（'.'）。




 提示：


 1 <= s.length <= 20
 1 <= p.length <= 30
 s 只包含从 a-z 的小写字母。
 p 只包含从 a-z 的小写字母，以及字符 . 和 *。
 保证每次出现字符 * 时，前面都匹配到有效的字符

 Related Topics 递归 字符串 动态规划 👍 3087 👎 0

*/
package main

import "fmt"

//leetcode submit region begin(Prohibit modification and deletion)

//    a.*b*c*d  aaaaabc
// ss_addbbddd_aaaaaabc
func isMatch(s string, p string) (b bool) {

	charMatch := func(si, pi int) (b bool) {
		if s[si] == p[pi] || p[pi] == '.' || p[pi] == '*' && s[si] == s[si-1] {
			b = true
		}
		println(fmt.Sprintf("charMatch %v %d %d %c %c", b, si, pi, s[si], p[pi]))
		return
	}
	for si := 0; si < len(s); { //s
		i := si
		for pi := 0; pi < len(p); {
			if pi == len(p)-1 {
				fmt.Sprintln("match:", s[si:i+1])
				return true
			}
			if charMatch(i, pi) {
				if p[pi] == '*' {
					i++
					if charMatch(i, pi+1) {
						pi++
					}
				} else { // 前一个模式字符
					pi++
					i++
				}
			} else {
				pi = 0
				si++
				println("si", si)
				break
			}
		}
	}
	return
}

//leetcode submit region end(Prohibit modification and deletion)

func main() {
	s := "ss_addbbdddaaaaaabc"
	p := "a.*b*d*da*bc"
	println(s, '\n', p, isMatch(s, p))
}
