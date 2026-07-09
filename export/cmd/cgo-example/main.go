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
	"sync"
	"sync/atomic"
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

// HTTPSenderCallback is the C function pointer type for the Burp bridge.
// neutron calls this for every HTTP request it needs to send; the host
// (Burp/JNA) actually delivers it and returns the response.
//
// Parameters:
//   - reqJSON:    JSON-encoded SendRequest  (method, url, headers, body)
//   - reqLen:     length of reqJSON
//   - respLen:    [out] length of returned JSON
//
// Returns: pointer to JSON-encoded SendResponse (caller must FaPFreeString).
type HTTPSenderCallback = func(reqJSON *C.char, reqLen C.int, respLen *C.int) *C.char

// senderRegistry holds active sender callbacks keyed by a caller-chosen ID,
// so concurrent executions don't race on a single global.
var (
	senderCallbacks   = make(map[int]export.SendFunc)
	senderCallbacksMu sync.Mutex
	senderNextID      int64
)

//export FaPNeutronExecuteWithSender
func FaPNeutronExecuteWithSender(handle C.int, targetURL *C.char, senderID C.int) *C.char {
	if targetURL == nil {
		return C.CString(`{"error":"nil target"}`)
	}
	senderCallbacksMu.Lock()
	send, ok := senderCallbacks[int(senderID)]
	senderCallbacksMu.Unlock()
	if !ok || send == nil {
		return C.CString(`{"error":"invalid sender ID"}`)
	}
	return C.CString(export.NeutronExecuteWithSender(int(handle), C.GoString(targetURL), send))
}

// FaPRegisterSender registers a Go-side SendFunc and returns a senderID.
// The CGo consumer's actual JNA/ctypes layer should:
//  1. Receive the C function pointer from the host language
//  2. Wrap it into a Go closure that calls the C function pointer
//  3. Call FaPRegisterSender with that closure
//  4. Pass the returned senderID to FaPNeutronExecuteWithSender
//
// This two-step approach avoids passing raw C function pointers across
// the CGo boundary (which requires unsafe.Pointer casts that vary by
// platform and calling convention).
//
//export FaPRegisterSender
func FaPRegisterSender() C.int {
	// Placeholder: real registration happens from the CGo consumer's init code
	// where it wraps the JNA callback into a Go closure.
	return 0
}

// RegisterSender is the Go-callable version for the CGo wrapper's init code.
func RegisterSender(send export.SendFunc) int {
	id := int(atomic.AddInt64(&senderNextID, 1))
	senderCallbacksMu.Lock()
	senderCallbacks[id] = send
	senderCallbacksMu.Unlock()
	return id
}

// UnregisterSender removes a previously registered sender.
func UnregisterSender(id int) {
	senderCallbacksMu.Lock()
	delete(senderCallbacks, id)
	senderCallbacksMu.Unlock()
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
