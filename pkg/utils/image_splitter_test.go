package utils

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// createTestImage 创建指定尺寸的测试图片文件（PNG格式）
func createTestImage(t *testing.T, dir string, name string, width, height int) string {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// 填充不同颜色的区块，便于视觉验证
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8((x * 255) / width)
			g := uint8((y * 255) / height)
			b := uint8(128)
			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	filePath := filepath.Join(dir, name)
	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("无法创建测试图片: %v", err)
	}
	defer file.Close()

	if err := png.Encode(file, img); err != nil {
		t.Fatalf("无法编码测试图片: %v", err)
	}

	return filePath
}

func TestSplitGridImage_3x3(t *testing.T) {
	tmpDir := t.TempDir()
	imgPath := createTestImage(t, tmpDir, "test_900x900.png", 900, 900)

	subImages, err := SplitGridImage(imgPath, 3, 3)
	if err != nil {
		t.Fatalf("SplitGridImage 失败: %v", err)
	}

	if len(subImages) != 9 {
		t.Fatalf("期望 9 张子图，实际 %d 张", len(subImages))
	}

	// 验证每块子图的尺寸为 300x300
	for i, img := range subImages {
		bounds := img.Bounds()
		if bounds.Dx() != 300 || bounds.Dy() != 300 {
			t.Errorf("子图 %d 尺寸错误: 期望 300x300，实际 %dx%d", i, bounds.Dx(), bounds.Dy())
		}
	}
}

func TestSplitGridImage_NonSquare(t *testing.T) {
	tmpDir := t.TempDir()
	imgPath := createTestImage(t, tmpDir, "test_1920x1080.png", 1920, 1080)

	subImages, err := SplitGridImage(imgPath, 3, 3)
	if err != nil {
		t.Fatalf("SplitGridImage 失败: %v", err)
	}

	if len(subImages) != 9 {
		t.Fatalf("期望 9 张子图，实际 %d 张", len(subImages))
	}

	// 1920 / 3 = 640, 1080 / 3 = 360
	// 前两列宽 640，最后一列宽 640（1920 - 640*2 = 640）
	// 前两行高 360，最后一行高 360（1080 - 360*2 = 360）
	expectedWidths := []int{640, 640, 640}
	expectedHeights := []int{360, 360, 360}

	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			idx := r*3 + c
			bounds := subImages[idx].Bounds()
			if bounds.Dx() != expectedWidths[c] {
				t.Errorf("子图 [%d,%d] 宽度错误: 期望 %d，实际 %d", r, c, expectedWidths[c], bounds.Dx())
			}
			if bounds.Dy() != expectedHeights[r] {
				t.Errorf("子图 [%d,%d] 高度错误: 期望 %d，实际 %d", r, c, expectedHeights[r], bounds.Dy())
			}
		}
	}
}

func TestSplitGridImage_NotDivisible(t *testing.T) {
	tmpDir := t.TempDir()
	// 100 / 3 = 33 余 1, 所以前两列宽 33，最后一列宽 34
	imgPath := createTestImage(t, tmpDir, "test_100x100.png", 100, 100)

	subImages, err := SplitGridImage(imgPath, 3, 3)
	if err != nil {
		t.Fatalf("SplitGridImage 失败: %v", err)
	}

	if len(subImages) != 9 {
		t.Fatalf("期望 9 张子图，实际 %d 张", len(subImages))
	}

	// baseW = 100/3 = 33, baseH = 100/3 = 33
	// 前两列宽 33，最后一列宽 100-33*2 = 34
	// 前两行高 33，最后一行高 100-33*2 = 34
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			idx := r*3 + c
			bounds := subImages[idx].Bounds()

			expectedW := 33
			if c == 2 {
				expectedW = 34 // 最后一列包含剩余像素
			}
			expectedH := 33
			if r == 2 {
				expectedH = 34 // 最后一行包含剩余像素
			}

			if bounds.Dx() != expectedW {
				t.Errorf("子图 [%d,%d] 宽度错误: 期望 %d，实际 %d", r, c, expectedW, bounds.Dx())
			}
			if bounds.Dy() != expectedH {
				t.Errorf("子图 [%d,%d] 高度错误: 期望 %d，实际 %d", r, c, expectedH, bounds.Dy())
			}
		}
	}
}

func TestSplitGridImage_InvalidParams(t *testing.T) {
	tmpDir := t.TempDir()
	imgPath := createTestImage(t, tmpDir, "test.png", 100, 100)

	tests := []struct {
		name string
		rows int
		cols int
	}{
		{"零行", 0, 3},
		{"零列", 3, 0},
		{"负行", -1, 3},
		{"负列", 3, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := SplitGridImage(imgPath, tt.rows, tt.cols)
			if err == nil {
				t.Errorf("期望参数校验失败，但未返回错误")
			}
		})
	}
}

func TestSplitGridImage_FileNotExist(t *testing.T) {
	_, err := SplitGridImage("/nonexistent/image.png", 3, 3)
	if err == nil {
		t.Fatal("期望文件不存在错误，但未返回错误")
	}
}

