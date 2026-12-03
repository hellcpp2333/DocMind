// Package image 封装 ONNX Runtime 原生资源、图像预处理和 MobileNetV2 分类推理。
package image

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	ort "github.com/yalue/onnxruntime_go"
	"golang.org/x/image/draw"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// ImageRecognizer 持有一次模型会话及复用的输入、输出张量；使用完成后必须调用 Close。
// 预测会改写共享张量，同一个实例不能无保护地并发预测，也不能在预测时并发关闭。
type ImageRecognizer struct {
	session      *ort.AdvancedSession
	inputName    string
	outputName   string
	inputH       int
	inputW       int
	labels       []string
	inputTensor  *ort.Tensor[float32]
	outputTensor *ort.Tensor[float32]
}

const (
	defaultInputName  = "data"
	defaultOutputName = "mobilenetv20_output_flatten0_reshape0"
)

var runtimeInitMu sync.Mutex

// NewImageRecognizer 使用默认运行库搜索规则创建识别器；需要指定运行库时使用带路径的构造函数。
func NewImageRecognizer(modelPath, labelPath string, inputH, inputW int) (*ImageRecognizer, error) {
	return NewImageRecognizerWithRuntimePath(modelPath, labelPath, "", inputH, inputW)
}

// NewImageRecognizerWithRuntimePath 创建分类会话，支持显式指定 ONNX Runtime 动态库。
// 任一输入尺寸非正数时，两者均回退为 224；模型需匹配固定输入输出节点和 1000 类输出。
// 构造失败会释放已分配的会话或张量，成功后由调用方负责 Close。
func NewImageRecognizerWithRuntimePath(modelPath, labelPath, sharedLibraryPath string, inputH, inputW int) (*ImageRecognizer, error) {
	if inputH <= 0 || inputW <= 0 {
		inputH, inputW = 224, 224
	}

	resolvedLibraryPath, err := resolveSharedLibraryPath(sharedLibraryPath)
	if err != nil {
		return nil, err
	}
	if err := initializeONNXRuntime(resolvedLibraryPath); err != nil {
		return nil, err
	}

	// 先分配张量再建立会话，便于任一步失败时按依赖顺序回收原生资源。
	inputShape := ort.NewShape(1, 3, int64(inputH), int64(inputW))
	inData := make([]float32, inputShape.FlattenedSize())
	inTensor, err := ort.NewTensor(inputShape, inData)
	if err != nil {
		return nil, fmt.Errorf("create input tensor failed: %w", err)
	}

	outShape := ort.NewShape(1, 1000)
	outTensor, err := ort.NewEmptyTensor[float32](outShape)
	if err != nil {
		_ = inTensor.Destroy()
		return nil, fmt.Errorf("create output tensor failed: %w", err)
	}

	// 会话绑定上述张量；张量必须保持有效，直到会话不再使用它们。
	session, err := ort.NewAdvancedSession(
		modelPath,
		[]string{defaultInputName},
		[]string{defaultOutputName},
		[]ort.Value{inTensor},
		[]ort.Value{outTensor},
		nil,
	)
	if err != nil {
		_ = inTensor.Destroy()
		_ = outTensor.Destroy()
		return nil, fmt.Errorf("create onnx session failed: %w", err)
	}

	labels, err := loadLabels(labelPath)
	if err != nil {
		_ = session.Destroy()
		_ = inTensor.Destroy()
		_ = outTensor.Destroy()
		return nil, err
	}

	return &ImageRecognizer{
		session:      session,
		inputName:    defaultInputName,
		outputName:   defaultOutputName,
		inputH:       inputH,
		inputW:       inputW,
		labels:       labels,
		inputTensor:  inTensor,
		outputTensor: outTensor,
	}, nil
}

// initializeONNXRuntime 串行初始化进程共享的原生运行环境，避免并发重复初始化。
// 环境已初始化时直接复用，因此后续传入另一个动态库路径不会切换已加载的运行库。
func initializeONNXRuntime(sharedLibraryPath string) error {
	runtimeInitMu.Lock()
	defer runtimeInitMu.Unlock()

	if ort.IsInitialized() {
		return nil
	}
	ort.SetSharedLibraryPath(sharedLibraryPath)
	if err := ort.InitializeEnvironment(); err != nil {
		return fmt.Errorf("onnxruntime initialize error using %q: %w", sharedLibraryPath, err)
	}
	return nil
}

