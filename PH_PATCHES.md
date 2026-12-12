# Pointhound patches

This fork carries the changes Pointhound needs on top of imgproxy OSS. `master` tracks upstream
untouched. Each upstream release we run has a branch named `ph/<upstream tag>`, cut from that tag
with the patches below on top.

## Patches

### `brightness` processing option

`brightness:%shift` (alias `br`) adds `shift` to every colour channel in sRGB and clamps the
result, rounding a fractional result down. The shift is in 8-bit levels, from -255 to 255, and may be fractional. Alpha is untouched.

It exists to match imgix's `bri` parameter, which measured as a fixed shift of `bri × 2.56` levels
per channel. The Cloudflare worker in the `ph` repo translates `bri=N` to `brightness:N×2.56`.

Almost all of it lives in new `ph_brightness*` files, to keep rebases small. The only edits to
upstream files are one key in `options/keys/keys.go`, one `case` in
`options/parser/processing_options.go`, and one pipeline step in `processing/processing.go`.

### `colour_matrix` processing option

`colour_matrix:%m1:…:%m12` (alias `cm`) applies a 3×4 affine matrix to the colour channels in
sRGB, in row order: each output channel is three weights over red, green and blue plus an offset
in 8-bit levels. Weights run from -16 to 16 and offsets from -4080 to 4080. The result rounds to
the nearest level and clamps. Alpha is untouched. It runs before `brightness`.

One generic option stands in for a family of imgix parameters. The worker in the `ph` repo
composes `hue`, `sat`, `con` and `invert` into a single matrix, so their mapping can change
without a new build of this fork.

It follows the `brightness` layout: new `ph_colour_matrix*` files, plus one key, one `case` and
one pipeline step in the same three upstream files.

## Moving to a new upstream release

```bash
git fetch upstream tag v4.x.y
git checkout -b ph/v4.x.y v4.x.y
git cherry-pick <previous ph branch's patch commits>
go test ./options/parser/ ./processing/ -run 'TestProcessingOptions|TestBrightness|TestColourMatrix'
git push origin ph/v4.x.y
```

Then point the image build in the `ph` repo at the new branch.
