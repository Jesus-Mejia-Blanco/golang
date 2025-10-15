// Copyright 2025 The Go Authors. All rights reserved.
// Copyright 2025 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux && (386 || arm || mips || mipsle || ppc)

package runtime

import "internal/runtime/atomic"

// timer32bitOnly is set once we detect the kernel doesn't support the
// 64-bit time variant of timer_settime.  We probe by trying the 64-bit
// syscall and on -ENOSYS falling back to the 32-bit syscall.
// This flag is intentionally per-subsystem (not shared with futex).
var timer32bitOnly atomic.Bool

//go:noescape
func timer_settime32(timerid int32, flags int32, new, old *itimerspec) int32

//go:noescape
func timer_settime64(timerid int32, flags int32, new, old *itimerspec) int32

//go:nosplit
func timer_settime(timerid int32, flags int32, new, old *itimerspec) int32 {
	if !timer32bitOnly.Load() {
		ret := timer_settime64(timerid, flags, new, old)
		// timer_settime64 is only supported on Linux 5.0+
		if ret != -_ENOSYS {
			return ret
		}
		timer32bitOnly.Store(true)
	}

	// Fall back to 32-bit timer
	return timer_settime32(timerid, flags, new, old)
}
