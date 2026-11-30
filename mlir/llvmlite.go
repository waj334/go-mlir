package mlir

/*
#include <stdlib.h>
#include <llvm-c/Analysis.h>
#include <llvm-c/Core.h>
#include <llvm-c/DebugInfo.h>
#include <llvm-c/Error.h>
#include <llvm-c/TargetMachine.h>
#include <llvm-c/Target.h>
#include <llvm-c/Transforms/PassBuilder.h>
*/
import "C"
import (
	"errors"
	"unsafe"
)

const (
	LLVMDWARFSourceLanguageC89 = iota + 1
	LLVMDWARFSourceLanguageC
	LLVMDWARFSourceLanguageAda83
	LLVMDWARFSourceLanguageCPlusPlus
	LLVMDWARFSourceLanguageCobol74
	LLVMDWARFSourceLanguageCobol85
	LLVMDWARFSourceLanguageFortran77
	LLVMDWARFSourceLanguageFortran90
	LLVMDWARFSourceLanguagePascal83
	LLVMDWARFSourceLanguageModula2
	LLVMDWARFSourceLanguageJava
	LLVMDWARFSourceLanguageC99
	LLVMDWARFSourceLanguageAda95
	LLVMDWARFSourceLanguageFortran95
	LLVMDWARFSourceLanguagePLI
	LLVMDWARFSourceLanguageObjC
	LLVMDWARFSourceLanguageObjCPlusPlus
	LLVMDWARFSourceLanguageUPC
	LLVMDWARFSourceLanguageD
	LLVMDWARFSourceLanguagePython
	LLVMDWARFSourceLanguageOpenCL
	LLVMDWARFSourceLanguageGo
	LLVMDWARFSourceLanguageModula3
	LLVMDWARFSourceLanguageHaskell
	LLVMDWARFSourceLanguageCPlusPlus03
	LLVMDWARFSourceLanguageCPlusPlus11
	LLVMDWARFSourceLanguageOCaml
	LLVMDWARFSourceLanguageRust
	LLVMDWARFSourceLanguageC11
	LLVMDWARFSourceLanguageSwift
	LLVMDWARFSourceLanguageJulia
	LLVMDWARFSourceLanguageDylan
	LLVMDWARFSourceLanguageCPlusPlus14
	LLVMDWARFSourceLanguageFortran03
	LLVMDWARFSourceLanguageFortran08
	LLVMDWARFSourceLanguageRenderScript
	LLVMDWARFSourceLanguageBLISS
	LLVMDWARFSourceLanguageKotlin
	LLVMDWARFSourceLanguageZig
	LLVMDWARFSourceLanguageCrystal
	LLVMDWARFSourceLanguageCPlusPlus17
	LLVMDWARFSourceLanguageCPlusPlus20
	LLVMDWARFSourceLanguageC17
	LLVMDWARFSourceLanguageFortran18
	LLVMDWARFSourceLanguageAda2005
	LLVMDWARFSourceLanguageAda2012
	LLVMDWARFSourceLanguageHIP
	LLVMDWARFSourceLanguageAssembly
	LLVMDWARFSourceLanguageCSharp
	LLVMDWARFSourceLanguageMojo
	LLVMDWARFSourceLanguageGLSL
	LLVMDWARFSourceLanguageGLSLES
	LLVMDWARFSourceLanguageHLSL
	LLVMDWARFSourceLanguageOpenCLCPP
	LLVMDWARFSourceLanguageCPPForOpenCL
	LLVMDWARFSourceLanguageSYCL
	LLVMDWARFSourceLanguageRuby
	LLVMDWARFSourceLanguageMove
	LLVMDWARFSourceLanguageHylo
	LLVMDWARFSourceLanguageMetal
	LLVMDWARFSourceLanguageMipsAssembler
	LLVMDWARFSourceLanguageGOOGLERenderScript
	LLVMDWARFSourceLanguageBORLANDDelphi
)

type LLVMCodeGenOptLevel C.LLVMCodeGenOptLevel

const (
	LLVMCodeGenLevelNone LLVMCodeGenOptLevel = iota
	LLVMCodeGenLevelLess
	LLVMCodeGenLevelDefault
	LLVMCodeGenLevelAggressive
)

