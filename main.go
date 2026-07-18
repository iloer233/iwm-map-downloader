package main

import (
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

func getMapcode() string {
	var mapcode string
	fmt.Println("请输入地图码: ")
	fmt.Scanln(&mapcode)

	mapcode = strings.ReplaceAll(mapcode,"-","")
	return mapcode
}

const baseUrl string = "https://make.fangam.es/api/v1/map"


func getMapID(mapcode string) int64 {
	params := url.Values{}
	params.Add("code",mapcode)
	fullURL := baseUrl + "?" + params.Encode()

	resp, err := http.Get(fullURL)
	if err != nil {
		fmt.Println("请求失败：", err)
		return 0
	}

	defer resp.Body.Close()
	body , _ := io.ReadAll(resp.Body)

	mapID := gjson.GetBytes(body,"0.ID").Int()
	return mapID
}

func getMapData(mapID int64) string {
	fullURL , _ := url.JoinPath(baseUrl, strconv.FormatInt(mapID,10))

	resp, err := http.Get(fullURL)
	if err != nil {
		fmt.Println("请求失败：", err)
		return ""
	}

	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	rawMapData := gjson.GetBytes(body,"MapData").String()

	return rawMapData
}

func encodeMapData(rawMapData string) []byte {
	decoded, _ := base64.StdEncoding.DecodeString(rawMapData)
	unzip, _ := zlib.NewReader(strings.NewReader(string(decoded)))
	rawXML, _ := io.ReadAll(unzip)
	unzip.Close()

	return rawXML
}

func saveMapData(mapData []byte) {
	os.WriteFile("download.map", mapData, 0644)

}

func main() {
	mapcode := getMapcode()
	mapID := getMapID(mapcode)
	rawMapdata := getMapData(mapID)
	mapData := encodeMapData(rawMapdata)
	saveMapData(mapData)

	fmt.Println("按下Enter键退出...")
	fmt.Scanln()
}
