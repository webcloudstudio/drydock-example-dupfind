# Evidence: Block 8 · Service (block-8)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 6802
- execution id: -

## Stories built
- Emit the CSV listing with header group,size,sha256,path, one row per file, and header only when no duplicates exist. (listing-render) [story]

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-Listing.md (SP 1701)
- context: ARCHITECTURE_compact.md (SP 476)

## Pre-build acceptance observation
- GREEN (prepassed): d1e53b9e-8efa-53e9-b4fd-f498753bc703 (FEATURE-Listing.md)
  intent: For a fixture with three duplicate groups and one unique file, the listing equals the CSV rendering of the expected rows, which are derived from the fixture bytes and ordered by reclaimable bytes then digest, with relative paths in byte order within each group.
  return code: 0
  stdout:
    group,size,sha256,path
    1,1000,950f88b09cf1d5e2cdbc5660c77dce3962265c548797950095629a0ea2daea46,big/blob-a.bin
    1,1000,950f88b09cf1d5e2cdbc5660c77dce3962265c548797950095629a0ea2daea46,big/blob-b.bin
    2,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,a/report.txt
    2,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,b/report-copy.txt
    2,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,c/deep/x/report.txt
    3,9,31f86092953fd687403924ef23270af8da18b58147a0055468ecb4dc00b1c5c5,"music/song,live.mp3"
    3,9,31f86092953fd687403924ef23270af8da18b58147a0055468ecb4dc00b1c5c5,music/song.mp3
- GREEN (prepassed): d3b9ac9c-8045-59d8-aaca-faa3e3a5c81a (FEATURE-Listing.md)
  intent: When the examined directory contains no duplicate group, the listing is exactly the header row and the exit status is zero.
  return code: 0
  stdout:
    group,size,sha256,path

## Post-build programmatic acceptance
- PASS: d1e53b9e-8efa-53e9-b4fd-f498753bc703 (FEATURE-Listing.md)
  intent: For a fixture with three duplicate groups and one unique file, the listing equals the CSV rendering of the expected rows, which are derived from the fixture bytes and ordered by reclaimable bytes then digest, with relative paths in byte order within each group.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not requested
  return code: 0
  stdout:
    group,size,sha256,path
    1,1000,950f88b09cf1d5e2cdbc5660c77dce3962265c548797950095629a0ea2daea46,big/blob-a.bin
    1,1000,950f88b09cf1d5e2cdbc5660c77dce3962265c548797950095629a0ea2daea46,big/blob-b.bin
    2,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,a/report.txt
    2,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,b/report-copy.txt
    2,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,c/deep/x/report.txt
    3,9,31f86092953fd687403924ef23270af8da18b58147a0055468ecb4dc00b1c5c5,"music/song,live.mp3"
    3,9,31f86092953fd687403924ef23270af8da18b58147a0055468ecb4dc00b1c5c5,music/song.mp3
- PASS: d3b9ac9c-8045-59d8-aaca-faa3e3a5c81a (FEATURE-Listing.md)
  intent: When the examined directory contains no duplicate group, the listing is exactly the header row and the exit status is zero.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not requested
  return code: 0
  stdout:
    group,size,sha256,path

## Build summary
(no summary returned)
