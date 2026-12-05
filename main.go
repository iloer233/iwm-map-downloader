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

func saveMapData(mapData []byte, mapcode string) error {
	fileName := mapcode + ".map"
	err := os.WriteFile(fileName, mapData, 0644)
	if err != nil {
		return err
	}
	absPath, err := filepath.Abs(fileName)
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
	err = saveMapData(mapData, mapcode)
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
	fmt.Println("       IWM 地图下载器 v1.0")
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
		fmt.Println("请重新输入! ")
	}

	fmt.Println("程序运行结束")
	fmt.Println("按下Enter键退出...")
	readLine()
}
