# go-mlir

[![Go Reference](https://pkg.go.dev/badge/pkg.si-go.dev/go-mlir.svg)](https://pkg.go.dev/pkg.si-go.dev/go-mlir/mlir)

`go-mlir` provides Go bindings for the [MLIR](https://mlir.llvm.org/) framework, a part of the LLVM project. It allows you to build and manipulate MLIR's intermediate representation (IR) using Go. These bindings are built on top of the official MLIR C API.

## Prerequisites

* **Go** 1.18 or later
* **A C/C++ toolchain** — Clang is recommended; GCC works
* **An MLIR/LLVM build** — see [Providing MLIR](#providing-mlir) below

## Install

```sh
go get pkg.si-go.dev/go-mlir
```

## Providing MLIR

`go-mlir` doesn't ship MLIR. You provide it, and the build system finds it. There are three supported ways, in order of how most users will want to do it:

### Option 1 — System or custom install (recommended)

If you have an LLVM/MLIR install anywhere on disk, point the build at it with **one** of:

```sh
# Explicit path to llvm-config (highest precedence)
make LLVM_CONFIG=/opt/llvm/bin/llvm-config build

# Install prefix (uses $LLVM_PREFIX/bin/llvm-config)
make LLVM_PREFIX=/usr/local build

# A CMake build tree
make LLVM_BUILD_DIR=/path/to/llvm/build build
```

If `llvm-config` is on your `PATH` and no override is set, that's used as a final fallback. Run `make print-llvm print-mlir` to confirm what got resolved.

### Option 2 — In-tree build

Clone with the submodule and build LLVM into the default location the Makefile probes:

```sh
git clone --recurse-submodules https://github.com/waj334/go-mlir.git
cd go-mlir

cmake -G Ninja -S thirdparty/llvm-project/llvm \
    -B build/Debug/llvm-build \
    -DLLVM_ENABLE_PROJECTS=mlir \
    -DLLVM_TARGETS_TO_BUILD=host \
    -DCMAKE_BUILD_TYPE=Release \
    -DLLVM_ENABLE_ASSERTIONS=ON \
    -DMLIR_ENABLE_BINDINGS_C=ON \
    -DLLVM_ENABLE_RTTI=ON

ninja -C build/Debug/llvm-build

make build
```

The Makefile auto-detects `build/$(CMAKE_BUILD_TYPE)/llvm-build` if no override is given. Override `CMAKE_BUILD_TYPE` to point at a different subtree:

```sh
make CMAKE_BUILD_TYPE=Release build
```

### Option 3 — Bring your own MLIR library list

If your install is unusual (custom layout, you only want a subset of dialects, etc.), pin the link line directly:

```sh
make LLVM_PREFIX=/opt/llvm \
     MLIR_LIBS="-lMLIRCAPIIR -lMLIRCAPIRegisterEverything -lMLIRSupport" \
     build
```

When `MLIR_LIBS` is set, the glob is skipped. Same applies to `LLVM_COMPONENTS` if you want a narrower LLVM link line than the default (`all ARM AVR RISCV passes`).

## Reusing the build plumbing in your own project

The LLVM and MLIR discovery logic lives in two standalone files:

* `llvm.mk` — resolves `llvm-config`, derives include and link flags
* `mlir.mk` — globs MLIR static archives in the resolved lib directory

To use them in another Go project that links against MLIR, copy both files in and include them:

```makefile
ROOT_DIR := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))

include $(ROOT_DIR)/llvm.mk
include $(ROOT_DIR)/mlir.mk

CGO_CFLAGS  += $(LLVM_CFLAGS) $(MLIR_CFLAGS)
CGO_LDFLAGS += $(MLIR_LDFLAGS) $(LLVM_LDFLAGS)

build:
	CGO_CFLAGS="$(CGO_CFLAGS)" CGO_LDFLAGS="$(CGO_LDFLAGS)" go build ./...
```

The same `LLVM_CONFIG` / `LLVM_PREFIX` / `LLVM_BUILD_DIR` / `MLIR_LIBS` overrides described above apply.

## Linking notes

The default link line uses static archives (`libMLIR*.a`, `libLLVM*.a`) and pulls in the C++ runtime (`-lstdc++`). No `LD_LIBRARY_PATH` is needed at runtime.

If your LLVM install is shared-only (`libMLIR*.so` and no `.a`), set the glob pattern and ensure the loader can find the libs:

```sh
make LLVM_PREFIX=/opt/llvm MLIR_LIB_PATTERN='libMLIR*.so' build
LD_LIBRARY_PATH=/opt/llvm/lib ./bin/example-minimal
```

Or bake the path into the binary via rpath:

```sh
make LLVM_PREFIX=/opt/llvm \
     MLIR_LIB_PATTERN='libMLIR*.so' \
     APP_LDFLAGS='-Wl,-rpath,/opt/llvm/lib' \
     build
```

## Choosing a linker

Linking a binary against MLIR pulls in hundreds of static archives and tens of thousands of symbols. With GNU `ld` (the default), the final link can take **30 seconds to several minutes** depending on the machine and how much of MLIR you've included. LLVM's own linker, `lld`, typically does the same link in **2–5 seconds** — often a 10–20x speedup. For an iterative `go build` / `go test` loop, this is the difference between a workable workflow and waiting on the link every time.

The Makefile exposes this via the `LD` variable, which defaults to `ld`. Override it to pick a faster linker:

```sh
# Use LLVM's lld
make LD=lld build

# Use mold (often another 2-3x faster than lld for very large links)
make LD=mold build
```

Internally this passes `-fuse-ld=$(LD)` to the C compiler driver, which is what Go invokes for the final link of CGo binaries with `-linkmode external` (the mode this project uses for `example-minimal`).

To confirm which linker actually ran, append `-Wl,--version` to the link line:

```sh
make LD=lld APP_LDFLAGS='-Wl,--version' build
```

You should see `LLD ...` in the output. If you see `GNU ld` instead, the alternative linker isn't on `PATH`. On Debian/Ubuntu, install with `apt install lld` or `apt install mold`; on Fedora, `dnf install lld mold`; on macOS via Homebrew, `brew install lld mold` (though Apple's linker is already fast on macOS).

## Usage example

```go
package main

import (
	"fmt"
	"pkg.si-go.dev/go-mlir/mlir"
)

func main() {
	ctx := mlir.NewContext()
	defer ctx.Destroy()

	loc := mlir.NewUnknownLoc(ctx)

	module := mlir.NewModule(loc)
	defer module.Destroy()

	fmt.Println(module.Operation().String())
}
```

## Troubleshooting

**Undefined symbols for `operator new`, `__cxa_*`, `std::__throw_*`, etc.** — Your link line is missing the C++ runtime. The Makefile adds `-lstdc++` by default; override with `LLVM_CXX_STDLIB=-lc++` if you built LLVM against libc++.

**Undefined symbols for `__gnu_debug::*` or `std::__cxx1998::*`** — Your LLVM was built with `-D_GLIBCXX_DEBUG`, which switches to debug-mode STL containers. Either rebuild LLVM without that flag (recommended for installs), or ensure the same flag propagates to your build (`llvm-config --cflags` should already do this).

**`Could not locate llvm-config`** — Set one of `LLVM_CONFIG`, `LLVM_PREFIX`, or `LLVM_BUILD_DIR`, or put `llvm-config` on `PATH`.

**`No MLIR libraries found matching ...`** — The `LLVM_LIBDIR` reported by `llvm-config` doesn't contain `libMLIR*.a`. Either your install lacks MLIR (rebuild with `-DLLVM_ENABLE_PROJECTS=mlir`), or it's shared-only — set `MLIR_LIB_PATTERN='libMLIR*.so'`.

## Contributing

Contributions are welcome — issues and pull requests both.

## License

`go-mlir` is licensed under the Apache License v2.0 with LLVM Exceptions. See the `LICENSE.TXT` file for details.