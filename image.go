package main

import (
	"image"
	"image/color"
	_ "image/jpeg" // _ means: just add support for this format
	_ "image/png"
	"os"
	"strings"
)

const ramp = " .:-=+*#%&@"

func toASCII(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return "", err
	}
	b := img.Bounds()
	w := 50
	h := max(1, b.Dy()*w/b.Dx()/2)
	if h > 15 {
		w, h = max(1, w*15/h), 25
	}

	var out strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.At(b.Min.X+x*b.Dx()/w, b.Min.Y+y*b.Dy()/h)
			gray := int(color.GrayModel.Convert(c).(color.Gray).Y)
			out.WriteByte(ramp[gray*(len(ramp)-1)/255])
		}
		out.WriteByte('\n')
	}
	return out.String(), nil
}
