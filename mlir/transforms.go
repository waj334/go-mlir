package mlir

/*
#include <mlir-c/Transforms.h>
*/
import "C"

func RegisterTransformsPasses() {
	C.mlirRegisterTransformsPasses()
}

func RegisterTransformsBubbleDownMemorySpaceCasts() {
	C.mlirRegisterTransformsBubbleDownMemorySpaceCasts()
}

func NewTransformsBubbleDownMemorySpaceCasts() Pass {
	return Pass(C.mlirCreateTransformsBubbleDownMemorySpaceCasts())
}

func RegisterTransformsCSE() {
	C.mlirRegisterTransformsCSEPass()
}

func NewTransformsCSE() Pass {
	return Pass(C.mlirCreateTransformsCSEPass())
}

func RegisterTransformsCanonicalizer() {
	C.mlirRegisterTransformsCanonicalizerPass()
}

func NewTransformsCanonicalizer() Pass {
	return Pass(C.mlirCreateTransformsCanonicalizerPass())
}

func RegisterTransformsCompositeFixedPointPass() {
	C.mlirRegisterTransformsCompositeFixedPointPass()
}

func NewTransformsCompositeFixedPointPass() Pass {
	return Pass(C.mlirCreateTransformsCompositeFixedPointPass())
}

func RegisterTransformsControlFlowSink() {
	C.mlirRegisterTransformsControlFlowSinkPass()
}

func NewTransformsControlFlowSink() Pass {
	return Pass(C.mlirCreateTransformsControlFlowSinkPass())
}

func RegisterTransformsGenerateRuntimeVerification() {
	C.mlirRegisterTransformsGenerateRuntimeVerificationPass()
}

func NewTransformsGenerateRuntimeVerification() Pass {
	return Pass(C.mlirCreateTransformsGenerateRuntimeVerificationPass())
}

func RegisterTransformsInliner() {
	C.mlirRegisterTransformsInlinerPass()
}

func NewTransformsInliner() Pass {
	return Pass(C.mlirCreateTransformsInlinerPass())
}

func RegisterTransformsLocationSnapshot() {
	C.mlirRegisterTransformsLocationSnapshot()
}

func NewTransformsLocationSnapshot() Pass {
	return Pass(C.mlirCreateTransformsLocationSnapshot())
}

func RegisterTransformsLoopInvariantCodeMotion() {
	C.mlirRegisterTransformsLoopInvariantCodeMotionPass()
}

func NewTransformsLoopInvariantCodeMotion() Pass {
	return Pass(C.mlirCreateTransformsLoopInvariantCodeMotionPass())
}

func RegisterTransformsLoopInvariantSubsetHoisting() {
	C.mlirRegisterTransformsLoopInvariantSubsetHoistingPass()
}

func NewTransformsLoopInvariantSubsetHoisting() Pass {
	return Pass(C.mlirCreateTransformsLoopInvariantSubsetHoistingPass())
}

func RegisterTransformsMem2Reg() {
	C.mlirRegisterTransformsMem2Reg()
}

func NewTransformsMem2Reg() Pass {
	return Pass(C.mlirCreateTransformsMem2Reg())
}

func RegisterTransformsPrintIRPass() {
	C.mlirRegisterTransformsPrintIRPass()
}

func NewTransformsPrintIRPass() Pass {
	return Pass(C.mlirCreateTransformsPrintIRPass())
}

func RegisterTransformsPrintOpStats() {
	C.mlirRegisterTransformsPrintOpStatsPass()
}

func NewTransformsPrintOpStats() Pass {
	return Pass(C.mlirCreateTransformsPrintOpStatsPass())
}

func RegisterTransformsRemoveDeadValues() {
	C.mlirRegisterTransformsRemoveDeadValuesPass()
}

func NewTransformsRemoveDeadValues() Pass {
	return Pass(C.mlirCreateTransformsRemoveDeadValuesPass())
}

func RegisterTransformsSCCP() {
	C.mlirRegisterTransformsSCCPPass()
}

func NewTransformsSCCP() Pass {
	return Pass(C.mlirCreateTransformsSCCPPass())
}

func RegisterTransformsSROA() {
	C.mlirRegisterTransformsSROA()
}

func NewTransformsSROA() Pass {
	return Pass(C.mlirCreateTransformsSROA())
}

func RegisterTransformsStripDebugInfo() {
	C.mlirRegisterTransformsStripDebugInfoPass()
}

func NewTransformsStripDebugInfo() Pass {
	return Pass(C.mlirCreateTransformsStripDebugInfoPass())
}

func RegisterTransformsSymbolDCE() {
	C.mlirRegisterTransformsSymbolDCEPass()
}

func NewTransformsSymbolDCE() Pass {
	return Pass(C.mlirCreateTransformsSymbolDCEPass())
}

func RegisterTransformsSymbolPrivatize() {
	C.mlirRegisterTransformsSymbolPrivatizePass()
}

func NewTransformsSymbolPrivatize() Pass {
	return Pass(C.mlirCreateTransformsSymbolPrivatizePass())
}

func RegisterTransformsTopologicalSort() {
	C.mlirRegisterTransformsTopologicalSortPass()
}

func NewTransformsTopologicalSort() Pass {
	return Pass(C.mlirCreateTransformsTopologicalSortPass())
}

func RegisterTransformsViewOpGraph() {
	C.mlirRegisterTransformsViewOpGraphPass()
}

func NewTransformsViewOpGraph() Pass {
	return Pass(C.mlirCreateTransformsViewOpGraphPass())
}
