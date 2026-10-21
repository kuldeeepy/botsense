package main

import "unsafe"

// unix.GetsockoptString stops at the first NUL byte, so TCP_SAVED_SYN needs a raw pointer.
func uintptrOf(b []byte) uintptr        { return uintptr(unsafe.Pointer(&b[0])) }
func uintptrOfU32(v *uint32) uintptr     { return uintptr(unsafe.Pointer(v)) }
