package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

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

func getMapcode() (string, error) {
	var mapcode string
	fmt.Println("请输入地图码: ")
	fmt.Scanln(&mapcode)

	mapcode = strings.ReplaceAll(mapcode, "-", "")
	err := validateMapcode(mapcode)
	if err != nil {
		return "", fmt.Errorf("输入不合法: %w", err)
	}

	return mapcode, nil
}

const baseUrl string = "https://make.fangam.es/api/v1/map"

var httpClient = &http.Client{Timeout: 10 * time.Second}

func getMapID(mapcode string) (int64, error) {
	params := url.Values{}
	params.Add("code", mapcode)
	fullURL := baseUrl + "?" + params.Encode()

	resp, err := httpClient.Get(fullURL)
	if err != nil {
		return 0, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("状态码异常: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("响应读取失败: %w", err)
	}

	mapID := gjson.GetBytes(body, "0.ID").Int()
	if mapID == 0 {
		return 0, fmt.Errorf("未找到地图ID, 请检查code")
	}
	return mapID, nil
}

func getMapData(mapID int64) (string, error) {
	fullURL, err := url.JoinPath(baseUrl, strconv.FormatInt(mapID, 10))
	if err != nil {
		return "", fmt.Errorf("url拼接失败: %w", err)
	}

	resp, err := httpClient.Get(fullURL)
	if err != nil {
		return "", fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("状态码异常: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("响应读取失败: %w", err)
	}

	rawMapData := gjson.GetBytes(body, "MapData").String()
	if rawMapData == "" {
		return "", fmt.Errorf("未找到地图数据")
	}

	return rawMapData, nil
}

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
	file_name := mapcode + ".map"
	return os.WriteFile(file_name, mapData, 0644)
}

func run() error {
	mapcode, err := getMapcode()
	if err != nil {
		fmt.Println("MapCode获取失败: ", err)
		return err
	}

	mapID, err := getMapID(mapcode)
	if err != nil {
		fmt.Println("ID获取失败: ", err)
		return err
	}

	rawMapdata, err := getMapData(mapID)
	if err != nil {
		fmt.Println("MapData获取失败: ", err)
		return err
	}

	mapData, err := decodeMapData(rawMapdata)
	if err != nil {
		fmt.Println("地图解码失败: ", err)
		return err
	}

	err = saveMapData(mapData, mapcode)
	if err != nil {
		fmt.Println("地图保存失败: ", err)
		return err
	}

	return nil
}

func main() {
	for {
		err := run()
		if err == nil {
			break
		}
	}

	fmt.Println("程序运行结束")
	fmt.Println("按下Enter键退出...")
	fmt.Scanln()
}
