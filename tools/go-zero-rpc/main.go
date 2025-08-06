package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var (
	proto   = flag.String("proto", "", "proto file path")
	goOut   = flag.String("go_out", ".", "go output path")
	grpcOut = flag.String("grpc_out", ".", "grpc output path")
	zrpcOut = flag.String("zrpc_out", "", "zrpc output path")
	style   = flag.String("style", "go_zero", "code style")
	tempDir = "temp_proto"
)

func main() {
	flag.Parse()

	if *proto == "" {
		fmt.Println("Please provide proto file path")
		return
	}

	// 创建临时目录
	err := os.MkdirAll(tempDir, 0755)
	if err != nil {
		fmt.Printf("Failed to create temp directory: %v\n", err)
		return
	}
	// defer os.RemoveAll(tempDir)

	// 复制目标proto文件到临时目录
	protoName := filepath.Base(*proto)
	tempProtoPath := filepath.Join(tempDir, protoName)
	err = copyFile(*proto, tempProtoPath)
	if err != nil {
		fmt.Printf("Failed to copy proto file: %v\n", err)
		return
	}

	// 处理import并获取import文件列表
	imports, err := processImports(*proto)
	if err != nil {
		fmt.Printf("Failed to process imports: %v\n", err)
		return
	}

	// 复制所有import的proto文件
	for _, imp := range imports {
		srcPath := filepath.Join(filepath.Dir(*proto), imp)
		dstPath := filepath.Join(tempDir, imp)
		err = copyFile(srcPath, dstPath)
		if err != nil {
			fmt.Printf("Failed to copy import file %s: %v\n", imp, err)
			return
		}
	}

	// 合并所有proto文件内容到主文件
	err = mergeProtoFiles(tempProtoPath, imports)
	if err != nil {
		fmt.Printf("Failed to merge proto files: %v\n", err)
		return
	}

	args := []string{"rpc", "protoc", tempProtoPath, "--style", *style,
		"--go_out", *goOut, "--go-grpc_out", *grpcOut, "--zrpc_out", *zrpcOut}

	cmd := exec.Command("goctl", args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		fmt.Printf("Failed to run goctl command: %v\n", err)
		return
	}
}

// processImports 处理proto文件中的import语句
func processImports(protoPath string) ([]string, error) {
	content, err := os.ReadFile(protoPath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	var imports []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "import") {
			// 提取import路径
			parts := strings.Split(line, "\"")
			if len(parts) >= 2 {
				imports = append(imports, parts[1])
			}
		}
	}

	return imports, nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	// 创建目标文件的目录
	err := os.MkdirAll(filepath.Dir(dst), 0755)
	if err != nil {
		return err
	}

	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	return err
}

// MessageData 存储消息定义及其使用情况
type MessageData struct {
	Content string // 完整的消息定义，包括注释
	Used    bool   // 标记此消息是否被使用
}

// findMessageDefinition 从内容中提取完整的消息定义
func findMessageDefinition(lines []string, startIndex int) (string, int) {
	var messageLines []string
	braceCount := 0
	i := startIndex

	// 收集消息定义前的注释
	for j := startIndex - 1; j >= 0; j-- {
		if strings.TrimSpace(lines[j]) == "" {
			break
		}
		if strings.HasPrefix(strings.TrimSpace(lines[j]), "//") {
			messageLines = append([]string{lines[j]}, messageLines...)
		}
	}

	// 收集消息定义
	for ; i < len(lines); i++ {
		line := lines[i]
		messageLines = append(messageLines, line)

		if strings.Contains(line, "{") {
			braceCount++
		}
		if strings.Contains(line, "}") {
			braceCount--
			if braceCount == 0 {
				break
			}
		}
	}

	return strings.Join(messageLines, "\n"), i
}

// mergeProtoFiles 合并所有proto文件内容到主文件
func mergeProtoFiles(mainProtoPath string, imports []string) error {
	// 读取主proto文件
	mainContent, err := os.ReadFile(mainProtoPath)
	if err != nil {
		return err
	}

	// 从导入文件中收集所有消息定义
	messages := make(map[string]*MessageData)
	for _, imp := range imports {
		impPath := filepath.Join(filepath.Dir(mainProtoPath), imp)
		impContent, err := os.ReadFile(impPath)
		if err != nil {
			return fmt.Errorf("failed to read import file %s: %v", imp, err)
		}

		lines := strings.Split(string(impContent), "\n")
		for i := 0; i < len(lines); i++ {
			line := strings.TrimSpace(lines[i])
			if strings.HasPrefix(line, "message ") {
				msgName := strings.Fields(line)[1]
				content, newIndex := findMessageDefinition(lines, i)
				messages[msgName] = &MessageData{
					Content: content,
					Used:    false,
				}
				i = newIndex
			}
		}
	}

	// 分析主文件中使用的消息并生成最终内容
	mainLines := strings.Split(string(mainContent), "\n")
	var finalContent []string
	var lastImportIndex = -1

	// 第一遍：找到最后一个import语句的位置并标记使用的消息
	for i, line := range mainLines {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "import") {
			lastImportIndex = i
		}

		for msgName := range messages {
			if strings.Contains(line, " "+msgName+" ") ||
				strings.Contains(line, " "+msgName+"{") {
				messages[msgName].Used = true
			}
		}
	}

	// 第二遍：构建最终文件内容，跳过import语句
	for i, line := range mainLines {
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "import") {
			// 在最后一个import语句位置插入使用到的消息定义
			if i == lastImportIndex {
				finalContent = append(finalContent, "")
				for _, msg := range messages {
					if msg.Used {
						finalContent = append(finalContent, msg.Content)
						finalContent = append(finalContent, "")
					}
				}
			}
			// 跳过import语句
			continue
		}
		finalContent = append(finalContent, line)
	}

	// 写回文件
	return os.WriteFile(mainProtoPath, []byte(strings.Join(finalContent, "\n")), 0644)
}
