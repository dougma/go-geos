package geos

// #include <stdlib.h>
// #include "go-geos.h"
import "C"

import (
	"runtime"
	"unsafe"
)

// A WKTReader reads geometries from WKT (Well Known Text).
type WKTReader struct {
	context    *Context
	cWKTReader *C.struct_GEOSWKTReader_t
}

// NewWKTReader returns a new WKTReader.
func (c *Context) NewWKTReader() *WKTReader {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	cWKTReader := C.GEOSWKTReader_create_r(c.cHandle)
	wktReader := &WKTReader{
		context:    c,
		cWKTReader: cWKTReader,
	}
	c.ref()
	refCount := c.refCount
	runtime.AddCleanup(wktReader, func(cHandle C.GEOSContextHandle_t) {
		C.GEOSWKTReader_destroy_r(cHandle, cWKTReader)
		if refCount.Add(-1) == 0 {
			C.finishGEOS_r(cHandle)
		}
	}, c.cHandle)
	return wktReader
}

// Read reads a geometry from wkt.
func (r *WKTReader) Read(wkt string) (*Geom, error) {
	r.context.mutex.Lock()
	defer r.context.mutex.Unlock()
	wktCStr := C.CString(wkt)
	defer C.free(unsafe.Pointer(wktCStr))
	r.context.err = nil
	return r.context.newGeom(C.GEOSWKTReader_read_r(r.context.cHandle, r.cWKTReader, wktCStr), nil), r.context.err
}
