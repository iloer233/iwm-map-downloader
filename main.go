package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func decodeMapData(rawMapData string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(rawMapData)
	if err != nil {
		return nil, fmt.Errorf("base64解码失败: %w", err)
	}

	unzip, err := zlib.NewReader(bytes.NewReader(decoded))
	if err != nil {
		return nil, fmt.Errorf("mapdata解压失败: %w", err)
	}

	defer unzip.Close()

	rawXML, err := io.ReadAll(unzip)
	if err != nil {
		return nil, fmt.Errorf("mapdata读取失败: %w", err)
	}

	return rawXML, nil
}

var errUserCanceled = errors.New("用户已取消")

func iwmMapDir() (string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return "", fmt.Errorf("无法获取 %%LOCALAPPDATA%% 环境变量")
	}

	return filepath.Join(localAppData, "IWM", "maps"), nil
}

func saveMapData(mapData []byte, savePath string) error {
	err := os.WriteFile(savePath, mapData, 0644)
	if err != nil {
		return err
	}
	absPath, err := filepath.Abs(savePath)
	if err == nil {
		fmt.Printf("文件已保存至: %s\n", absPath)
	}
	return nil
}

func run() error {
	fmt.Println("")

	mapcode, err := getMapcode()
	if err != nil {
		fmt.Println("MapCode获取失败: ", err)
		return err
	}

	fmt.Println("正在搜索地图...")
	meta, err := getMapMeta(mapcode)
	if err != nil {
		fmt.Println("ID获取失败: ", err)
		return err
	}
	fmt.Printf("成功获取地图: \"%s\"\n", meta.Name)

	saveDir, err := chooseSaveDir()
	if err != nil {
		fmt.Println("选择保存位置失败: ", err)
		return err
	}
	savePath := filepath.Join(saveDir, mapcode+".map")

	fmt.Println("\n即将下载地图:")
	fmt.Printf("  名称: %s\n", meta.Name)
	fmt.Printf("  保存到: %s\n", savePath)

	ok, err := promptConfirm("确认下载? [Y/n]: ", true)
	if err != nil {
		fmt.Println("确认下载失败: ", err)
		return err
	}
	if !ok {
		return errUserCanceled
	}

	if _, err := os.Stat(savePath); err == nil {
		ok, err = promptConfirm("目标文件已存在, 是否覆盖? [y/N]: ", false)
		if err != nil {
			fmt.Println("覆盖确认失败: ", err)
			return err
		}
		if !ok {
			return errUserCanceled
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("检查目标文件失败: %w", err)
	}

	fmt.Println("正在拉取地图数据...")
	rawMapdata, err := getMapData(meta.ID)
	if err != nil {
		fmt.Println("MapData获取失败: ", err)
		return err
	}

	mapData, err := decodeMapData(rawMapdata)
	if err != nil {
		fmt.Println("地图解码失败: ", err)
		return err
	}

	fmt.Println("正在保存文件...")
	err = saveMapData(mapData, savePath)
	if err != nil {
		fmt.Println("地图保存失败: ", err)
		return err
	}

	fmt.Println("\n==================================")
	fmt.Printf("\n地图 %s 下载完成! \n", meta.Name)

	return nil
}

func main() {
	fmt.Println("==================================")
	fmt.Println("       IWM 地图下载器 v1.1.0")
	fmt.Println("==================================")

	for {
		err := run()
		if err == nil {
			break
		}
		if errors.Is(err, io.EOF) {
			fmt.Println("\n程序已结束")
			return
		}
		if errors.Is(err, errUserCanceled) {
			fmt.Println("\n已取消下载")
			break
		}
		fmt.Println("请重新输入! ")
	}

	fmt.Println("程序运行结束")
	fmt.Println("按下Enter键退出...")
	readLine()
}
