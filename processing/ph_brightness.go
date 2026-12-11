package processing

import "github.com/imgproxy/imgproxy/v4/options/keys"

func (po ProcessingOptions) Brightness() float64 {
	return po.GetFloat(keys.Brightness, 0.0)
}

// applyBrightness shifts the colour channels in sRGB, after the other filters, the way imgix
// applies `bri` to its encoded output.
func (p *Processor) applyBrightness(c *Context) error {
	brightness := c.PO.Brightness()

	if brightness == 0 {
		return nil
	}

	if err := c.Img.RgbColourspace(); err != nil {
		return err
	}

	if err := c.Img.Brightness(brightness); err != nil {
		return err
	}

	return c.Img.CopyMemory()
}
