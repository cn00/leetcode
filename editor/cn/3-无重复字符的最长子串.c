/**
给定一个字符串 s ，请你找出其中不含有重复字符的 最长子串 的长度。 

 

 示例 1: 

 
输入: s = "abcabcbb"
输出: 3 
解释: 因为无重复字符的最长子串是 "abc"，所以其长度为 3。
 

 示例 2: 

 
输入: s = "bbbbb"
输出: 1
解释: 因为无重复字符的最长子串是 "b"，所以其长度为 1。
 

 示例 3: 

 
输入: s = "pwwkew"
输出: 3
解释: 因为无重复字符的最长子串是 "wke"，所以其长度为 3。
     请注意，你的答案必须是 子串 的长度，"pwke" 是一个子序列，不是子串。
 

 

 提示： 

 
 0 <= s.length <= 5 * 10⁴ 
 s 由英文字母、数字、符号和空格组成 
 

 Related Topics 哈希表 字符串 滑动窗口 👍 8020 👎 0

*/
//leetcode submit region begin(Prohibit modification and deletion)
int lengthOfLongestSubstring(char * s){
    char f[32]; // 256=32*8
    char* h = s;
    char* p = h;
    char c = 0;
    char b = 0;
    int m = 0;
    int n = 0;
    int step = 1;
    // while(*(++p) != *s && *p!=0)++step;
    // printf("step:%d\n", step);
    memset((void*)f, 0, 32);
    p = s;
    while(*p != 0){
        c = *p;
        b = 0x1 << (int)(c%8);
        if(f[c/8]&b){
            h += step;
            n = (p-h) + 1;
            if(n>m)m=n;
            p = h;
            memset((void*)f, 0, 32);
            // printf("\n");
        }else{
            // printf("%c:%-3d-%04x\t", c, c, b);
            f[c/8] |= b;
            ++p;
        }
    }
    n = (p-h);
    if(n>m)m=n;
    return m;
}
//leetcode submit region end(Prohibit modification and deletion)
