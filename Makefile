ROOT_DIR := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))

# ----------------------------------------------------------------------------
# Linker selection
#
# Default to plain `ld`. Override on the command line for faster links:
#   make LD=lld build      # LLVM lld (~10-20x faster than GNU ld for MLIR)
#   make LD=mold build     # mold (often another 2-3x faster than lld)
#
# Passed to the C compiler driver as -fuse-ld=$(LD), which is what Go invokes
# for the final link step of CGo binaries with -linkmode external.
# ----------------------------------------------------------------------------
LD ?= ld
APP_LDFLAGS += -fuse-ld=$(LD)

# ----------------------------------------------------------------------------
# Platform
# ----------------------------------------------------------------------------
ifeq ($(OS),Windows_NT)
	EXECUTABLE_POSTFIX := .exe
	APP_LDFLAGS += -lole32 -luuid -lpsapi -lshell32 -ladvapi32 -lntdll
	CMAKE_CXX_FLAGS += -pthread -femulated-tls
	CMAKE_CXX_STANDARD_LIBRARIES += -lpthread
	CLANG_TARGET := x86_64-pc-windows-gnu
	CC  ?= clang
	CXX ?= clang++
	# NOTE: ld should be replaced with ld.lld directly on Windows since Go is dumb.
else
	APP_LDFLAGS += -lrt -ldl -lpthread -lm
endif

# Default in-tree LLVM source location (only used if the developer has one)
LLVM_SRC_DIR ?= $(ROOT_DIR)/thirdparty/llvm-project

# ----------------------------------------------------------------------------
# Pull in toolchain plumbing
# ----------------------------------------------------------------------------
include $(ROOT_DIR)/llvm.mk
include $(ROOT_DIR)/mlir.mk

# ----------------------------------------------------------------------------
# Compose final CGo flags
# ----------------------------------------------------------------------------
CGO_CFLAGS  += -fPIC -ffunction-sections -fdata-sections \
	$(LLVM_CFLAGS) $(MLIR_CFLAGS)

CGO_LDFLAGS += -Wl,--gc-sections \
	$(MLIR_LDFLAGS) $(LLVM_LDFLAGS) $(APP_LDFLAGS)

# ----------------------------------------------------------------------------
# Targets
# ----------------------------------------------------------------------------
.PHONY: build example-minimal

build:
	CGO_CFLAGS="$(CGO_CFLAGS)" CGO_LDFLAGS="$(CGO_LDFLAGS)" go build ./mlir ./mlir/conversion ./mlir/registereverything

example-minimal:
	CGO_CFLAGS="$(CGO_CFLAGS)" CGO_LDFLAGS="$(CGO_LDFLAGS)" \
		go build -gcflags "all=-N -l" -ldflags="-linkmode external" \
		-o ./bin/example-minimal$(EXECUTABLE_POSTFIX) ./examples/minimal