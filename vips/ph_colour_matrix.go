package vips

/*
#include "ph_colour_matrix.h"
*/
import "C"

// ColourMatrix maps each pixel's colour through a row-major 3x4 affine matrix whose offsets are in
// 8-bit levels, rounding to the nearest level and clamping to the valid range.
func (img *Image) ColourMatrix(m [12]float64) error {
	var tmp *C.VipsImage

	cm := [12]C.double{}
	for i, v := range m {
		cm[i] = C.double(v)
	}

	if C.ph_colour_matrix(img.VipsImage, &tmp, &cm[0]) != 0 {
		return Error()
	}

	img.swapAndUnref(tmp)

	return nil
}
