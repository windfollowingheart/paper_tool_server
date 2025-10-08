package main

// import (
// 	"fmt"
// 	"os"
// 	"regexp"
// )

// // extractKeyContent 从文本中提取所有<key>标签内的内容
// func extractKeyContent(text string, key string) []string {
// 	// 正则表达式模式：匹配<key>和</key>之间的内容
// 	// (?s) 启用单行模式，让。可以匹配换行符
// 	// (.*?) 非贪婪匹配，确保只匹配到第一个</key>
// 	pattern := "(?s)<" + key + ">(.*?)</" + key + ">"
// 	// 编译正则表达式
// 	re := regexp.MustCompile(pattern)
// 	// 查找所有匹配项，返回捕获组内容
// 	matches := re.FindAllStringSubmatch(text, -1)
// 	// 提取捕获组中的内容（索引 1 对应第一个捕获组）
// 	var results []string
// 	for _, match := range matches {
// 		if len(match) > 1 {
// 			results = append(results, match[1])
// 		}
// 	}
// 	return results
// }
// func main() {
// 	// 测试文本，包含多个<key>标签，部分跨多行
// 	// testText := "<key>user1</key> <key> user2 </key> 普通文本内容 <key>user3</key> <key>user4<sub>detail</sub></key>"
// 	file_path := "/Users/bytedance/Desktop/test/paper_tool_server/review_result.json"
// 	file_content, err := os.ReadFile(file_path)
// 	if err != nil {
// 		fmt.Println("读取文件失败:", err)
// 		return
// 	}
// 	// 提取标签内容
// 	contents := extractKeyContent(string(file_content), "cites")
// 	// 输出结果
// 	fmt.Println(" 提取到的<key>标签内容：")
// 	for i, content := range contents {
// 		fmt.Printf("第 % d 个: % q\n", i+1, content)
// 	}
// }