func TestSaveSubImages_JPEG(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	// 创建测试子图
	subImages := make([]image.Image, 4)
	for i := range subImages {
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		for y := 0; y < 100; y++ {
			for x := 0; x < 100; x++ {
				img.Set(x, y, color.RGBA{R: uint8(i * 60), G: 100, B: 200, A: 255})
			}
		}
		subImages[i] = img
	}

	paths, err := SaveSubImages(subImages, outputDir, "panel", "jpeg")
	if err != nil {
		t.Fatalf("SaveSubImages 失败: %v", err)
	}

	if len(paths) != 4 {
		t.Fatalf("期望 4 个文件路径，实际 %d 个", len(paths))
	}

	// 验证文件存在且可读
	for i, p := range paths {
		file, err := os.Open(p)
		if err != nil {
			t.Errorf("无法打开保存的文件 %s: %v", p, err)
			continue
		}

		img, err := jpeg.Decode(file)
		file.Close()
		if err != nil {
			t.Errorf("无法解码 JPEG 文件 %s: %v", p, err)
			continue
		}

		bounds := img.Bounds()
		if bounds.Dx() != 100 || bounds.Dy() != 100 {
			t.Errorf("文件 %d 尺寸错误: 期望 100x100，实际 %dx%d", i, bounds.Dx(), bounds.Dy())
		}
	}
}

func TestSaveSubImages_PNG(t *testing.T) {
	tmpDir := t.TempDir()
	outputDir := filepath.Join(tmpDir, "output")

	subImages := make([]image.Image, 2)
	for i := range subImages {
		img := image.NewRGBA(image.Rect(0, 0, 50, 50))
		subImages[i] = img
	}

	paths, err := SaveSubImages(subImages, outputDir, "tile", "png")
	if err != nil {
		t.Fatalf("SaveSubImages 失败: %v", err)
	}

	if len(paths) != 2 {
		t.Fatalf("期望 2 个文件路径，实际 %d 个", len(paths))
	}

	// 验证 PNG 文件可读
	for _, p := range paths {
		file, err := os.Open(p)
		if err != nil {
			t.Errorf("无法打开 PNG 文件 %s: %v", p, err)
			continue
		}
		_, err = png.Decode(file)
		file.Close()
		if err != nil {
			t.Errorf("无法解码 PNG 文件 %s: %v", p, err)
		}
	}
}

func TestSaveSubImages_InvalidFormat(t *testing.T) {
	subImages := []image.Image{image.NewRGBA(image.Rect(0, 0, 10, 10))}
	_, err := SaveSubImages(subImages, t.TempDir(), "test", "bmp")
	if err == nil {
		t.Fatal("期望格式校验失败，但未返回错误")
	}
}

func TestSaveSubImages_Empty(t *testing.T) {
	_, err := SaveSubImages(nil, t.TempDir(), "test", "png")
	if err == nil {
		t.Fatal("期望空列表校验失败，但未返回错误")
	}
}

func TestSplitAndSave(t *testing.T) {
	tmpDir := t.TempDir()
	imgPath := createTestImage(t, tmpDir, "grid.png", 900, 900)
	outputDir := filepath.Join(tmpDir, "split_output")

	paths, err := SplitAndSave(imgPath, 3, 3, outputDir, "cell", "png")
	if err != nil {
		t.Fatalf("SplitAndSave 失败: %v", err)
	}

	if len(paths) != 9 {
		t.Fatalf("期望 9 个文件，实际 %d 个", len(paths))
	}

	// 验证每个文件存在且尺寸正确
	for i, p := range paths {
		file, err := os.Open(p)
		if err != nil {
			t.Errorf("无法打开文件 %s: %v", p, err)
			continue
		}

		img, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Errorf("无法解码文件 %s: %v", p, err)
			continue
		}

		bounds := img.Bounds()
		if bounds.Dx() != 300 || bounds.Dy() != 300 {
			t.Errorf("文件 %d 尺寸错误: 期望 300x300，实际 %dx%d", i, bounds.Dx(), bounds.Dy())
		}
	}

	// 验证文件命名格式
	for i, p := range paths {
		expectedName := filepath.Join(outputDir, "cell_"+string(rune('0'+i))+".png")
		_ = expectedName // 文件名由 fmt.Sprintf 生成
		base := filepath.Base(p)
		expected := "cell_" + itoa(i) + ".png"
		if base != expected {
			t.Errorf("文件名错误: 期望 %s，实际 %s", expected, base)
		}
	}
}

// itoa 简单的整数转字符串（避免引入 strconv 包）
func itoa(i int) string {
	if i < 10 {
		return string(rune('0' + i))
	}
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}

func TestSplitAndSave_JPEG(t *testing.T) {
	tmpDir := t.TempDir()
	imgPath := createTestImage(t, tmpDir, "grid.png", 600, 600)
	outputDir := filepath.Join(tmpDir, "jpeg_output")

	paths, err := SplitAndSave(imgPath, 2, 2, outputDir, "quad", "jpeg")
	if err != nil {
		t.Fatalf("SplitAndSave JPEG 失败: %v", err)
	}

	if len(paths) != 4 {
		t.Fatalf("期望 4 个文件，实际 %d 个", len(paths))
	}

	// 验证 JPEG 文件可读
	for _, p := range paths {
		file, err := os.Open(p)
		if err != nil {
			t.Errorf("无法打开 JPEG 文件 %s: %v", p, err)
			continue
		}
		_, err = jpeg.Decode(file)
		file.Close()
		if err != nil {
			t.Errorf("无法解码 JPEG 文件 %s: %v", p, err)
		}
	}
}
