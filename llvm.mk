# ============================================================================
# llvm.mk — LLVM discovery and flag generation
#
# Inputs (override on command line or before include):
#   LLVM_CONFIG       — explicit path to llvm-config (highest precedence)
#   LLVM_BUILD_DIR    — path to a CMake build tree containing bin/llvm-config
#   LLVM_PREFIX       — install prefix (uses $(LLVM_PREFIX)/bin/llvm-config)
#   LLVM_SRC_DIR      — path to llvm-project source checkout (optional)
#   LLVM_COMPONENTS   — components to link (default: all ARM AVR RISCV passes)
#   CMAKE_BUILD_TYPE  — used when probing for an in-tree build (default: Debug)
#   EXECUTABLE_POSTFIX — set by caller for Windows (.exe)
#
# Outputs:
#   LLVM_CONFIG_EXECUTABLE — resolved llvm-config path
#   LLVM_PREFIX            — resolved install prefix
#   LLVM_BUILD_DIR         — resolved build dir (empty if install-only)
#   LLVM_INCLUDEDIR        — resolved header dir
#   LLVM_LIBDIR            — resolved library dir
#   LLVM_CFLAGS            — cflags to compile against LLVM
#   LLVM_LDFLAGS           — ldflags to link against LLVM
# ============================================================================

# Resolve once
ifndef LLVM_MK_INCLUDED
LLVM_MK_INCLUDED := 1

CMAKE_BUILD_TYPE ?= Debug
LLVM_COMPONENTS  ?= all passes

_LLVM_INTREE_BUILD_DIR := $(ROOT_DIR)/build/$(CMAKE_BUILD_TYPE)/llvm-build

ifneq ($(LLVM_CONFIG),)
	LLVM_CONFIG_EXECUTABLE := $(LLVM_CONFIG)
else ifneq ($(LLVM_BUILD_DIR),)
	LLVM_CONFIG_EXECUTABLE := $(LLVM_BUILD_DIR)/bin/llvm-config$(EXECUTABLE_POSTFIX)
else ifneq ($(LLVM_PREFIX),)
	LLVM_CONFIG_EXECUTABLE := $(LLVM_PREFIX)/bin/llvm-config$(EXECUTABLE_POSTFIX)
else ifneq ($(wildcard $(_LLVM_INTREE_BUILD_DIR)/bin/llvm-config$(EXECUTABLE_POSTFIX)),)
	LLVM_BUILD_DIR := $(_LLVM_INTREE_BUILD_DIR)
	LLVM_CONFIG_EXECUTABLE := $(LLVM_BUILD_DIR)/bin/llvm-config$(EXECUTABLE_POSTFIX)
else
	LLVM_CONFIG_EXECUTABLE := $(shell command -v llvm-config$(EXECUTABLE_POSTFIX) 2>/dev/null)
endif

ifeq ($(LLVM_CONFIG_EXECUTABLE),)
$(error Could not locate llvm-config. Set LLVM_CONFIG, LLVM_BUILD_DIR, or LLVM_PREFIX, or put llvm-config on PATH)
endif

_LLVM_VERSION := $(shell $(LLVM_CONFIG_EXECUTABLE) --version 2>/dev/null)
ifeq ($(_LLVM_VERSION),)
$(error llvm-config at '$(LLVM_CONFIG_EXECUTABLE)' is not runnable)
endif

# Derive paths
LLVM_PREFIX     ?= $(shell $(LLVM_CONFIG_EXECUTABLE) --prefix)
LLVM_INCLUDEDIR := $(shell $(LLVM_CONFIG_EXECUTABLE) --includedir)
LLVM_LIBDIR     := $(shell $(LLVM_CONFIG_EXECUTABLE) --libdir)

# Source-tree headers (in-tree builds only)
ifneq ($(LLVM_SRC_DIR),)
ifneq ($(wildcard $(LLVM_SRC_DIR)/llvm/include),)
	_LLVM_SRC_INCLUDE := -I$(LLVM_SRC_DIR)/llvm/include
endif
endif

LLVM_CFLAGS := \
	$(shell $(LLVM_CONFIG_EXECUTABLE) --cflags) \
	$(_LLVM_SRC_INCLUDE) \
	-I$(LLVM_INCLUDEDIR)

# C++ runtime — required when linking C++ libraries (LLVM/MLIR) into a C
# program (cgo's gcc invocation is C-mode by default).
LLVM_CXX_STDLIB ?= -lstdc++

LLVM_SYSTEM_LIBS := $(shell $(LLVM_CONFIG_EXECUTABLE) --system-libs)

LLVM_LDFLAGS := \
	$(shell $(LLVM_CONFIG_EXECUTABLE) --ldflags) \
	-Wl,--start-group \
	$(shell $(LLVM_CONFIG_EXECUTABLE) --libs $(LLVM_COMPONENTS)) \
	-Wl,--end-group \
	$(LLVM_CXX_STDLIB) \
	$(LLVM_SYSTEM_LIBS)

.PHONY: print-llvm
print-llvm:
	@echo "LLVM_CONFIG_EXECUTABLE = $(LLVM_CONFIG_EXECUTABLE)"
	@echo "LLVM_VERSION           = $(_LLVM_VERSION)"
	@echo "LLVM_PREFIX            = $(LLVM_PREFIX)"
	@echo "LLVM_BUILD_DIR         = $(LLVM_BUILD_DIR)"
	@echo "LLVM_INCLUDEDIR        = $(LLVM_INCLUDEDIR)"
	@echo "LLVM_LIBDIR            = $(LLVM_LIBDIR)"
	@echo "LLVM_COMPONENTS        = $(LLVM_COMPONENTS)"

endif # LLVM_MK_INCLUDED