# 图片压缩工具

一个用Go语言编写的图片压缩工具，支持批量压缩和单文件压缩。

## 功能特性

- 🖼️ 支持多种图片格式：JPEG、PNG、GIF、BMP、WebP
- 📏 可调整图片尺寸（保持宽高比）
- 🎯 可调节JPEG质量（1-100）
- 📁 支持批量处理整个目录
- 🔄 自动格式转换优化
- 💾 保持目录结构

## 安装依赖

```bash
go mod tidy
```

## 编译程序

```bash
go build -o image_compressor image_compressor.go
```

## 使用方法

### 基本用法

```bash
# 压缩单个文件
./image_compressor -input photo.jpg

# 压缩整个目录
./image_compressor -input ./images

# 指定输出目录
./image_compressor -input ./images -output ./compressed
```

### 高级选项

```bash
# 设置JPEG质量为70，最大宽度1920像素
./image_compressor -input ./images -quality 70 -width 1920

# 设置最大高度1080像素，保持宽高比
./image_compressor -input ./images -height 1080 -keep-aspect

# 强制输出为PNG格式
./image_compressor -input photo.jpg -format png

# 不保持宽高比，强制调整尺寸
./image_compressor -input ./images -width 800 -height 600 -keep-aspect=false
```

### 参数说明

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-input` | 输入图片路径或目录 | 必需 |
| `-output` | 输出目录 | 原目录下的compressed文件夹 |
| `-quality` | JPEG质量 (1-100) | 80 |
| `-width` | 最大宽度 (0=保持原尺寸) | 0 |
| `-height` | 最大高度 (0=保持原尺寸) | 0 |
| `-format` | 输出格式 (jpeg, png, auto) | auto |
| `-keep-aspect` | 保持宽高比 | true |

## 使用示例

### 示例1：压缩项目中的图片

```bash
# 压缩XYBank_Mobile项目中的所有图片
./image_compressor -input ./XYBank_Mobile/src/images -quality 75 -width 1200
```

### 示例2：批量压缩并调整尺寸

```bash
# 将所有图片压缩到1080p分辨率
./image_compressor -input ./photos -height 1080 -quality 85
```

### 示例3：转换为特定格式

```bash
# 将所有图片转换为JPEG格式，质量60
./image_compressor -input ./images -format jpeg -quality 60
```

## 输出说明

- 单文件压缩：在原文件同目录下生成 `文件名_compressed.扩展名`
- 目录压缩：在指定输出目录下保持原目录结构
- 默认输出目录：`原目录/compressed/`

## 注意事项

1. 程序会自动跳过输出目录，避免重复处理
2. 支持递归处理子目录
3. 使用高质量的缩放算法（双线性插值）
4. 自动选择最优输出格式
5. 保持原文件的目录结构

## 系统要求

- Go 1.21 或更高版本
- 支持的操作系统：Windows、macOS、Linux
