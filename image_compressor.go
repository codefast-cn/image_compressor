package main

import (
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"io"
	"os/exec"

	"golang.org/x/image/draw"
)

type CompressOptions struct {
	Quality    int
	MaxWidth   int
	MaxHeight  int
	OutputDir  string
	Format     string
	KeepAspect bool
}

// 支持的图片格式
var supportedFormats = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".bmp":  true,
	".webp": true,
	".heic": true,
	".jfif": true,
}

// 可压缩的格式（Go标准库支持）
var compressibleFormats = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
}

// 需要外部工具处理的格式
var externalToolFormats = map[string]bool{
	".heic": true,
	".jfif": true,
}

func main() {
	// 命令行参数
	inputPath := flag.String("input", "", "输入图片路径或目录")
	outputDir := flag.String("output", "", "输出目录 (默认: 在原文件同目录下创建compressed文件夹)")
	quality := flag.Int("quality", 80, "JPEG质量 (1-100)")
	maxWidth := flag.Int("width", 0, "最大宽度 (0表示保持原尺寸)")
	maxHeight := flag.Int("height", 0, "最大高度 (0表示保持原尺寸)")
	format := flag.String("format", "auto", "输出格式: jpeg, png, auto, original")
	keepAspect := flag.Bool("keep-aspect", true, "保持宽高比")
	flag.Parse()

	if *inputPath == "" {
		fmt.Println("使用方法:")
		fmt.Println("  ./image_compressor -input <图片路径> [选项]")
		fmt.Println("")
		fmt.Println("选项:")
		fmt.Println("  -input <路径>      输入图片路径或目录")
		fmt.Println("  -output <目录>     输出目录")
		fmt.Println("  -quality <1-100>   JPEG质量 (默认: 80)")
		fmt.Println("  -width <像素>      最大宽度 (0=保持原尺寸)")
		fmt.Println("  -height <像素>     最大高度 (0=保持原尺寸)")
		fmt.Println("  -format <格式>     输出格式: jpeg, png, auto, original (默认: auto)")
		fmt.Println("  -keep-aspect      保持宽高比 (默认: true)")
		fmt.Println("")
		fmt.Println("支持的格式:")
		fmt.Println("  可压缩: JPG, JPEG, PNG")
		fmt.Println("  保持原格式: GIF, BMP, WebP, HEIC, JFIF")
		fmt.Println("")
		fmt.Println("示例:")
		fmt.Println("  ./image_compressor -input ./images -quality 70 -width 1920")
		fmt.Println("  ./image_compressor -input photo.jpg -quality 60 -output ./compressed")
		fmt.Println("  ./image_compressor -input ./images -format original")
		return
	}

	options := &CompressOptions{
		Quality:    *quality,
		MaxWidth:   *maxWidth,
		MaxHeight:  *maxHeight,
		OutputDir:  *outputDir,
		Format:     *format,
		KeepAspect: *keepAspect,
	}

	// 处理输入路径
	info, err := os.Stat(*inputPath)
	if err != nil {
		log.Fatalf("无法访问输入路径: %v", err)
	}

	if info.IsDir() {
		// 处理目录
		if err := processDirectory(*inputPath, options); err != nil {
			log.Fatalf("处理目录失败: %v", err)
		}
	} else {
		// 处理单个文件
		if err := processSingleFile(*inputPath, options); err != nil {
			log.Fatalf("处理文件失败: %v", err)
		}
	}

	fmt.Println("图片处理完成!")
}

func processDirectory(dirPath string, options *CompressOptions) error {
	// 设置默认输出目录
	if options.OutputDir == "" {
		options.OutputDir = filepath.Join(dirPath, "compressed")
	}

	// 创建输出目录
	if err := os.MkdirAll(options.OutputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 遍历目录
	return filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录和输出目录
		if info.IsDir() {
			if path == options.OutputDir {
				return filepath.SkipDir
			}
			return nil
		}

		// 忽略隐藏文件
		if strings.HasPrefix(filepath.Base(path), ".") {
			return nil
		}

		// 检查是否为图片文件
		if isImageFile(path) {
			// 计算相对路径
			relPath, err := filepath.Rel(dirPath, path)
			if err != nil {
				return err
			}

			// 创建输出文件路径
			outputPath := filepath.Join(options.OutputDir, relPath)
			outputDir := filepath.Dir(outputPath)

			// 创建输出文件的目录
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return fmt.Errorf("创建输出目录失败: %v", err)
			}

			// 处理图片
			if err := processImage(path, outputPath, options); err != nil {
				log.Printf("处理图片失败 %s: %v", path, err)
			}
		}

		return nil
	})
}

