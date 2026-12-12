package optionsparser

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/imgproxy/imgproxy/v4/options"
	"github.com/imgproxy/imgproxy/v4/options/keys"
)

const (
	colourMatrixSize      = 12
	colourMatrixMaxWeight = 16
	colourMatrixMaxOffset = 4080
)

// applyColourMatrixOption parses `colour_matrix:%r1:%r2:%r3:%r4:%g1:...:%b4`, a row-major 3x4
// affine matrix applied to every pixel's colour. The first three numbers of a row weigh the
// source red, green and blue; the fourth is an offset in 8-bit levels.
func (p *Parser) applyColourMatrixOption(ctx context.Context, o *options.Options, args []string) error {
	expected := "12 numbers: weights in range -16 to 16, offsets in range -4080 to 4080"

	if len(args) != colourMatrixSize {
		return newInvalidArgumentError(ctx, keys.ColourMatrix, strings.Join(args, ":"), expected)
	}

	m := make([]float64, colourMatrixSize)

	for i, arg := range args {
		limit := float64(colourMatrixMaxWeight)
		if i%4 == 3 {
			limit = colourMatrixMaxOffset
		}

		f, err := strconv.ParseFloat(arg, 64)
		if err != nil || math.IsNaN(f) || f < -limit || f > limit {
			return newInvalidArgumentError(ctx, keys.ColourMatrix, arg, expected)
		}

		m[i] = f
	}

	o.Set(keys.ColourMatrix, m)

	return nil
}