type LLVMRelocMode C.LLVMRelocMode

const (
	LLVMRelocDefault LLVMRelocMode = iota
	LLVMRelocStatic
	LLVMRelocPIC
	LLVMRelocDynamicNoPic
	LLVMRelocROPI
	LLVMRelocRWPI
	LLVMRelocROPIRWPI
)

type LLVMCodeModel C.LLVMCodeModel

const (
	LLVMCodeModelDefault LLVMCodeModel = iota
	LLVMCodeModelJITDefault
	LLVMCodeModelTiny
	LLVMCodeModelSmall
	LLVMCodeModelKernel
	LLVMCodeModelMedium
	LLVMCodeModelLarge
)

type LLVMVerifierFailureAction C.LLVMVerifierFailureAction

const (
	LLVMAbortProcessAction LLVMVerifierFailureAction = iota
	LLVMPrintMessageAction
	LLVMReturnStatusAction
)

type LLVMCodeGenFileType C.LLVMCodeGenFileType

const (
	LLVMAssemblyFile LLVMCodeGenFileType = iota
	LLVMObjectFile
)

type LLVMGlobalISelAbortMode C.LLVMGlobalISelAbortMode

const (
	LLVMGlobalISelAbortEnable LLVMGlobalISelAbortMode = iota
	LLVMGlobalISelAbortDisable
	LLVMGlobalISelAbortDisableWithDiag
)

type RefT[T any] struct {
	C T
}

func (r RefT[T]) Ptr() unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&r.C))
}

func (r RefT[T]) IsNil() bool {
	return r.Ptr() == nil
}

type LLVMModuleRef struct {
	RefT[C.LLVMModuleRef]
}

func WrapExternalLLVMModuleRef(pointer unsafe.Pointer) (ref LLVMModuleRef) {
	ref.C = C.LLVMModuleRef(pointer)
	return ref
}

func (l LLVMModuleRef) Dispose() {
	if l.C != nil {
		C.LLVMDisposeModule(l.C)
	}
}

func (l LLVMModuleRef) AddGlobal(typ LLVMTypeRef, name string) (ref LLVMValueRef) {
	strName := C.CString(name)
	defer C.free(unsafe.Pointer(strName))

	ref.C = C.LLVMAddGlobal(l.C, typ.C, strName)
	return ref
}

func (l LLVMModuleRef) Context() (ref LLVMContextRef) {
	ref.C = C.LLVMGetModuleContext(l.C)
	return ref
}

func (l LLVMModuleRef) FirstGlobal() (ref LLVMValueRef) {
	ref.C = C.LLVMGetFirstGlobal(l.C)
	return ref
}

func (l LLVMModuleRef) FirstFunction() (ref LLVMValueRef) {
	ref.C = C.LLVMGetFirstFunction(l.C)
	return ref
}

func (l LLVMModuleRef) NamedFunction(name string) (ref LLVMValueRef) {
	strName := C.CString(name)
	defer C.free(unsafe.Pointer(strName))

	ref.C = C.LLVMGetNamedFunction(l.C, strName)
	return ref
}

func (l LLVMModuleRef) String() string {
	str := C.LLVMPrintModuleToString(l.C)
	defer disposeMessage(str)
	return C.GoString(str)
}

func (l LLVMModuleRef) StripModuleDebugInfo() bool {
	return C.LLVMStripModuleDebugInfo(l.C) != 0
}

func (l LLVMModuleRef) Verify(action LLVMVerifierFailureAction) error {
	var strOutMessage *C.char
	ok := C.LLVMVerifyModule(l.C, C.LLVMVerifierFailureAction(action), &strOutMessage) == 0
	if !ok {
		if strOutMessage != nil {
			defer disposeMessage(strOutMessage)
			return errors.New(C.GoString(strOutMessage))
		}
	}
	return nil
}

type LLVMContextRef struct {
	RefT[C.LLVMContextRef]
}

func NewLLVMContext() (ref LLVMContextRef) {
	ref.C = C.LLVMContextCreate()
	return ref
}

func WrapExternalLLVMContextRef(pointer unsafe.Pointer) (ref LLVMContextRef) {
	ref.C = C.LLVMContextRef(pointer)
	return ref
}