func processSingleFile(filePath string, options *CompressOptions) error {
	// 设置默认输出目录
	if options.OutputDir == "" {
		options.OutputDir = filepath.Dir(filePath)
	}

	// 创建输出目录
	if err := os.MkdirAll(options.OutputDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %v", err)
	}

	// 生成输出文件名
	fileName := filepath.Base(filePath)
	nameWithoutExt := strings.TrimSuffix(fileName, filepath.Ext(fileName))

	// 确定输出格式
	outputFormat := options.Format
	if outputFormat == "auto" {
		outputFormat = getOutputFormat(filePath, options)
	} else if outputFormat == "original" {
		// 保持原始格式
		outputFormat = getOriginalFormat(filePath)
	}

	outputExt := "." + outputFormat
	outputPath := filepath.Join(options.OutputDir, nameWithoutExt+"_compressed"+outputExt)

	return processImage(filePath, outputPath, options)
}

func processImage(inputPath, outputPath string, options *CompressOptions) error {
	ext := strings.ToLower(filepath.Ext(inputPath))

	// 检查是否为可压缩格式
	if !compressibleFormats[ext] && !externalToolFormats[ext] {
		// 不可压缩的格式，直接复制
		log.Printf("格式 %s 不支持压缩，复制原文件: %s", ext, inputPath)
		if err := copyFile(inputPath, outputPath); err != nil {
			return fmt.Errorf("复制文件失败: %v", err)
		}
		fmt.Printf("已复制: %s -> %s (格式不支持压缩)\n", inputPath, outputPath)
		return nil
	}

	// 对于HEIC和JFIF格式，尝试使用外部工具转换
	if externalToolFormats[ext] {
		if err := convertWithExternalTools(inputPath, outputPath, options); err != nil {
			log.Printf("外部工具转换失败 %s: %v，复制原文件", inputPath, err)
			if err := copyFile(inputPath, outputPath); err != nil {
				return fmt.Errorf("复制文件失败: %v", err)
			}
			fmt.Printf("已复制: %s -> %s (转换失败)\n", inputPath, outputPath)
			return nil
		}
		fmt.Printf("已转换: %s -> %s\n", inputPath, outputPath)
		return nil
	}

	// 尝试压缩图片
	if err := compressImage(inputPath, outputPath, options); err != nil {
		log.Printf("压缩失败 %s: %v，尝试复制原文件", inputPath, err)

		// 压缩失败，复制原文件
		if err := copyFile(inputPath, outputPath); err != nil {
			return fmt.Errorf("复制文件失败: %v", err)
		}
		fmt.Printf("已复制: %s -> %s (压缩失败)\n", inputPath, outputPath)
		return nil
	}

	fmt.Printf("已压缩: %s -> %s\n", inputPath, outputPath)
	return nil
}

// convertWithExternalTools 使用外部工具转换特殊格式
func convertWithExternalTools(inputPath, outputPath string, options *CompressOptions) error {
	ext := strings.ToLower(filepath.Ext(inputPath))

	switch ext {
	case ".heic":
		return convertHEIC(inputPath, outputPath, options)
	case ".jfif":
		return convertJFIF(inputPath, outputPath, options)
	default:
		return fmt.Errorf("不支持转换的格式: %s", ext)
	}
}

// convertHEIC 转换HEIC格式
func convertHEIC(inputPath, outputPath string, options *CompressOptions) error {
	// 保持原始HEIC格式，尝试使用外部工具进行无损优化
	if commandExists("heif-convert") {
		// 保持HEIC格式，尝试优化
		cmd := exec.Command("heif-convert", "--quality", "80", inputPath, outputPath)
		if err := cmd.Run(); err == nil {
			return nil
		}
		log.Printf("heif-convert优化失败")
	}

	// 尝试使用ImageMagick保持HEIC格式
	if commandExists("convert") {
		// 保持HEIC格式，尝试优化
		cmd := exec.Command("convert", inputPath, "-quality", "80", outputPath)
		if err := cmd.Run(); err == nil {
			return nil
		}
		log.Printf("ImageMagick优化失败")
	}

	// 尝试使用sips (macOS内置工具)保持HEIC格式
	if commandExists("sips") {
		// 保持HEIC格式，尝试优化
		cmd := exec.Command("sips", "-s", "format", "heic", inputPath, "--out", outputPath)
		if err := cmd.Run(); err == nil {
			return nil
		}
		log.Printf("sips优化失败")
	}

	return fmt.Errorf("没有可用的HEIC优化工具，请安装heif-convert、ImageMagick或使用macOS的sips")
}

