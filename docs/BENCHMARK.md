# hcax benchmark notes (measured 2025-12)

Environment: macOS 26 arm64 (Apple Silicon), Go 1.27.4, hcax 1.0.0.
Baselines: `xz 5.8.4 -9e`, `zip 3.0 -9` (Info-ZIP), `zstd 1.5.7`, 7-Zip via
`bsdtar --format 7zip` (libarchive 3.7.4) because the `7z` CLI was unavailable.
Ratios are archive size / sum of file sizes; xz/7z numbers include tar overhead,
hcax includes its own metadata. Wall times from `/usr/bin/time -p` on a busy
machine (±20%), so treat them as indicative.

## Corpora

| name | content | size |
|---|---|---|
| code | Go stdlib `net`, `encoding`, `text`, `crypto` sources | 22.6 MB |
| text | 500 man pages concatenated | 9.8 MB |
| json | 30k synthetic JSONL records | 5.4 MB |
| binary | `dyld` + `go` Mach-O binaries | 20.3 MB |
| bmp | 640×480 24-bit gradient BMP | 0.9 MB |
| dedup | same 1.3 MB Go file three times | 0.42 MB |
| random | `/dev/urandom` | 5 MB |

## Results

| corpus | zip -9 | xz -9e | 7z (libarchive) | hcax mode | hcax |
|---|---|---|---|---|---|
| code | 36.53% / 2.6s | 23.45% / 23.5s | 23.26% | max (4 groups) | **23.32% / 4.7s** |
| code | | | | max `-j 1` | 22.96% / 7.8s |
| code | | | | text | 33.21% / 35.9s |
| text | 28.77% / 0.5s | 19.09% / 8.3s | 19.13% | text | **17.60% / 30.7s** |
| text | | | | max (single) | 19.61% / 14.5s |
| json | 9.83% / 0.15s | 4.95% / 14.3s | 5.02% | max | 5.04% / 4.3s |
| binary | 37.86% / 2.8s | 26.40% / 21.6s | 26.39% | max (4 groups) | **26.62% / 4.2s** |
| bmp | 30.13% / 0.02s | 10.75% / 0.2s | 10.84% | text | **4.38% / 1.3s** |
| dedup | 31.39% / 0.03s | 9.51% | 9.45% | max | **9.44% / 0.1s** |
| random | 100.02% / 0.13s | 100.04% / 1.0s | — | max (raw) | **100.0% / 0.07s** |

## Takeaways

- **BMP/TGA**: raster preprocessing is the real win — 4.38% vs ~10.8% for xz/7z/zip.
- **Non-repetitive text**: `text` is 7–12% smaller than xz/7z; it is slow (~3–5x xz),
  and on a 22.6 MB Go source tree it is **worse** (33.21% vs 22.96% for `max`). The
  README guidance “text for code” only holds for small/non-repetitive code snippets.
- **General data**: `max` is ~equal or slightly better than xz/7z on code/binary;
  JSON is ~1.7% larger than xz but 3x faster.
- **Parallel `max` (default for ≥16 MiB)**: 22.6 MB code went from 7.8s / 219 MB RSS
  to 4.7s / 113 MB RSS, at +1.6% archive size (still smaller than xz). `-j 1`
  restores the single-stream ratio; `-j N` can raise the group count.
- **zip**: 30–50% larger archives on text/code/JSON, ~2–8x faster; keep it for
  compatibility, use hcax when ratio matters.
- **`text -j N`** (opt-in parallel CM frames): 9.8 MB man pages went from 32.3s
  (17.60%) to 22.3s (18.34%, `-j 2`) / 16.6s (18.99%, `-j 4`) / 9.3s (19.95%, `-j 8`);
  decoding used to be serial; with parallel CM decoding the same archive unpacks
  in 9–11s instead of 33s (4 groups), and an 8-group archive in 14s instead of 27s
  (decode is capped at 4 concurrent CM models; more thrashes memory). Default stays single-stream because the ratio
  loss is real.
- **Small files**: per-archive metadata dominates (a 33 B file becomes 162 B); this is
  normal container overhead, not a compression bug.