func (l LLVMContextRef) Dispose() {
	if l.C != nil {
		C.LLVMContextDispose(l.C)
	}
}

func (l LLVMContextRef) Int1Type() (ref LLVMTypeRef) {
	ref.C = C.LLVMInt1TypeInContext(l.C)
	return ref
}

func (l LLVMContextRef) IntPtrType(dataRef LLVMTargetDataRef) (ref LLVMTypeRef) {
	ref.C = C.LLVMIntPtrTypeInContext(l.C, dataRef.C)
	return ref
}

func (l LLVMContextRef) PtrType(dataRef LLVMTargetDataRef) (ref LLVMTypeRef) {
	ref.C = C.LLVMIntPtrTypeInContext(l.C, dataRef.C)
	return ref
}

func (l LLVMContextRef) CreateEnumAttribute(kindID uint, val uint64) (ref LLVMAttributeRef) {
	ref.C = C.LLVMCreateEnumAttribute(l.C, C.unsigned(kindID), C.uint64_t(val))
	return ref
}

func (l LLVMContextRef) CreateStringAttribute(key, val string) (ref LLVMAttributeRef) {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	cVal := C.CString(val)
	defer C.free(unsafe.Pointer(cVal))

	ref.C = C.LLVMCreateStringAttribute(l.C, cKey, C.unsigned(len(key)), cVal, C.unsigned(len(val)))
	return ref
}

type LLVMPassBuilderOptionsRef struct {
	RefT[C.LLVMPassBuilderOptionsRef]
}

func NewPassBuilderOptions() (ref LLVMPassBuilderOptionsRef) {
	ref.C = C.LLVMCreatePassBuilderOptions()
	return ref
}

func (l LLVMPassBuilderOptionsRef) Dispose() {
	if l.C != nil {
		C.LLVMDisposePassBuilderOptions(l.C)
	}
}

func LLVMRunPasses(module LLVMModuleRef,
	passes string,
	targetMachine LLVMTargetMachineRef,
	options LLVMPassBuilderOptionsRef,
) error {
	strPasses := C.CString(passes)
	defer C.free(unsafe.Pointer(strPasses))

	errRef := C.LLVMRunPasses(module.C, strPasses, targetMachine.C, options.C)
	if errRef != nil {
		strErrMessage := C.LLVMGetErrorMessage(errRef)
		defer C.LLVMDisposeErrorMessage(strErrMessage)
		return errors.New(C.GoString(strErrMessage))
	}
	return nil
}

type LLVMTargetDataRef struct {
	RefT[C.LLVMTargetDataRef]
}

func NewTargetDataLayout(machine LLVMTargetMachineRef) (ref LLVMTargetDataRef) {
	ref.C = C.LLVMCreateTargetDataLayout(machine.C)
	return ref
}

func WrapExternalLLVMTargetDataRef(pointer unsafe.Pointer) (ref LLVMTargetDataRef) {
	ref.C = C.LLVMTargetDataRef(pointer)
	return ref
}

func (l LLVMTargetDataRef) Dispose() {
	if l.C != nil {
		C.LLVMDisposeTargetData(l.C)
	}
}

func (l LLVMTargetDataRef) PointerSize() int {
	return int(C.LLVMPointerSize(l.C))
}

func (l LLVMTargetDataRef) PreferredAlignmentOfGlobal(value LLVMValueRef) uint {
	return uint(C.LLVMPreferredAlignmentOfGlobal(l.C, value.C))
}

func (l LLVMTargetDataRef) ABISizeOfType(typ LLVMTypeRef) uint64 {
	return uint64(C.LLVMABISizeOfType(l.C, typ.C))
}

func (l LLVMTargetDataRef) StoreSizeOfType(typ LLVMTypeRef) uint64 {
	return uint64(C.LLVMStoreSizeOfType(l.C, typ.C))
}

type LLVMTargetMachineRef struct {
	RefT[C.LLVMTargetMachineRef]
}

