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

## Moving to a new upstream release

```bash
git fetch upstream tag v4.x.y
git checkout -b ph/v4.x.y v4.x.y
git cherry-pick <previous ph branch's patch commits>
go test ./options/parser/ ./processing/ -run 'TestProcessingOptions|TestBrightness'
git push origin ph/v4.x.y
```

Then point the image build in the `ph` repo at the new branch.
