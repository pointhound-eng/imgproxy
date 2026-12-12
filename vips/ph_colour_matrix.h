#ifndef PH_COLOUR_MATRIX_H
#define PH_COLOUR_MATRIX_H

#include <vips/vips.h>

int ph_colour_matrix(VipsImage *in, VipsImage **out, double *m);

#endif
