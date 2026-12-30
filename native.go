package main

/*
#cgo darwin LDFLAGS: -framework UniformTypeIdentifiers -framework AppKit -framework Carbon
#cgo windows LDFLAGS: -luser32 -lgdi32 -lkernel32
#include <stdlib.h>
#include "native.h"
*/
import "C"
import "unsafe"

func initNative()      { C.krInit() }
func poll() int        { return int(C.krHot()) }
func seq() uint64      { return uint64(C.krSeq()) }
func discord() bool    { return C.krDiscord() != 0 }
func fullscreen() bool { return C.krGame() != 0 }
func readClip() string {
	s := C.krRead()
	if s == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(s))
	return C.GoString(s)
}
func putClip(v string, expected uint64) uint64 {
	s := C.CString(v)
	defer C.free(unsafe.Pointer(s))
	return uint64(C.krCopy(s, C.ulonglong(expected)))
}
func popup(v string) { show(v, 0) }
func show(v string, actions int) {
	s := C.CString(v)
	defer C.free(unsafe.Pointer(s))
	C.krToast(s, C.int(actions))
}
func fgID() uint64 { return uint64(C.krFocus()) }
func held() bool   { return C.krModifier() != 0 }
