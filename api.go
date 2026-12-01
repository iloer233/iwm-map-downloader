package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/tidwall/gjson"
)

var baseURL string = "https://make.fangam.es/api/v1/map"
var httpClient = &http.Client{Timeout: 10 * time.Second}

type mapMeta struct {
	ID   int64  `json:"ID"`
	Name string `json:"Name"`
}

func getMapMeta(mapcode string) (mapMeta, error) {
	params := url.Values{}
	params.Add("code", mapcode)
	fullURL := baseURL + "?" + params.Encode()

	resp, err := httpClient.Get(fullURL)
	if err != nil {
		return mapMeta{}, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return mapMeta{}, fmt.Errorf("状态码异常: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return mapMeta{}, fmt.Errorf("响应读取失败: %w", err)
	}

	meta := mapMeta{
		ID:   gjson.GetBytes(body, "0.ID").Int(),
		Name: gjson.GetBytes(body, "0.Name").String(),
	}

	if meta.ID == 0 {
		return mapMeta{}, fmt.Errorf("未找到地图ID, 请检查地图码")
	}

	return meta, nil
}

func getMapData(mapID int64) (string, error) {
	fullURL, err := url.JoinPath(baseURL, strconv.FormatInt(mapID, 10))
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
