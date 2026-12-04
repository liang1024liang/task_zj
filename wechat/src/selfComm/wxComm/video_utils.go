package wxComm

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// VideoInfo 包含视频的相关信息
type VideoInfo struct {
	VideoBase64   string  `json:"video_base64"`   // 视频文件的Base64编码
	ThumbBase64   string  `json:"thumb_base64"`   // 缩略图的Base64编码
	Width         int     `json:"width"`          // 视频宽度
	Height        int     `json:"height"`         // 视频高度
	Duration      float64 `json:"duration"`       // 视频时长(秒)
	VideoFilename string  `json:"video_filename"` // 视频文件名
	ThumbFilename string  `json:"thumb_filename"` // 缩略图文件名
}

// 使用固定路径
const (
	BasePath    = "/ws/yk_pack/tmp"
	FFmpegPath  = "/usr/local/bin/ffmpeg"  // 根据实际安装路径调整
	FFprobePath = "/usr/local/bin/ffprobe" // 根据实际安装路径调整
)

// downloadVideo 从URL下载视频文件
func downloadVideo(url, filename string) error {
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return err
	}

	// 创建文件
	out, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer out.Close()

	// 获取视频数据
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败，状态码: %d", resp.StatusCode)
	}

	// 将响应体写入文件
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return err
	}

	return nil
}