func NewTargetMachine(
	target LLVMTargetRef,
	triple string,
	cpu string,
	features string,
	optLevel LLVMCodeGenOptLevel,
	relocMode LLVMRelocMode,
	codeModel LLVMCodeModel,
) (ref LLVMTargetMachineRef) {
	strTriple := C.CString(triple)
	defer C.free(unsafe.Pointer(strTriple))

	strCPU := C.CString(cpu)
	defer C.free(unsafe.Pointer(strCPU))

	strFeatures := C.CString(features)
	defer C.free(unsafe.Pointer(strFeatures))

	ref.C = C.LLVMCreateTargetMachine(
		target.C,
		strTriple,
		strCPU,
		strFeatures,
		C.LLVMCodeGenOptLevel(optLevel),
		C.LLVMRelocMode(relocMode),
		C.LLVMCodeModel(codeModel),
	)

	return ref
}

func (l LLVMTargetMachineRef) Dispose() {
	if l.C != nil {
		C.LLVMDisposeTargetMachine(l.C)
	}
}

func (l LLVMTargetMachineRef) EmitToFile(
	module LLVMModuleRef,
	filename string,
	codegen LLVMCodeGenFileType,
) error {
	strFilename := C.CString(filename)
	defer C.free(unsafe.Pointer(strFilename))

	var strErrOut *C.char
	ok := C.LLVMTargetMachineEmitToFile(
		l.C,
		module.C,
		strFilename,
		C.LLVMCodeGenFileType(codegen),
		&strErrOut,
	) == 0

	if !ok {
		if strErrOut != nil {
			defer disposeMessage(strErrOut)
			return errors.New(C.GoString(strErrOut))
		}
		return errors.New("EmitToFile failed")
	}

	return nil
}

type LLVMTargetRef struct {
	RefT[C.LLVMTargetRef]
}

func NewTargetFromTriple(triple string) (ref LLVMTargetRef, err error) {
	strTriple := C.CString(triple)
	defer C.free(unsafe.Pointer(strTriple))

	var strErr *C.char
	var c C.LLVMTargetRef
	ok := C.LLVMGetTargetFromTriple(strTriple, &c, &strErr) == 0
	if !ok {
		if strErr != nil {
			defer disposeMessage(strErr)
			return ref, errors.New(C.GoString(strErr))
		}
		return ref, errors.New("NewTargetFromTriple failed")
	}

	ref.C = c
	return ref, nil
}

type LLVMTypeKind C.LLVMTypeKind

const (
	LLVMVoidTypeKind           LLVMTypeKind = C.LLVMVoidTypeKind
	LLVMHalfTypeKind           LLVMTypeKind = C.LLVMHalfTypeKind
	LLVMFloatTypeKind          LLVMTypeKind = C.LLVMFloatTypeKind
	LLVMDoubleTypeKind         LLVMTypeKind = C.LLVMDoubleTypeKind
	LLVMX86_FP80TypeKind       LLVMTypeKind = C.LLVMX86_FP80TypeKind
	LLVMFP128TypeKind          LLVMTypeKind = C.LLVMFP128TypeKind
	LLVMPPC_FP128TypeKind      LLVMTypeKind = C.LLVMPPC_FP128TypeKind
	LLVMLabelTypeKind          LLVMTypeKind = C.LLVMLabelTypeKind
	LLVMIntegerTypeKind        LLVMTypeKind = C.LLVMIntegerTypeKind
	LLVMFunctionTypeKind       LLVMTypeKind = C.LLVMFunctionTypeKind
	LLVMStructTypeKind         LLVMTypeKind = C.LLVMStructTypeKind
	LLVMArrayTypeKind          LLVMTypeKind = C.LLVMArrayTypeKind
	LLVMPointerTypeKind        LLVMTypeKind = C.LLVMPointerTypeKind
	LLVMVectorTypeKind         LLVMTypeKind = C.LLVMVectorTypeKind
	LLVMMetadataTypeKind       LLVMTypeKind = C.LLVMMetadataTypeKind
	LLVMTokenTypeKind          LLVMTypeKind = C.LLVMTokenTypeKind
	LLVMScalableVectorTypeKind LLVMTypeKind = C.LLVMScalableVectorTypeKind
	LLVMBFloatTypeKind         LLVMTypeKind = C.LLVMBFloatTypeKind
	LLVMX86_AMXTypeKind        LLVMTypeKind = C.LLVMX86_AMXTypeKind
	LLVMTargetExtTypeKind      LLVMTypeKind = C.LLVMTargetExtTypeKind
)