// convertJFIF 转换JFIF格式
func convertJFIF(inputPath, outputPath string, options *CompressOptions) error {
	// JFIF本质上是JPEG格式，尝试直接解码和压缩
	if err := compressImage(inputPath, outputPath, options); err == nil {
		return nil
	}

	// 如果解码失败，尝试使用ImageMagick保持JFIF格式
	if commandExists("convert") {
		// 保持JFIF格式，尝试优化
		cmd := exec.Command("convert", inputPath, "-quality", "80", outputPath)
		if err := cmd.Run(); err == nil {
			return nil
		}
		log.Printf("ImageMagick优化失败")
	}

	return fmt.Errorf("JFIF格式优化失败")
}

func compressImage(inputPath, outputPath string, options *CompressOptions) error {
	// 打开输入文件
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("打开输入文件失败: %v", err)
	}
	defer inputFile.Close()

	// 解码图片
	img, _, err := image.Decode(inputFile)
	if err != nil {
		return fmt.Errorf("解码图片失败: %v", err)
	}

	// 调整尺寸
	if options.MaxWidth > 0 || options.MaxHeight > 0 {
		img = resizeImage(img, options)
	}

	// 创建输出文件
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %v", err)
	}
	defer outputFile.Close()

	// 确定输出格式
	outputFormat := options.Format
	if outputFormat == "auto" {
		outputFormat = getOutputFormat(inputPath, options)
	} else if outputFormat == "original" {
		// 保持原始格式
		outputFormat = getOriginalFormat(inputPath)
	}

	// 编码并保存，保持原始格式
	switch outputFormat {
	case "jpeg", "jpg":
		return jpeg.Encode(outputFile, img, &jpeg.Options{Quality: options.Quality})
	case "png":
		if err := compressPNGWithExternalTools(inputPath, outputPath, img, options); err != nil {
			log.Printf("外部工具压缩失败，使用Go标准库: %v", err)
			encoder := png.Encoder{CompressionLevel: png.BestCompression}
			return encoder.Encode(outputFile, img)
		}
		return nil
	case "gif":
		// GIF格式暂时不支持压缩，复制原文件
		return fmt.Errorf("GIF格式暂不支持压缩")
	case "bmp":
		// 保持BMP格式
		return fmt.Errorf("BMP格式暂不支持压缩")
	case "webp":
		// 保持WebP格式
		return fmt.Errorf("WebP格式暂不支持压缩")
	default:
		return fmt.Errorf("不支持的输出格式: %s", outputFormat)
	}
}

// compressPNGWithExternalTools 使用外部工具压缩PNG
func compressPNGWithExternalTools(inputPath, outputPath string, img image.Image, options *CompressOptions) error {
	// 尝试使用pngquant（通常效果最好）
	if err := runPngquant(inputPath, outputPath, img, options); err == nil {
		log.Println("使用pngquant压缩PNG成功")
		return nil
	}

	// 如果pngquant失败，尝试optipng
	if err := runOptipng(inputPath, outputPath, img, options); err == nil {
		log.Println("使用optipng压缩PNG成功")
		return nil
	}

	// 如果optipng也失败，尝试zopflipng
	if err := runZopflipng(inputPath, outputPath, img, options); err == nil {
		log.Println("使用zopflipng压缩PNG成功")
		return nil
	}

	return fmt.Errorf("所有外部压缩工具都不可用")
}

// runPngquant 运行pngquant工具
func runPngquant(inputPath, outputPath string, img image.Image, options *CompressOptions) error {
	// 检查pngquant是否可用
	if !commandExists("pngquant") {
		return fmt.Errorf("pngquant命令不可用: brew install pngquant")
	}

	// 如果输入已经是PNG格式，直接压缩
	if strings.ToLower(filepath.Ext(inputPath)) == ".png" {
		// pngquant参数：--force覆盖输出文件，--quality设置质量范围
		cmd := exec.Command("pngquant", "--force", "--quality=70-80", "--output", outputPath, inputPath)
		return cmd.Run()
	}

	// 如果输入不是PNG，需要先保存为临时PNG文件
	tempPath := outputPath + ".temp.png"
	tempFile, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tempPath)

	// 使用Go编码器保存为临时PNG
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(tempFile, img); err != nil {
		tempFile.Close()
		return fmt.Errorf("临时PNG编码失败: %v", err)
	}
	tempFile.Close()

	// 使用pngquant压缩临时文件
	cmd := exec.Command("pngquant", "--force", "--quality=70-80", "--output", outputPath, tempPath)
	return cmd.Run()
}