// getVideoInfo 使用ffprobe获取视频信息
func getVideoInfo(filename string) (width, height int, duration float64, err error) {
	// 方法1: 使用JSON格式输出，更可靠
	cmd := exec.Command(FFprobePath,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		filename)

	// 执行命令并获取输出
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("ffprobe执行失败: %v", err)
	}

	// 解析JSON输出
	var probeData struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
		Streams []struct {
			CodecType string `json:"codec_type"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
			Duration  string `json:"duration"`
		} `json:"streams"`
	}

	if err := json.Unmarshal(output, &probeData); err != nil {
		// 如果JSON解析失败，尝试使用旧的CSV方法
		return getVideoInfoFallback(filename)
	}

	// 查找视频流
	for _, stream := range probeData.Streams {
		if stream.CodecType == "video" {
			width = stream.Width
			height = stream.Height

			// 优先使用流级别的时长
			if stream.Duration != "" {
				if duration, err = strconv.ParseFloat(stream.Duration, 64); err == nil {
					return width, height, duration, nil
				}
			}
			break
		}
	}

	// 如果没有在流中找到时长，使用格式级别的时长
	if probeData.Format.Duration != "" {
		if duration, err = strconv.ParseFloat(probeData.Format.Duration, 64); err != nil {
			return 0, 0, 0, fmt.Errorf("解析时长失败: %v", err)
		}
		return width, height, duration, nil
	}

	return 0, 0, 0, fmt.Errorf("无法从ffprobe输出中提取视频信息")
}

// getVideoInfoFallback 备用方法：使用CSV格式获取视频信息
func getVideoInfoFallback(filename string) (width, height int, duration float64, err error) {
	// 构建ffprobe命令
	cmd := exec.Command(FFprobePath,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height,duration",
		"-of", "csv=p=0:s=x",
		filename)

	// 执行命令并获取输出
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("ffprobe执行失败: %v, 输出: %s", err, output)
	}

	// 解析输出
	outputStr := strings.TrimSpace(string(output))
	parts := strings.Split(outputStr, "x")

	if len(parts) < 3 {
		return 0, 0, 0, fmt.Errorf("无法解析ffprobe输出: %s", outputStr)
	}

	// 解析宽度
	width, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("解析宽度失败: %v", err)
	}

	// 解析高度
	height, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("解析高度失败: %v", err)
	}

	// 解析时长
	duration, err = strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("解析时长失败: %v", err)
	}

	return width, height, duration, nil
}

// extractThumbnail 提取视频缩略图
func extractThumbnail(videoPath, outputPath string) error {
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return err
	}

	// 构建FFmpeg命令
	cmd := exec.Command(FFmpegPath,
		"-i", videoPath, // 输入文件
		"-ss", "00:00:01", // 时间偏移(第1秒)
		"-vframes", "1", // 提取1帧
		"-q:v", "2", // 输出质量(1-31, 2表示高质量)
		outputPath, // 输出路径
	)

	// 执行命令并捕获输出
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg执行失败: %v, 输出: %s", err, output)
	}

	return nil
}

// fileToBase64 将文件转换为Base64编码
func fileToBase64(filename string) (string, error) {
	// 打开文件
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 获取文件信息
	info, err := file.Stat()
	if err != nil {
		return "", err
	}

	// 读取文件内容
	data := make([]byte, info.Size())
	_, err = bufio.NewReader(file).Read(data)
	if err != nil && err != io.EOF {
		return "", err
	}

	// 转换为Base64
	return base64.StdEncoding.EncodeToString(data), nil
}

// getVideoData 主函数，获取视频数据
func GetVideoData(videoURL string) (*VideoInfo, error) {
	// 创建临时目录
	tempDir := filepath.Join(BasePath, fmt.Sprintf("temp_%d", time.Now().Unix()))
	err := os.MkdirAll(tempDir, 0755)
	if err != nil {
		return nil, fmt.Errorf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir) // 清理临时文件

	// 生成文件名
	videoFilename := filepath.Join(tempDir, "video.mp4")
	thumbFilename := filepath.Join(tempDir, "thumbnail.jpg")

	// 下载视频
	log.Println("正在下载视频...")
	err = downloadVideo(videoURL, videoFilename)
	if err != nil {
		return nil, fmt.Errorf("下载视频失败: %v", err)
	}

	// 获取视频信息
	log.Println("正在获取视频信息...")
	width, height, duration, err := getVideoInfo(videoFilename)
	if err != nil {
		return nil, fmt.Errorf("获取视频信息失败: %v", err)
	}

	// 提取缩略图
	log.Println("正在提取缩略图...")
	err = extractThumbnail(videoFilename, thumbFilename)
	if err != nil {
		return nil, fmt.Errorf("提取缩略图失败: %v", err)
	}

	// 转换为Base64
	log.Println("正在转换为Base64...")
	videoBase64, err := fileToBase64(videoFilename)
	if err != nil {
		return nil, fmt.Errorf("转换视频为Base64失败: %v", err)
	}

	thumbBase64, err := fileToBase64(thumbFilename)
	if err != nil {
		return nil, fmt.Errorf("转换缩略图为Base64失败: %v", err)
	}

	// 返回结果
	return &VideoInfo{
		VideoBase64:   videoBase64,
		ThumbBase64:   thumbBase64,
		Width:         width,
		Height:        height,
		Duration:      duration,
		VideoFilename: filepath.Base(videoFilename),
		ThumbFilename: filepath.Base(thumbFilename),
	}, nil
}

func Get() {
	// 示例视频URL
	videoURL := "https://wstask.s3.ap-southeast-1.amazonaws.com/9c6c82a444224f8be634eef6bfc2ed32.mp4"

	// 获取视频数据
	videoInfo, err := GetVideoData(videoURL)
	if err != nil {
		log.Fatalf("获取视频数据失败: %v", err)
	}

	// 打印结果
	fmt.Printf("视频信息:\n")
	fmt.Printf("  文件名: %s\n", videoInfo.VideoFilename)
	fmt.Printf("  尺寸: %d x %d\n", videoInfo.Width, videoInfo.Height)
	fmt.Printf("  时长: %.2f 秒\n", videoInfo.Duration)
	fmt.Printf("  缩略图文件名: %s\n", videoInfo.ThumbFilename)
	fmt.Printf("  视频Base64长度: %d 字符\n", len(videoInfo.VideoBase64))
	fmt.Printf("  缩略图Base64长度: %d 字符\n", len(videoInfo.ThumbBase64))
}
