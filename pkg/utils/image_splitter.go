package utils

import (
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// SplitGridImage 将图片按 rows x cols 切割为子图
// imagePath: 源图路径
// rows, cols: 行列数（九宫格为 3, 3）
// 返回切割后的子图列表（从左到右、从上到下排列）
func SplitGridImage(imagePath string, rows, cols int) ([]image.Image, error) {
	if rows <= 0 || cols <= 0 {
		return nil, fmt.Errorf("行列数必须大于0，当前 rows=%d, cols=%d", rows, cols)
	}

	// 打开图片文件
	file, err := os.Open(imagePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开图片文件 %s: %w", imagePath, err)
	}
	defer file.Close()

	// 解码图片（自动识别格式）
	srcImg, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("无法解码图片 %s: %w", imagePath, err)
	}

	bounds := srcImg.Bounds()
	imgWidth := bounds.Dx()
	imgHeight := bounds.Dy()

	// 计算每个子图的基础宽高
	baseW := imgWidth / cols
	baseH := imgHeight / rows

	if baseW == 0 || baseH == 0 {
		return nil, fmt.Errorf("图片尺寸 %dx%d 太小，无法按 %dx%d 切割", imgWidth, imgHeight, rows, cols)
	}

	subImages := make([]image.Image, 0, rows*cols)

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			// 计算当前子图的起始坐标
			x0 := bounds.Min.X + c*baseW
			y0 := bounds.Min.Y + r*baseH

			// 计算当前子图的结束坐标
			// 最后一列/行包含剩余像素，处理不能整除的情况
			var x1, y1 int
			if c == cols-1 {
				x1 = bounds.Max.X
			} else {
				x1 = x0 + baseW
			}
			if r == rows-1 {
				y1 = bounds.Max.Y
			} else {
				y1 = y0 + baseH
			}

			// 裁剪子图
			subRect := image.Rect(0, 0, x1-x0, y1-y0)
			subImg := image.NewRGBA(subRect)
			draw.Draw(subImg, subRect, srcImg, image.Pt(x0, y0), draw.Src)

			subImages = append(subImages, subImg)
		}
	}

	return subImages, nil
}

// SaveSubImages 将子图保存到指定目录
// subImages: 子图列表
// outputDir: 输出目录
// prefix: 文件名前缀
// format: 输出格式 "jpeg" 或 "png"
// 返回保存的文件路径列表
func SaveSubImages(subImages []image.Image, outputDir, prefix, format string) ([]string, error) {
	if len(subImages) == 0 {
		return nil, fmt.Errorf("子图列表为空")
	}

	format = strings.ToLower(format)
	if format != "jpeg" && format != "jpg" && format != "png" {
		return nil, fmt.Errorf("不支持的图片格式: %s，仅支持 jpeg/jpg/png", format)
	}

	// 确保输出目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("无法创建输出目录 %s: %w", outputDir, err)
	}

	// 统一扩展名
	ext := format
	if ext == "jpg" {
		ext = "jpeg"
	}

	paths := make([]string, 0, len(subImages))

	for i, img := range subImages {
		filename := fmt.Sprintf("%s_%d.%s", prefix, i, ext)
		filePath := filepath.Join(outputDir, filename)

		file, err := os.Create(filePath)
		if err != nil {
			return paths, fmt.Errorf("无法创建文件 %s: %w", filePath, err)
		}

		switch ext {
		case "jpeg":
			err = jpeg.Encode(file, img, &jpeg.Options{Quality: 95})
		case "png":
			err = png.Encode(file, img)
		}

		file.Close()
		if err != nil {
			return paths, fmt.Errorf("无法编码图片 %s: %w", filePath, err)
		}

		paths = append(paths, filePath)
	}

	return paths, nil
}

// SplitAndSave 便捷方法：切割并保存
// imagePath: 源图路径
// rows, cols: 行列数
// outputDir: 输出目录
// prefix: 文件名前缀
// format: 输出格式 "jpeg" 或 "png"
func SplitAndSave(imagePath string, rows, cols int, outputDir, prefix, format string) ([]string, error) {
	subImages, err := SplitGridImage(imagePath, rows, cols)
	if err != nil {
		return nil, err
	}
	return SaveSubImages(subImages, outputDir, prefix, format)
}
