#include "ph_colour_matrix.h"

/* Maps each pixel's colour through a 3x4 affine matrix, row-major: the new red is
 * m[0]*r + m[1]*g + m[2]*b + m[3], and so on. Offsets are in 8-bit levels. The result is rounded
 * to the nearest level and clamped to the band format's range. The alpha band is left alone. */
int
ph_colour_matrix(VipsImage *in, VipsImage **out, double *m)
{
  double weights[9], ones[3] = { 1.0, 1.0, 1.0 }, offsets[3];
  int has_alpha = vips_image_hasalpha(in);
  int colour_bands = has_alpha ? in->Bands - 1 : in->Bands;
  double scale;

  if (colour_bands != 3) {
    vips_error("ph_colour_matrix", "unsupported colour band count %d", colour_bands);
    return 1;
  }

  switch (in->BandFmt) {
  case VIPS_FORMAT_UCHAR:
    scale = 1.0;
    break;
  case VIPS_FORMAT_USHORT:
    scale = 257.0;
    break;
  default:
    vips_error("ph_colour_matrix", "unsupported band format %d", in->BandFmt);
    return 1;
  }

  for (int row = 0; row < 3; row++) {
    for (int col = 0; col < 3; col++)
      weights[row * 3 + col] = m[row * 4 + col];
    offsets[row] = m[row * 4 + 3] * scale;
  }

  VipsImage *base = vips_image_new();
  VipsImage **t = (VipsImage **) vips_object_local_array(VIPS_OBJECT(base), 7);

  if (!(t[0] = vips_image_new_matrix_from_array(3, 3, weights, 9))) {
    VIPS_UNREF(base);
    return 1;
  }

  if (
      vips_extract_band(in, &t[1], 0, "n", 3, NULL) ||
      vips_recomb(t[1], &t[2], t[0], NULL) ||
      vips_linear(t[2], &t[3], ones, offsets, 3, NULL) ||
      vips_round(t[3], &t[4], VIPS_OPERATION_ROUND_RINT, NULL) ||
      vips_cast(t[4], &t[5], in->BandFmt, NULL)) {
    VIPS_UNREF(base);
    return 1;
  }

  if (has_alpha) {
    if (
        vips_extract_band(in, &t[6], 3, NULL) ||
        vips_bandjoin2(t[5], t[6], out, NULL)) {
      VIPS_UNREF(base);
      return 1;
    }
  }
  else {
    *out = t[5];
    g_object_ref(*out);
  }

  /* The pieces were split out of the input, so its interpretation has to be put back. */
  (*out)->Type = in->Type;

  VIPS_UNREF(base);
  return 0;
}
