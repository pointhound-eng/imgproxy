package processing

import (
	"github.com/imgproxy/imgproxy/v4/options"
	"github.com/imgproxy/imgproxy/v4/options/keys"
)

func (po ProcessingOptions) ColourMatrix() []float64 {
	return options.Get(po.Options, keys.ColourMatrix, []float64(nil))
}

// applyColourMatrix maps colours through the requested matrix in sRGB, after the other filters and
// before brightness.
func (p *Processor) applyColourMatrix(c *Context) error {
	m := c.PO.ColourMatrix()

	if len(m) != 12 {
		return nil
	}

	if err := c.Img.RgbColourspace(); err != nil {
		return err
	}

	if err := c.Img.ColourMatrix([12]float64(m)); err != nil {
		return err
	}

	return c.Img.CopyMemory()
}
