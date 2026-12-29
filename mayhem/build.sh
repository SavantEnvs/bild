#!/usr/bin/env bash
#
# mayhem/build.sh — build this repo's go-fuzz harness(es) as sanitized libFuzzer
# binaries (OSS-Fuzz Go path: go-fuzz-build -libfuzzer + clang link). EDIT per repo.
#
# Runs inside the commit image (GO mayhem/Dockerfile) as `mayhem` in /mayhem.
# GOROOT/GOPATH/GOMODCACHE are pinned by the Dockerfile ENV (under /opt/toolchains —
# absolute, $HOME-independent).
#
# AIR-GAPPED CONTRACT (SPEC §6.5): the PATCH tier re-runs THIS script OFFLINE.
#   - This FIRST build (in CI, online) populates the module cache under $GOMODCACHE.
#   - The module cache doubles as a FILE PROXY at $GOMODCACHE/cache/download. We set
#     GOPROXY to that file proxy FIRST, network LAST: the offline re-run resolves
#     entirely from the cache, and the network fallback only fills cache-misses on
#     this first online build. -mod=mod lets go-fuzz-build's `go get` of go-fuzz-dep
#     update go.mod from the cache. (GOPROXY=off is NOT enough — it blocks reading
#     the version list from the cache, which `go get` needs.)
#   - For a FULLY self-contained tree instead: `go mod vendor` and build -mod=vendor.
set -euo pipefail

[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH

: "${CC:=clang}" ; : "${CXX:=clang++}" ; : "${LIB_FUZZING_ENGINE:=-fsanitize=fuzzer}"
# OSS-Fuzz Go path is ASan-only for the libFuzzer link (keep ASan regardless of base default).
: "${SANITIZER_FLAGS=-fsanitize=address}"
: "${MAYHEM_JOBS:=$(nproc)}"
export CC CXX LIB_FUZZING_ENGINE SANITIZER_FLAGS MAYHEM_JOBS
# DWARF < 4 (SPEC §6.2 item 10).
: "${GO_DEBUG_FLAGS:=-g -gdwarf-3}"

# Resolve modules offline-first from the in-image cache; network only as a fallback.
# $(go env GOMODCACHE) reads the pinned ENV, so it is correct under ANY $HOME.
export GOFLAGS="${GOFLAGS:--mod=mod}"
export GOPROXY="${GOPROXY:-file://$(go env GOMODCACHE)/cache/download,https://proxy.golang.org,direct}"

cd "$SRC"
go version

# go-fuzz-build needs the go-fuzz-dep package on the module graph. With -mod=mod +
# the file-proxy GOPROXY this resolves from the cache offline (no-op if already present).
go get github.com/dvyukov/go-fuzz/go-fuzz-dep

TARGETS="bild_decode bild_transform bild_effect bild_adjust"

mkdir -p "$SRC/mayhem/out"

# This go-fuzz-build pseudo-version exports LLVMFuzzerInitialize itself, through a cgo wrapper that waits for
# the Go runtime (the template's go_runtime_ready.c shim would be a duplicate symbol), so no shim is linked.
LSAN_O="$SRC/mayhem/out/lsan_off.o"
$CXX $SANITIZER_FLAGS $GO_DEBUG_FLAGS -c "$SRC/mayhem/lsan_off.cc" -o "$LSAN_O"

for TARGET in $TARGETS; do
  echo "=== building $TARGET (go-fuzz-build -libfuzzer) ==="
  (
    cd "$SRC/mayhem/$TARGET"
    go-fuzz-build -libfuzzer -o "$SRC/mayhem/out/$TARGET.a"
  )
  # Link the go-fuzz archive into a libFuzzer binary with clang (ASan).
  $CXX $SANITIZER_FLAGS $LIB_FUZZING_ENGINE $GO_DEBUG_FLAGS "$LSAN_O" \
      "$SRC/mayhem/out/$TARGET.a" -o "/mayhem/$TARGET"
  # No `grep -q`: under pipefail nm would die of SIGPIPE.
  nm "/mayhem/$TARGET" | grep ' T LLVMFuzzerInitialize$' >/dev/null \
    || { echo "build.sh: LLVMFuzzerInitialize missing from /mayhem/$TARGET" >&2; exit 1; }
  echo "built /mayhem/$TARGET"
done

# The project's own unit tests, compiled with NORMAL flags (no sanitizer) so test.sh only RUNS them.
mkdir -p "$SRC/mayhem/out/tests"
for d in adjust blend blur channel clone convolution effect fcolor histogram imgio noise paint parallel segment transform util math/f64 math/integer; do
  if ls "$SRC/$d"/*_test.go >/dev/null 2>&1; then
    # External link + cgo => a dynamically linked test binary (the gate's LD_PRELOAD sabotage shim cannot
    # neuter a static Go binary).
    CGO_ENABLED=1 go test -c -ldflags=-linkmode=external -o "$SRC/mayhem/out/tests/$(echo "$d" | tr / _).test" "./$d"
  fi
done
echo "build.sh complete"
