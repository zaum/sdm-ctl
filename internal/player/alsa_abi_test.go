package player

import (
	"testing"
	"unsafe"
)

// The kernel builds its ioctl numbers from sizeof(struct ...), so the sizes
// have to match the running kernel's word size: 64-bit on amd64/arm64, and
// four bytes smaller per frame counter on 32-bit armv7/386.
func TestALSAKernelABISizes(t *testing.T) {
	want := map[string]uintptr{}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = map[string]uintptr{
			"sndPCMHWParams":  608,
			"sndPCMSWParams":  136,
			"sndXferi":        24,
			"sndPCMSyncPtr":   136,
		}
	} else {
		want = map[string]uintptr{
			"sndPCMHWParams":  604,
			"sndPCMSWParams":  104,
			"sndXferi":        12,
			"sndPCMSyncPtr":   108,
		}
	}
	got := map[string]uintptr{
		"sndPCMHWParams": unsafe.Sizeof(sndPCMHWParams{}),
		"sndPCMSWParams": unsafe.Sizeof(sndPCMSWParams{}),
		"sndXferi":       unsafe.Sizeof(sndXferi{}),
		"sndPCMSyncPtr":  unsafe.Sizeof(sndPCMSyncPtr{}),
	}
	for name, size := range want {
		if got[name] != size {
			t.Errorf("%s size = %d, want %d (pointer size %d)", name, got[name], size, unsafe.Sizeof(uintptr(0)))
		}
	}
}

// A 32-bit kernel rejects a 64-bit-sized request with ENOTTY, so the ioctl
// numbers must carry the platform's own struct size.
func TestALSAIoctlNumbersFollowSize(t *testing.T) {
	if size := (ioctlPCMHWRefine >> 16) & 0x3fff; uintptr(size) != unsafe.Sizeof(sndPCMHWParams{}) {
		t.Fatalf("ioctlPCMHWRefine carries size %d, want %d", size, unsafe.Sizeof(sndPCMHWParams{}))
	}
	if size := (ioctlPCMWriteIFrames >> 16) & 0x3fff; uintptr(size) != unsafe.Sizeof(sndXferi{}) {
		t.Fatalf("ioctlPCMWriteIFrames carries size %d, want %d", size, unsafe.Sizeof(sndXferi{}))
	}
}
