package processing_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ColourMatrixTestSuite struct {
	testSuite
}

type colourMatrixOpts struct {
	image  string
	matrix []float64
}

func (o colourMatrixOpts) ImagePath() string { return o.image }

func (o colourMatrixOpts) URLOptions() string {
	if o.matrix == nil {
		return "format:png"
	}

	parts := make([]string, len(o.matrix))
	for i, v := range o.matrix {
		parts[i] = fmt.Sprintf("%g", v)
	}

	return "colour_matrix:" + strings.Join(parts, ":") + "/format:png"
}

func (s *ColourMatrixTestSuite) decode(o colourMatrixOpts) image.Image {
	data := s.processImage(o)
	defer data.Close()

	img, err := png.Decode(data.Reader())
	s.Require().NoError(err)

	return img
}

func mapChannel(in color.NRGBA, row []float64) float64 {
	return float64(in.R)*row[0] + float64(in.G)*row[1] + float64(in.B)*row[2] + row[3]
}

// Every colour goes through the matrix, rounded to the nearest level and clamped, and alpha does
// not move.
func (s *ColourMatrixTestSuite) TestMapsColourChannelsOnly() {
	matrices := map[string][]float64{
		"identity": {1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0},
		"contrast": {1.5, 0, 0, -63.75, 0, 1.5, 0, -63.75, 0, 0, 1.5, -63.75},
		"grey":     {0.25, 0.5, 0.25, 0, 0.25, 0.5, 0.25, 0, 0.25, 0.5, 0.25, 0},
		"invert":   {-1, 0, 0, 255, 0, -1, 0, 255, 0, 0, -1, 255},
		"swap":     {0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 0, 0},
	}

	for _, src := range []string{"test1.png", "geometry.png"} {
		base := s.decode(colourMatrixOpts{src, nil})

		for name, m := range matrices {
			s.Run(src+"_"+name, func() {
				got := s.decode(colourMatrixOpts{src, m})
				s.Require().Equal(base.Bounds(), got.Bounds())

				b := base.Bounds()
				for y := b.Min.Y; y < b.Max.Y; y++ {
					for x := b.Min.X; x < b.Max.X; x++ {
						in, _ := color.NRGBAModel.Convert(base.At(x, y)).(color.NRGBA)
						out, _ := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)

						s.Require().Equal(in.A, out.A, "alpha at %d,%d", x, y)
						// A fully transparent pixel has no colour to compare.
						if in.A == 0 {
							continue
						}

						for ch, have := range []uint8{out.R, out.G, out.B} {
							exact := mapChannel(in, m[ch*4:ch*4+4])
							want := min(255, max(0, math.RoundToEven(exact)))
							// An exact half may round either way in floating point.
							s.Require().InDelta(want, float64(have), 0.5+1e-6, "channel %d at %d,%d", ch, x, y)
						}
					}
				}
			})
		}
	}
}

func TestColourMatrix(t *testing.T) {
	suite.Run(t, new(ColourMatrixTestSuite))
}