type LLVMOpcode C.LLVMOpcode

const (
	LLVMRet      LLVMOpcode = C.LLVMRet
	LLVMUncondBr LLVMOpcode = C.LLVMUncondBr
	LLVMCondBr   LLVMOpcode = C.LLVMCondBr
	LLVMSwitch   LLVMOpcode = C.LLVMSwitch
	LLVMInvoke   LLVMOpcode = C.LLVMInvoke
	LLVMAlloca   LLVMOpcode = C.LLVMAlloca
	LLVMLoad     LLVMOpcode = C.LLVMLoad
	LLVMStore    LLVMOpcode = C.LLVMStore
	LLVMPHI      LLVMOpcode = C.LLVMPHI
	LLVMCall     LLVMOpcode = C.LLVMCall
	LLVMSelect   LLVMOpcode = C.LLVMSelect
)

type LLVMAttributeIndex C.LLVMAttributeIndex

const (
	LLVMAttributeReturnIndex   LLVMAttributeIndex = C.LLVMAttributeReturnIndex
	LLVMAttributeFunctionIndex LLVMAttributeIndex = ^LLVMAttributeIndex(0)
)

type LLVMAttributeRef struct {
	RefT[C.LLVMAttributeRef]
}

func EnumAttributeKindForName(name string) uint {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	return uint(C.LLVMGetEnumAttributeKindForName(cName, C.size_t(len(name))))
}

type LLVMBasicBlockRef struct {
	RefT[C.LLVMBasicBlockRef]
}

func (b LLVMBasicBlockRef) NextBasicBlock() (ref LLVMBasicBlockRef) {
	ref.C = C.LLVMGetNextBasicBlock(b.C)
	return ref
}

func (b LLVMBasicBlockRef) FirstInstruction() (ref LLVMValueRef) {
	ref.C = C.LLVMGetFirstInstruction(b.C)
	return ref
}

func (b LLVMBasicBlockRef) LastInstruction() (ref LLVMValueRef) {
	ref.C = C.LLVMGetLastInstruction(b.C)
	return ref
}

type LLVMTypeRef struct {
	RefT[C.LLVMTypeRef]
}

func (t LLVMTypeRef) Kind() LLVMTypeKind {
	return LLVMTypeKind(C.LLVMGetTypeKind(t.C))
}

type LLVMValueRef struct {
	RefT[C.LLVMValueRef]
}

func NewConstInt(typ LLVMTypeRef, value uint64, signExtend bool) (ref LLVMValueRef) {
	var cSignExtend C.LLVMBool
	if signExtend {
		cSignExtend = 1
	}
	ref.C = C.LLVMConstInt(typ.C, C.ulonglong(value), cSignExtend)
	return ref
}

func (l LLVMValueRef) SetAlignment(bytes uint) {
	C.LLVMSetAlignment(l.C, C.unsigned(bytes))
}

func (l LLVMValueRef) SetInitializer(value LLVMValueRef) {
	C.LLVMSetInitializer(l.C, value.C)
}

func (l LLVMValueRef) SetLinkage(linkage LLVMLinkage) {
	var c C.LLVMLinkage
	switch linkage {
	case LLVMLinkageExternal:
		c = C.LLVMExternalLinkage
	case LLVMLinkageAvailableExternally:
		c = C.LLVMAvailableExternallyLinkage
	case LLVMLinkageLinkonce:
		c = C.LLVMLinkOnceAnyLinkage
	case LLVMLinkageLinkonceODR:
		c = C.LLVMLinkOnceODRLinkage
	case LLVMLinkageWeak:
		c = C.LLVMWeakAnyLinkage
	case LLVMLinkageWeakODR:
		c = C.LLVMWeakODRLinkage
	case LLVMLinkageAppending:
		c = C.LLVMAppendingLinkage
	case LLVMLinkageInternal:
		c = C.LLVMInternalLinkage
	case LLVMLinkagePrivate:
		c = C.LLVMPrivateLinkage
	case LLVMLinkageExternWeak:
		c = C.LLVMExternalWeakLinkage
	case LLVMLinkageCommon:
		c = C.LLVMCommonLinkage
	}
	C.LLVMSetLinkage(l.C, C.LLVMLinkage(c))
}