// runOptipng 运行optipng工具
func runOptipng(inputPath, outputPath string, img image.Image, options *CompressOptions) error {
	// 检查optipng是否可用
	if !commandExists("optipng") {
		return fmt.Errorf("optipng命令不可用: brew install optipng")
	}

	// 如果输入已经是PNG格式，直接压缩
	if strings.ToLower(filepath.Ext(inputPath)) == ".png" {
		// 先复制文件到输出路径
		if err := copyFile(inputPath, outputPath); err != nil {
			return err
		}

		// optipng直接修改文件，使用-o7最高压缩级别
		cmd := exec.Command("optipng", "-o7", "-quiet", outputPath)
		return cmd.Run()
	}

	// 如果输入不是PNG，需要先保存为PNG
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %v", err)
	}
	defer outputFile.Close()

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(outputFile, img); err != nil {
		return fmt.Errorf("PNG编码失败: %v", err)
	}

	// 使用optipng进一步压缩
	cmd := exec.Command("optipng", "-o7", "-quiet", outputPath)
	return cmd.Run()
}

// runZopflipng 运行zopflipng工具
func runZopflipng(inputPath, outputPath string, img image.Image, options *CompressOptions) error {
	// 检查zopflipng是否可用
	if !commandExists("zopflipng") {
		return fmt.Errorf("zopflipng命令不可用: brew install zopfli")
	}

	// 如果输入已经是PNG格式，直接压缩
	if strings.ToLower(filepath.Ext(inputPath)) == ".png" {
		// zopflipng参数：-m使用最高压缩级别，-y覆盖输出文件
		cmd := exec.Command("zopflipng", "-m", "-y", inputPath, outputPath)
		return cmd.Run()
	}

	// 如果输入不是PNG，需要先保存为PNG
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建输出文件失败: %v", err)
	}
	defer outputFile.Close()

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(outputFile, img); err != nil {
		return fmt.Errorf("PNG编码失败: %v", err)
	}

	// 使用zopflipng进一步压缩
	cmd := exec.Command("zopflipng", "-m", "-y", outputPath, outputPath+".tmp")
	if err := cmd.Run(); err != nil {
		return err
	}

	// 替换原文件
	return os.Rename(outputPath+".tmp", outputPath)
}

// commandExists 检查命令是否存在
func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func resizeImage(img image.Image, options *CompressOptions) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// 计算新的尺寸
	newWidth, newHeight := width, height

	if options.MaxWidth > 0 && width > options.MaxWidth {
		if options.KeepAspect {
			ratio := float64(options.MaxWidth) / float64(width)
			newWidth = options.MaxWidth
			newHeight = int(float64(height) * ratio)
		} else {
			newWidth = options.MaxWidth
		}
	}

	if options.MaxHeight > 0 && newHeight > options.MaxHeight {
		if options.KeepAspect {
			ratio := float64(options.MaxHeight) / float64(newHeight)
			newWidth = int(float64(newWidth) * ratio)
			newHeight = options.MaxHeight
		} else {
			newHeight = options.MaxHeight
		}
	}

	// 如果尺寸没有变化，直接返回原图
	if newWidth == width && newHeight == height {
		return img
	}

	// 创建新图片
	newImg := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

	// 使用高质量的缩放算法
	draw.ApproxBiLinear.Scale(newImg, newImg.Bounds(), img, img.Bounds(), draw.Over, nil)

	return newImg
}

func getOriginalFormat(inputPath string) string {
	ext := strings.ToLower(filepath.Ext(inputPath))
	return ext[1:]
}

func getOutputFormat(inputPath string, options *CompressOptions) string {
	ext := strings.ToLower(filepath.Ext(inputPath))

	// 根据输入格式和选项确定输出格式
	switch ext {
	case ".png":
		if options.Quality < 80 {
			// 如果质量要求不高，转换为JPEG可能更小
			return "jpeg"
		}
		return "png"
	case ".jpg", ".jpeg":
		return "jpeg"
	default:
		// 默认转换为JPEG
		return "jpeg"
	}
}

func isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return supportedFormats[ext]
}
