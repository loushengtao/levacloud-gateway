//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#include <stdlib.h>
void levaWindow(const char *url);
void levaError(const char *msg);
*/
import "C"
import "unsafe"

func showWindow(url string) { p := C.CString(url); defer C.free(unsafe.Pointer(p)); C.levaWindow(p) }
func showError(msg string)  { p := C.CString(msg); defer C.free(unsafe.Pointer(p)); C.levaError(p) }
