package registereverything

/*
#include <mlir-c/RegisterEverything.h>
*/
import "C"

import "pkg.si-go.dev/go-mlir/mlir"

func RegisterAllDialects(registry mlir.DialectRegistry) {
	raw := C.MlirDialectRegistry{ptr: registry.Ptr()}
	C.mlirRegisterAllDialects(raw)
}

func RegisterAllLLVMTranslations(ctx mlir.Context) {
	raw := C.MlirContext{ptr: ctx.Ptr()}
	C.mlirRegisterAllLLVMTranslations(raw)
}

func RegisterAllPasses() {
	C.mlirRegisterAllPasses()
}
