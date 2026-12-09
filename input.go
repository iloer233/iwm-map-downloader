package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

var scanner = bufio.NewScanner(os.Stdin)

func readLine() (string, error) {
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}

	return scanner.Text(), nil
}

var mapcodePattern = regexp.MustCompile(`^[A-Za-z1-9]{8}$`)

func validateMapcode(mapcode string) error {
	if len(mapcode) == 0 {
		return fmt.Errorf("地图码不能为空")
	}

	if !mapcodePattern.MatchString(mapcode) {
		return fmt.Errorf("地图码格式错误")
	}

	return nil
}

func promptConfirm(question string, defaultYes bool) (bool, error) {
	for {
		fmt.Print(question)
		line, err := readLine()
		if err != nil {
			return false, fmt.Errorf("输入不合法: %w", err)
		}

		switch strings.ToLower(strings.TrimSpace(line)) {
		case "":
			return defaultYes, nil
		case "y", "yes", "是":
			return true, nil
		case "n", "no", "否":
			return false, nil
		default:
			fmt.Println("请输入 y 或 n")
		}
	}
}

func validateDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("保存目录无法访问: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("保存路径不是目录: %s", dir)
	}

	return nil
}

func chooseSaveDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("获取当前目录失败: %w", err)
	}

	iwmDir, iwmErr := iwmMapDir()
	if iwmErr == nil {
		iwmErr = validateDir(iwmDir)
	}

	fmt.Println("请选择保存位置: ")
	fmt.Printf("  1) 当前目录 (%s)\n", cwd)
	if iwmErr == nil {
		fmt.Printf("  2) IWM 地图目录 (%s)\n", iwmDir)
	} else {
		fmt.Println("  2) IWM 地图目录 (不可用)")
	}

	for {
		fmt.Print("请选择 [1]: ")
		choice, err := readLine()
		if err != nil {
			return "", fmt.Errorf("输入不合法: %w", err)
		}

		switch strings.TrimSpace(choice) {
		case "", "1":
			if err := validateDir(cwd); err != nil {
				return "", err
			}
			return cwd, nil
		case "2":
			if iwmErr != nil {
				fmt.Printf("IWM 地图目录不可用: %v\n", iwmErr)
				continue
			}
			return iwmDir, nil
		default:
			fmt.Println("无效选择, 请输入 1 或 2")
		}
	}
}

func getMapcode() (string, error) {
	var mapcode string
	fmt.Println("请输入地图码(8位, 由数字1-9和字母A-Z组成, 可用 '-' 分隔): ")
	fmt.Print(">")
	mapcode, err := readLine()
	if err != nil {
		return "", fmt.Errorf("输入不合法: %w", err)
	}

	mapcode = strings.ReplaceAll(mapcode, "-", "")
	err = validateMapcode(mapcode)
	if err != nil {
		return "", fmt.Errorf("输入不合法: %w", err)
	}

	return mapcode, nil
}
