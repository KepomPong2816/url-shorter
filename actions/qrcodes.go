package actions

import (
	"bytes"
	"fmt"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

func NormalizeQRSize(size int) int {
	switch size {
	case 256, 512, 1024:
		return size
	default:
		return 512
	}
}

func GenerateQRPNG(targetURL string, size int) ([]byte, error) {
	qr, err := qrcode.New(targetURL, qrcode.Medium)
	if err != nil {
		return nil, fmt.Errorf("create qr code: %w", err)
	}

	png, err := qr.PNG(NormalizeQRSize(size))
	if err != nil {
		return nil, fmt.Errorf("encode qr png: %w", err)
	}

	return png, nil
}

func GenerateQRSVG(targetURL string, size int) (string, error) {
	qr, err := qrcode.New(targetURL, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("create qr code: %w", err)
	}

	bitmap := qr.Bitmap()
	dimension := len(bitmap)
	normalizedSize := NormalizeQRSize(size)

	var buf bytes.Buffer
	fmt.Fprintf(
		&buf,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges" role="img" aria-label="QR Code">`,
		dimension, dimension, normalizedSize, normalizedSize,
	)
	fmt.Fprintf(&buf, `<rect width="%d" height="%d" fill="#ffffff"/>`, dimension, dimension)

	var path strings.Builder
	for y, row := range bitmap {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&path, "M%d,%dh1v1h-1z", x, y)
			}
		}
	}

	if path.Len() > 0 {
		fmt.Fprintf(&buf, `<path d="%s" fill="#0f172a"/>`, path.String())
	}
	buf.WriteString(`</svg>`)

	return buf.String(), nil
}