func (l LLVMValueRef) SetGlobalConstant(value bool) {
	var cValue C.LLVMBool
	if value {
		cValue = 1
	}
	C.LLVMSetGlobalConstant(l.C, cValue)
}

func (l LLVMValueRef) IsNull() bool {
	if l.Ptr() == nil {
		return true
	}
	return C.LLVMIsNull(l.C) != 0
}

func (l LLVMValueRef) Name() string {
	str := C.LLVMGetValueName(l.C)
	return C.GoString(str)
}

func (l LLVMValueRef) NextGlobal() (ref LLVMValueRef) {
	ref.C = C.LLVMGetNextGlobal(l.C)
	return ref
}

func (l LLVMValueRef) GlobalValueType() (ref LLVMTypeRef) {
	ref.C = C.LLVMGlobalGetValueType(l.C)
	return ref
}

func (l LLVMValueRef) NextFunction() (ref LLVMValueRef) {
	ref.C = C.LLVMGetNextFunction(l.C)
	return ref
}

func (l LLVMValueRef) IsDeclaration() bool {
	return C.LLVMIsDeclaration(l.C) != 0
}

func (l LLVMValueRef) FirstBasicBlock() (ref LLVMBasicBlockRef) {
	ref.C = C.LLVMGetFirstBasicBlock(l.C)
	return ref
}

func (l LLVMValueRef) NextInstruction() (ref LLVMValueRef) {
	ref.C = C.LLVMGetNextInstruction(l.C)
	return ref
}

func (l LLVMValueRef) InstructionOpcode() LLVMOpcode {
	return LLVMOpcode(C.LLVMGetInstructionOpcode(l.C))
}

func (l LLVMValueRef) NumOperands() int {
	return int(C.LLVMGetNumOperands(l.C))
}

func (l LLVMValueRef) NumArgOperands() int {
	return int(C.LLVMGetNumArgOperands(l.C))
}

func (l LLVMValueRef) Operand(index int) (ref LLVMValueRef) {
	ref.C = C.LLVMGetOperand(l.C, C.unsigned(index))
	return ref
}

func (l LLVMValueRef) IsAConstantInt() bool {
	return C.LLVMIsAConstantInt(l.C) != nil
}

func (l LLVMValueRef) TypeOf() (ref LLVMTypeRef) {
	ref.C = C.LLVMTypeOf(l.C)
	return ref
}

func (l LLVMValueRef) EnumAttributeAtIndex(idx LLVMAttributeIndex, kindID uint) (ref LLVMAttributeRef) {
	ref.C = C.LLVMGetEnumAttributeAtIndex(l.C, C.LLVMAttributeIndex(idx), C.unsigned(kindID))
	return ref
}

func (l LLVMValueRef) StringAttributeAtIndex(idx LLVMAttributeIndex, key string) (ref LLVMAttributeRef) {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))
	ref.C = C.LLVMGetStringAttributeAtIndex(l.C, C.LLVMAttributeIndex(idx), cKey, C.unsigned(len(key)))
	return ref
}

func (l LLVMValueRef) AddAttributeAtIndex(idx LLVMAttributeIndex, attr LLVMAttributeRef) {
	C.LLVMAddAttributeAtIndex(l.C, C.LLVMAttributeIndex(idx), attr.C)
}

func disposeMessage(message *C.char) {
	C.LLVMDisposeMessage(message)
}

func LLVMInitializeAllTargets() {
	C.LLVMInitializeAllTargets()
}

func LLVMInitializeAllTargetInfos() {
	C.LLVMInitializeAllTargetInfos()
}

func LLVMInitializeAllTargetMCs() {
	C.LLVMInitializeAllTargetMCs()
}

func LLVMInitializeAllAsmParsers() {
	C.LLVMInitializeAllAsmParsers()
}

func LLVMInitializeAllAsmPrinters() {
	C.LLVMInitializeAllAsmPrinters()
}

func LLVMInitializeAllDisassemblers() {
	C.LLVMInitializeAllDisassemblers()
}

func LLVMInitializeNativeTarget() bool {
	return C.LLVMInitializeNativeTarget() != 0
}
