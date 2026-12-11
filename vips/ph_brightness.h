#ifndef PH_BRIGHTNESS_H
#define PH_BRIGHTNESS_H

#include <vips/vips.h>

int ph_brightness(VipsImage *in, VipsImage **out, double shift);

#endif
