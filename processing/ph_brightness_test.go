package processing_test

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"

	"github.com/stretchr/testify/suite"
)

type BrightnessTestSuite struct {
	testSuite
}

type brightnessOpts struct {
	image string
	shift float64
}

func (o brightnessOpts) ImagePath() string { return o.image }

func (o brightnessOpts) URLOptions() string {
	return fmt.Sprintf("brightness:%g/format:png", o.shift)
}

func (s *BrightnessTestSuite) decode(o brightnessOpts) image.Image {
	data := s.processImage(o)
	defer data.Close()

	img, err := png.Decode(data.Reader())
	s.Require().NoError(err)

	return img
}

// A fractional result rounds down, as imgix does.
func clampShift(v uint8, shift float64) uint8 {
	return uint8(min(255, max(0, math.Floor(float64(v)+shift))))
}

// Every colour channel moves by exactly the shift, clamped, and alpha does not move.
func (s *BrightnessTestSuite) TestShiftsColourChannelsOnly() {
	for _, src := range []string{"test1.png", "geometry.png"} {
		base := s.decode(brightnessOpts{src, 0})

		for _, shift := range []float64{-200, -25.6, 25.6, 94.72, 200} {
			s.Run(fmt.Sprintf("%s_%g", src, shift), func() {
				got := s.decode(brightnessOpts{src, shift})
				s.Require().Equal(base.Bounds(), got.Bounds())

				b := base.Bounds()
				for y := b.Min.Y; y < b.Max.Y; y++ {
					for x := b.Min.X; x < b.Max.X; x++ {
						in, _ := color.NRGBAModel.Convert(base.At(x, y)).(color.NRGBA)
						out, _ := color.NRGBAModel.Convert(got.At(x, y)).(color.NRGBA)

						want := color.NRGBA{
							R: clampShift(in.R, shift),
							G: clampShift(in.G, shift),
							B: clampShift(in.B, shift),
							A: in.A,
						}
						// A fully transparent pixel has no colour to compare.
						if in.A == 0 {
							s.Require().Equal(uint8(0), out.A, "alpha at %d,%d", x, y)
							continue
						}
						s.Require().Equal(want, out, "pixel at %d,%d", x, y)
					}
				}
			})
		}
	}
}

func TestBrightness(t *testing.T) {
	suite.Run(t, new(BrightnessTestSuite))
}
