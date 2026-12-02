package conversion

/*
#include <mlir-c/Conversion.h>
*/
import "C"

import "pkg.si-go.dev/go-mlir/mlir"

func NewReconcileUnrealizedCastsPass() mlir.Pass {
	p := C.mlirCreateConversionReconcileUnrealizedCastsPass()
	return mlir.WrapExternalPass(p.ptr)
}
