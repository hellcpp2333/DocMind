// Package image 解析分类资源配置并管理单次上传识别所需的本地资源。
package image

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	commonimage "DocMind/common/image"
	"DocMind/config"
)

// RecognizeImage 从 TOML 取得模型、标签及运行库路径，为本次请求创建 MobileNetV2 识别器。
// 图片完整读入内存后执行分类；这里不设读取大小上限，调用方应在上传入口控制资源消耗。
// 每次调用独立创建和关闭会话与张量；ONNX Runtime 环境由公共识别模块在进程内共享。
func RecognizeImage(file *multipart.FileHeader) (string, error) {
	if file == nil {
		return "", fmt.Errorf("image file is required")
	}

	imageConfig := config.GetConfig().ImageConfig
	modelPath, labelPath, err := resolveImageAssets(imageConfig)
	if err != nil {
		return "", err
	}

	recognizer, err := commonimage.NewImageRecognizerWithRuntimePath(modelPath, labelPath, imageConfig.SharedLibraryPath, 224, 224)
	if err != nil {
		return "", fmt.Errorf("create image recognizer: %w", err)
	}
	defer recognizer.Close()

	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("open uploaded image: %w", err)
	}
	defer src.Close()

	buf, err := io.ReadAll(src)
	if err != nil {
		return "", fmt.Errorf("read uploaded image: %w", err)
	}
	if len(buf) == 0 {
		return "", fmt.Errorf("uploaded image is empty")
	}

	return recognizer.PredictFromBuffer(buf)
}

// resolveImageAssets 要求同时配置模型与标签文件，返回基于进程工作目录解析后的绝对路径。
// 此处只检查路径可访问且不是目录，不校验 ONNX 文件结构或标签与模型输出维度是否匹配。
func resolveImageAssets(imageConfig config.ImageConfig) (string, string, error) {
	modelPath, err := requiredImageAssetPath(imageConfig.ModelPath, "ONNX model", "imageConfig.modelPath")
	if err != nil {
		return "", "", err
	}
	labelPath, err := requiredImageAssetPath(imageConfig.LabelPath, "ImageNet label file", "imageConfig.labelPath")
	if err != nil {
		return "", "", err
	}
	return modelPath, labelPath, nil
}

// requiredImageAssetPath 去除配置值首尾空白并检查文件路径，错误中保留配置键便于定位。
// 显式无效配置直接返回错误，不会静默使用另一个模型或标签文件。
func requiredImageAssetPath(configuredPath, assetName, configKey string) (string, error) {
	configuredPath = strings.TrimSpace(configuredPath)
	if configuredPath == "" {
		return "", fmt.Errorf("%s path is not configured; set %s to an existing file", assetName, configKey)
	}

	absolutePath, err := filepath.Abs(configuredPath)
	if err != nil {
		return "", fmt.Errorf("resolve %s path %q: %w", assetName, configuredPath, err)
	}
	fileInfo, err := os.Stat(absolutePath)
	if err != nil {
		return "", fmt.Errorf("stat %s %q: %w", assetName, absolutePath, err)
	}
	if fileInfo.IsDir() {
		return "", fmt.Errorf("%s path %q is a directory", assetName, absolutePath)
	}
	return absolutePath, nil
}
