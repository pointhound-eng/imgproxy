#include "ph_brightness.h"

#define PH_MAX_BANDS 4

/* Adds `shift` (in 8-bit levels) to every colour band and clamps to the band format's range.
 * The alpha band is left alone. */
int
ph_brightness(VipsImage *in, VipsImage **out, double shift)
{
  double a[PH_MAX_BANDS], b[PH_MAX_BANDS];
  int bands = in->Bands;
  int colour_bands = vips_image_hasalpha(in) ? bands - 1 : bands;
  double scale;

  if (bands > PH_MAX_BANDS) {
    vips_error("ph_brightness", "unsupported band count %d", bands);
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
    vips_error("ph_brightness", "unsupported band format %d", in->BandFmt);
    return 1;
  }

  for (int i = 0; i < bands; i++) {
    a[i] = 1.0;
    b[i] = i < colour_bands ? shift * scale : 0.0;
  }

  VipsImage *base = vips_image_new();
  VipsImage **t = (VipsImage **) vips_object_local_array(VIPS_OBJECT(base), 2);

  /* vips_linear returns float and vips_cast truncates toward zero while clipping. imgix rounds a
   * fractional result down, so floor first. */
  if (
      vips_linear(in, &t[0], a, b, bands, NULL) ||
      vips_round(t[0], &t[1], VIPS_OPERATION_ROUND_FLOOR, NULL) ||
      vips_cast(t[1], out, in->BandFmt, NULL)) {
    VIPS_UNREF(base);
    return 1;
  }

  VIPS_UNREF(base);
  return 0;
}
