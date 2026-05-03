package mlir

/*
#include <mlir-c/Conversion.h>
*/
import "C"

func NewConversionReconcileUnrealizedCastsPass() Pass {
	return Pass(C.mlirCreateConversionReconcileUnrealizedCastsPass())
}
