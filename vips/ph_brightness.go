package vips

/*
#include "ph_brightness.h"
*/
import "C"

// Brightness adds shift (in 8-bit levels) to every colour channel, clamping to the valid range.
func (img *Image) Brightness(shift float64) error {
	var tmp *C.VipsImage

	if C.ph_brightness(img.VipsImage, &tmp, C.double(shift)) != 0 {
		return Error()
	}

	img.swapAndUnref(tmp)

	return nil
}
