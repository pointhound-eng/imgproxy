package optionsparser

import (
	"context"
	"strconv"

	"github.com/imgproxy/imgproxy/v4/options"
	"github.com/imgproxy/imgproxy/v4/options/keys"
)

// applyBrightnessOption parses `brightness:%shift`, a shift in 8-bit levels added to every colour
// channel. Fractions are allowed so imgix's `bri` (2.56 levels per unit) maps without rounding.
func (p *Parser) applyBrightnessOption(ctx context.Context, o *options.Options, args []string) error {
	if err := p.ensureMaxArgs(ctx, keys.Brightness, args, 1); err != nil {
		return err
	}

	f, err := strconv.ParseFloat(args[0], 64)
	if err != nil || f < -255 || f > 255 {
		return newInvalidArgumentError(ctx, keys.Brightness, args[0], "number in range -255 to 255")
	}

	o.Set(keys.Brightness, f)

	return nil
}