// resolveSharedLibraryPath 优先校验显式路径；配置为空时才从工作目录和可执行文件目录向上搜索。
// Windows 在每层目录优先查找随项目附带的 1.30.1 运行库，其次查找同目录动态库。
// 路径存在不代表 ABI 一定兼容，兼容性仍由运行库初始化验证。
func resolveSharedLibraryPath(configuredPath string) (string, error) {
	libraryName := "onnxruntime.dll"
	if runtime.GOOS != "windows" {
		libraryName = "onnxruntime.so"
	}

	configuredPath = strings.TrimSpace(configuredPath)
	if configuredPath != "" {
		return validateSharedLibraryPath(configuredPath)
	}

	searchRoots := make([]string, 0, 2)
	if workingDirectory, err := os.Getwd(); err == nil {
		searchRoots = append(searchRoots, workingDirectory)
	}
	if executablePath, err := os.Executable(); err == nil {
		searchRoots = append(searchRoots, filepath.Dir(executablePath))
	}

	candidates := make([]string, 0, 8)
	seen := make(map[string]struct{})
	for _, root := range searchRoots {
		for current := filepath.Clean(root); ; current = filepath.Dir(current) {
			paths := make([]string, 0, 2)
			if runtime.GOOS == "windows" {
				paths = append(paths, filepath.Join(current, "onnxruntime", "lib", libraryName))
			}
			paths = append(paths, filepath.Join(current, libraryName))
			for _, candidate := range paths {
				absolutePath, err := filepath.Abs(candidate)
				if err != nil {
					continue
				}
				if _, alreadySeen := seen[absolutePath]; alreadySeen {
					continue
				}
				seen[absolutePath] = struct{}{}
				candidates = append(candidates, absolutePath)
			}
			parent := filepath.Dir(current)
			if parent == current {
				break
			}
		}
	}

	for _, candidate := range candidates {
		if fileInfo, err := os.Stat(candidate); err == nil && !fileInfo.IsDir() {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("onnxruntime shared library not found; configure imageConfig.sharedLibraryPath or place %s beside the application", libraryName)
}

// validateSharedLibraryPath 将路径转为绝对路径，并拒绝不存在的文件和目录；不加载动态库。
func validateSharedLibraryPath(path string) (string, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve ONNX Runtime shared library path %q: %w", path, err)
	}
	fileInfo, err := os.Stat(absolutePath)
	if err != nil {
		return "", fmt.Errorf("stat ONNX Runtime shared library %q: %w", absolutePath, err)
	}
	if fileInfo.IsDir() {
		return "", fmt.Errorf("ONNX Runtime shared library path %q is a directory", absolutePath)
	}
	return absolutePath, nil
}

// Close 按会话、输入张量、输出张量的顺序释放原生资源，并清空引用以支持顺序重复关闭。
// 不会销毁进程共享的 ONNX Runtime 环境，也不提供并发关闭保护。
func (r *ImageRecognizer) Close() {
	if r.session != nil {
		_ = r.session.Destroy()
		r.session = nil
	}
	if r.inputTensor != nil {
		_ = r.inputTensor.Destroy()
		r.inputTensor = nil
	}
	if r.outputTensor != nil {
		_ = r.outputTensor.Destroy()
		r.outputTensor = nil
	}
}

// PredictFromFile 解码本地图片后执行分类；文件由本方法打开并关闭。
func (r *ImageRecognizer) PredictFromFile(imagePath string) (string, error) {
	file, err := os.Open(filepath.Clean(imagePath))
	if err != nil {
		return "", fmt.Errorf("image not found: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}

	return r.PredictFromImage(img)
}

// PredictFromBuffer 从字节缓冲区解码已注册格式的图片，再执行分类。
// 无法解码的数据返回错误；本层没有单独限制图片字节数或解码后像素数。
func (r *ImageRecognizer) PredictFromBuffer(buf []byte) (string, error) {
	img, _, err := image.Decode(bytes.NewReader(buf))
	if err != nil {
		return "", fmt.Errorf("failed to decode image from buffer: %w", err)
	}
	return r.PredictFromImage(img)
}

// PredictFromImage 缩放图片、按 RGB 通道生成 NCHW 输入，运行模型并返回最高分对应的标签。
// 当前仅将像素归一化到 [0,1]，不做均值方差标准化；须与模型训练预处理约定匹配。
// 该接口只返回 Top-1 标签，不返回置信度；标签索引越界时返回 "Unknown"。
func (r *ImageRecognizer) PredictFromImage(img image.Image) (string, error) {

	resizedImg := image.NewRGBA(image.Rect(0, 0, r.inputW, r.inputH))

	draw.CatmullRom.Scale(resizedImg, resizedImg.Bounds(), img, img.Bounds(), draw.Over, nil)

	h, w := r.inputH, r.inputW
	ch := 3 // R, G, B
	data := make([]float32, h*w*ch)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := resizedImg.At(x, y)

			r, g, b, _ := c.RGBA()

			rf := float32(r>>8) / 255.0
			gf := float32(g>>8) / 255.0
			bf := float32(b>>8) / 255.0

			// NCHW：批次为 1，R/G/B 各占连续的 H×W 区域，而非逐像素交错排列。
			data[y*w+x] = rf
			data[h*w+y*w+x] = gf
			data[2*h*w+y*w+x] = bf
		}
	}

	inData := r.inputTensor.GetData()
	copy(inData, data)

	if err := r.session.Run(); err != nil {
		return "", fmt.Errorf("onnx run error: %w", err)
	}

	outData := r.outputTensor.GetData()
	if len(outData) == 0 {
		return "", errors.New("empty output from model")
	}

	// 直接选取输出最大值，不把模型原始分数当作已校准的概率。
	maxIdx := 0
	maxVal := outData[0]
	for i := 1; i < len(outData); i++ {
		if outData[i] > maxVal {
			maxVal = outData[i]
			maxIdx = i
		}
	}

	if maxIdx >= 0 && maxIdx < len(r.labels) {
		return r.labels[maxIdx], nil
	}
	return "Unknown", nil
}

// loadLabels 按文件顺序读取非空标签行，标签下标必须与模型输出类别下标一致。
// 空文件或扫描错误返回失败，但这里不强制标签总数为 1000。
func loadLabels(path string) ([]string, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("open label file failed: %w", err)
	}
	defer f.Close()

	var labels []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line != "" {
			labels = append(labels, line)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read labels failed: %w", err)
	}
	if len(labels) == 0 {
		return nil, fmt.Errorf("no labels found in %s", path)
	}
	return labels, nil
}
