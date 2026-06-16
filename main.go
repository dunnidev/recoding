// // // // package main

// // // // import "fmt"

// // // // func chunk(s []int, size int) [][]int {
// // // // 	if size <= 0 {
// // // // 		return nil
// // // // 	}
// // // // 	var result [][]int
// // // // 	for i := 0; i < len(s); i += size {
// // // // 		end := min(i+size, len(s))
// // // // 		result = append(result, s[i:end])
// // // // 	}
// // // // 	return result
// // // // }

// // // // func main() {
// // // // 	fmt.Println(chunk([]int{1, 2, 3, 6, 4, 5}, 2)) // [[1 2] [3 4] [5]]
// // // // 	fmt.Println(chunk([]int{1, 2, 3, 4}, 2))    // [[1 2] [3 4]]
// // // // 	fmt.Println(chunk([]int{}, 3))              // []
// // // // 	fmt.Println(chunk([]int{1, 2, 3}, 0))       // []
// // // // }


// // // package main

// // // import (
// // // 	"fmt"
// // // 	"sort"
// // // 	"strings"
// // // )

// // // func groupAnagrams(words []string) [][]string {
// // // 	groups := make(map[string][]string)
// // // 	for _, w := range words {
// // // 		key := strings.Split(w, "")
// // // 		sort.Strings(key)
// // // 		k := strings.Join(key, "")
// // // 		groups[k] = append(groups[k], w)
// // // 	}

// // // 	result := make([][]string, 0, len(groups))
// // // 	for _, g := range groups {
// // // 		result = append(result, g)
// // // 	}
// // // 	return result
// // // }

// // // func main() {
// // // 	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
// // // }




// // package main

// // import (
// // 	"fmt"
// // 	"regexp"
// // )

// // func fixEllipsis(s string) string {
// // 	spaces := regexp.MustCompile(`\s*\.\.\.`)
// // 	return spaces.ReplaceAllString(s, "...")
// // }

// // func main() {
// // 	tex := "wait ... now   ...      text ...   "
// // 	fmt.Println(fixEllipsis(tex))
// // }


// package main

// import (
// 	"fmt"
// )

// func main() {
// 	tex := []string{"hello", "(hex)", "30", "(up)", "world"}
// 	fmt.Println(stripTags(tex))

// }

// func stripTags(words []string) []string {
// 	var result []string
// 	for _, word := range words {
// 		switch word {
// 		case "(hex)", "(up)", "(cap)", "(low)", "(bin)":
// 			continue
// 		default:
// 			result = append(result, word)

// 		}
// 	}
// 	return result
// }




// package main

// import (
// 	"fmt"
// )

// func main() {
// 	fmt.Println(caesarCipher("Hello, World!", 3))
// }

// func caesarCipher(s string, shift int) string {
// 	new := ""

// 	for _, char := range s {
// 		switch {
// 		case char >= 'a' && char <= 'z':
// 			x := 'a' + (char-'a'+rune(shift))%26
// 			new = new + string(x)
// 		case char >= 'A' && char <= 'Z':
// 			x := 'A' + (char-'A'+rune(shift))%26
// 			new = new + string(x)
// 		default:
// 			new = new + string(char)

// 		}

// 	}
// 	return new
// }


// package main

// import (
// 	"fmt"
// 	"sort"
// 	"strings"
// )

// func groupAnagrams(words []string) [][]string {
// 	groups := make(map[string][]string)
// 	for _, w := range words {
// 		key := strings.Split(w, "")
// 		sort.Strings(key)
// 		k := strings.Join(key, "")
// 		groups[k] = append(groups[k], w)
// 	}

// 	result := make([][]string, 0, len(groups))
// 	for _, g := range groups {
// 		result = append(result, g)
// 	}
// 	return result
// }

// func main() {
// 	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}))
// }

// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func splitPunctuation(s string) []string {
// 	puncs := ",.?!;:"
// 	idx := strings.IndexAny(s, puncs)
// 	if idx == -1 {
// 		return []string{s}
// 	}
// 	rest := strings.TrimLeft(s[idx:], puncs)
// 	return append([]string{s[:idx], s[idx : len(s)-len(rest)]}, splitPunctuation(rest)...)
// }

// func main() {
// 	fmt.Println(splitPunctuation("hello,"))      // [hello ,]
// 	fmt.Println(splitPunctuation("hello..."))    // [hello ...]
// 	fmt.Println(splitPunctuation("hello,world")) // [hello , world]
// }


// package main

// import (
// 	"fmt"
// 	"regexp"
// )

// var ellipsisRe = regexp.MustCompile(`\s+\.\.\.`)

// func fixEllipsis(s string) string {
// 	return ellipsisRe.ReplaceAllString(s, "...")
// }

// func main() {
// 	fmt.Println(fixEllipsis("wait ... now"))      // wait... now
// 	fmt.Println(fixEllipsis("wait    ...   now")) // wait...   now
// 	fmt.Println(fixEllipsis("wait...now"))        // wait...now
// }



// Write a function that separates punctuation from words

// "hello," → ["hello", ","]
package main

import (
	"fmt"
)

func main() {
	fmt.Println(splitPunc("Hello!sjf,aih:di"))
}

func splitPunc(s string) []string {
	arr := []string{}
	var result string

	for _, i := range s {
		if i == ',' || i == '.' || i == '?' || i == '!' || i == ':' || i == ';' {
			if result != "" {
				arr = append(arr, result)
				result = ""
			}
			arr = append(arr, string(i))
		} else {
			result = result + string(i)
		}
	}
	if result != "" {
		arr = append(arr, result)
	}
	return arr
}
