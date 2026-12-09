# IWM 地图下载器

输入 8 位地图码，下载对应的 IWM 地图并保存为 `.map` 文件的命令行工具。

## 功能

- 输入地图码后自动搜索并下载地图
- 保存位置二选一：当前目录或 IWM 地图目录（`%LOCALAPPDATA%\IWM\maps`）
- 下载前确认；目标文件已存在时询问是否覆盖
- 地图码支持 `-` 分隔，如 `A8NZ-BSJB`

## 使用

运行 `iwm-map-downloader.exe`，按提示操作：

```text
请输入地图码(8位, 由数字1-9和字母A-Z组成, 可用 '-' 分隔):
>A8NZBSJB
请选择保存位置:
  1) 当前目录 (D:\Downloads)
  2) IWM 地图目录 (C:\Users\you\AppData\Local\IWM\maps)
请选择 [1]:
确认下载? [Y/n]:
```

- 直接回车使用方括号中的默认值
- 确认支持 `y` / `yes` / `是` 和 `n` / `no` / `否`
- 在确认处选择「否」会取消下载并退出程序

## 构建

需要 Go 1.26+：

```bash
go build -o iwm-map-downloader.exe .
```

## 说明

- 运行时需要能访问 `make.fangam.es`
- 「IWM 地图目录」依赖 Windows 的 `%LOCALAPPDATA%` 环境变量；目录不存在时该选项会显示为不可用
