package image

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"

	"github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/provider"
)

// Image provides methods for generating random dummy images.
//
// ランダムなダミー画像を生成するメソッドを提供する構造体。
type Image struct {
	reporter *log.Reporter
	data     *provider.Images
}

// New creates a new Image instance with the given random source and global data.
//
// 指定されたランダムソースとグローバルデータで新しいImageインスタンスを作成する。
func New(rand *core.Rand, global *provider.Global) *Image {
	var reporter *log.Reporter
	if rand == nil {
		reporter = log.NewReporter(log.DefaultLogger(), nil)
	} else {
		reporter = rand.Reporter()
	}
	return &Image{
		reporter: reporter,
		data:     global.Images,
	}
}

// ImageFormat represents the image file format.
//
// 画像ファイルのフォーマットを表す型。
type ImageFormat string

const (
	JPG = ImageFormat("jpg")
	PNG = ImageFormat("png")
	GIF = ImageFormat("gif")
)

// MaxHeightWidth is the maximum allowed width and height in pixels (3840px).
//
// 許可される最大の幅と高さ（3840ピクセル）。
const MaxHeightWidth = 3840

// Binary generates a white blank image as binary data.
// Width and height should be 3840px or less.
// Negative dimensions return an error.
//
// 白い空白画像をバイナリデータとして生成する。
// 幅と高さは3840ピクセル以下にすること。
func (i *Image) Binary(width int, height int, format ImageFormat) ([]byte, error) {
	return i.binary(width, height, format)
}

func (i *Image) binary(width, height int, format ImageFormat) ([]byte, error) {
	if width < 0 || height < 0 {
		return nil, fmt.Errorf("image dimensions must be non-negative (width %d, height %d)", width, height)
	}

	// Attribute warnings to Binary, Object, or Base64.
	const callerSkip = 2
	imgWidth := width
	if width > MaxHeightWidth {
		imgWidth = MaxHeightWidth
		i.reporter.GeneralError("Image width is too large, it will be set to 3840px", callerSkip)
	}
	imgHeight := height
	if height > MaxHeightWidth {
		imgHeight = MaxHeightWidth
		i.reporter.GeneralError("Image height is too large, it will be set to 3840px", callerSkip)
	}

	img := image.NewRGBA(image.Rect(0, 0, imgWidth, imgHeight))

	// Set each pixel color to white
	for y := 0; y < imgHeight; y++ {
		for x := 0; x < imgWidth; x++ {
			img.Set(x, y, color.RGBA{255, 255, 255, 255})
		}
	}

	buf := new(bytes.Buffer)
	var err error
	switch format {
	case JPG:
		err = jpeg.Encode(buf, img, nil)
	case PNG:
		err = png.Encode(buf, img)
	case GIF:
		err = gif.Encode(buf, img, nil)
	default:
		// default to jpg
		err = jpeg.Encode(buf, img, nil)
		i.reporter.GeneralError("Image format must be either [image.JPG], [image.PNG] or [image.GIF]. If not any of those, it defaults to JPG.", callerSkip)
	}

	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Object generates a white blank image as an image.Image object.
// Width and height should be 3840px or less.
// Negative dimensions return an error.
//
// 白い空白画像をimage.Imageオブジェクトとして生成する。
// 幅と高さは3840ピクセル以下にすること。
func (i *Image) Object(width int, height int, format ImageFormat) (image.Image, error) {
	binary, err := i.binary(width, height, format)
	if err != nil {
		return nil, err
	}

	obj, _, errDecode := image.Decode(bytes.NewReader(binary))
	return obj, errDecode
}

// Base64 generates a white blank image as a Base64-encoded string.
// Width and height should be 3840px or less.
// Negative dimensions return an error.
//
// 白い空白画像をBase64エンコードされた文字列として生成する。
// 幅と高さは3840ピクセル以下にすること。
func (i *Image) Base64(width int, height int, format ImageFormat) (string, error) {
	img, err := i.binary(width, height, format)

	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(img), nil
}
