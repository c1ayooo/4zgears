// Thin CGo c-shared wrapper around sdk/export.
// Build: CGO_ENABLED=1 go build -buildmode=c-shared -ldflags="-s -w" -o libfap.so .
//
// Every FFI consumer (FaP JNA, Python ctypes, C# P/Invoke, ...) loads this
// single shared library. All engine logic lives in sdk/export; this file is
// pure type-bridging boilerplate.
package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"github.com/chainreactors/sdk/export"
)

// ═══════════════════════════════════════════════════════════════════════════
// Fingers API
// ═══════════════════════════════════════════════════════════════════════════

//export FaPFingersVersion
func FaPFingersVersion() *C.char {
	return C.CString(export.FingersVersion())
}

//export FaPFingersLoadFromExport
func FaPFingersLoadFromExport(data *C.char, length C.int) C.int {
	if data == nil || length <= 0 {
		return 0
	}
	return C.int(export.FingersLoadFromExport(C.GoBytes(unsafe.Pointer(data), length)))
}

//export FaPFingersReload
func FaPFingersReload(handle C.int, data *C.char, length C.int) C.int {
	if data == nil || length <= 0 {
		return 0
	}
	if export.FingersReload(int(handle), C.GoBytes(unsafe.Pointer(data), length)) {
		return 1
	}
	return 0
}

//export FaPFingersLoadAliases
func FaPFingersLoadAliases(handle C.int, data *C.char, length C.int) C.int {
	if data == nil || length <= 0 {
		return -1
	}
	return C.int(export.FingersLoadAliases(int(handle), C.GoBytes(unsafe.Pointer(data), length)))
}

//export FaPFingersMatchHTTP
func FaPFingersMatchHTTP(handle C.int, data unsafe.Pointer, dataLen C.int) *C.char {
	if data == nil || dataLen <= 0 {
		return C.CString("[]")
	}
	return C.CString(export.FingersMatchHTTP(int(handle), C.GoBytes(data, dataLen)))
}

//export FaPFingersMatchFavicon
func FaPFingersMatchFavicon(handle C.int, data unsafe.Pointer, dataLen C.int) *C.char {
	if data == nil || dataLen <= 0 {
		return C.CString("[]")
	}
	return C.CString(export.FingersMatchFavicon(int(handle), C.GoBytes(data, dataLen)))
}

//export FaPFingersCount
func FaPFingersCount(handle C.int) C.int {
	return C.int(export.FingersCount(int(handle)))
}

//export FaPFingersFree
func FaPFingersFree(handle C.int) {
	export.FingersFree(int(handle))
}

// ═══════════════════════════════════════════════════════════════════════════
// Neutron API
// ═══════════════════════════════════════════════════════════════════════════

//export FaPNeutronVersion
func FaPNeutronVersion() *C.char {
	return C.CString(export.NeutronVersion())
}

//export FaPNeutronLoadTemplates
func FaPNeutronLoadTemplates(data *C.char, length C.int) C.int {
	if data == nil || length <= 0 {
		return 0
	}
	return C.int(export.NeutronLoadTemplates(C.GoBytes(unsafe.Pointer(data), length)))
}

//export FaPNeutronLoadFromExport
func FaPNeutronLoadFromExport(data *C.char, length C.int) C.int {
	if data == nil || length <= 0 {
		return 0
	}
	return C.int(export.NeutronLoadFromExport(C.GoBytes(unsafe.Pointer(data), length)))
}

//export FaPNeutronExecute
func FaPNeutronExecute(handle C.int, targetURL *C.char) *C.char {
	if targetURL == nil {
		return C.CString(`{"error":"nil target"}`)
	}
	return C.CString(export.NeutronExecute(int(handle), C.GoString(targetURL)))
}

//export FaPNeutronCount
func FaPNeutronCount(handle C.int) C.int {
	return C.int(export.NeutronCount(int(handle)))
}

//export FaPNeutronFree
func FaPNeutronFree(handle C.int) {
	export.NeutronFree(int(handle))
}

// ═══════════════════════════════════════════════════════════════════════════
// Common
// ═══════════════════════════════════════════════════════════════════════════

//export FaPFreeString
func FaPFreeString(s *C.char) {
	if s != nil {
		C.free(unsafe.Pointer(s))
	}
}

func main() {}
