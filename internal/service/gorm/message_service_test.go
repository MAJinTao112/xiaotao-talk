package gorm

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
	"time"

	"xiaotao-talk/internal/dto/respond"
)

func TestNormalizeCatchupLimit(t *testing.T) {
	if got := normalizeCatchupLimit(0, 0); got != 0 {
		t.Fatalf("normalizeCatchupLimit(0, 0) = %d, want 0", got)
	}
	if got := normalizeCatchupLimit(10, 0); got != defaultCatchupLimit {
		t.Fatalf("normalizeCatchupLimit(10, 0) = %d, want %d", got, defaultCatchupLimit)
	}
	if got := normalizeCatchupLimit(10, 9999); got != maxCatchupLimit {
		t.Fatalf("normalizeCatchupLimit(10, 9999) = %d, want %d", got, maxCatchupLimit)
	}
	if got := normalizeCatchupLimit(10, 50); got != 50 {
		t.Fatalf("normalizeCatchupLimit(10, 50) = %d, want 50", got)
	}
}

func TestCacheHasMetadata(t *testing.T) {
	if privateCacheHasMetadata([]respond.GetMessageListRespond{{Content: "legacy"}}) {
		t.Fatal("legacy private cache entry without uuid should be rejected")
	}
	if !privateCacheHasMetadata([]respond.GetMessageListRespond{{Uuid: "M1", Seq: 1}}) {
		t.Fatal("private cache entry with uuid should be accepted")
	}
	if groupCacheHasMetadata([]respond.GetGroupMessageListRespond{{Content: "legacy"}}) {
		t.Fatal("legacy group cache entry without uuid should be rejected")
	}
	if !groupCacheHasMetadata([]respond.GetGroupMessageListRespond{{Uuid: "M2", Seq: 2}}) {
		t.Fatal("group cache entry with uuid should be accepted")
	}
}

func TestCanRecallWithinWindow(t *testing.T) {
	base := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	if !canRecallWithinWindow(base, base.Add(179*time.Second+999*time.Millisecond)) {
		t.Fatal("179.999s should still be recallable")
	}
	if canRecallWithinWindow(base, base.Add(180*time.Second)) {
		t.Fatal("exact 180s must be rejected by backend")
	}
	if canRecallWithinWindow(base, base.Add(240*time.Second)) {
		t.Fatal(">180s must be rejected by backend")
	}
}

func TestClampAndAdvanceReadSeq(t *testing.T) {
	// Normal advance within maxSeq.
	if got := clampAndAdvanceReadSeq(2, 5, 10); got != 5 {
		t.Fatalf("got %d, want 5", got)
	}
	// Stale lower read_seq must never move watermark backward.
	if got := clampAndAdvanceReadSeq(5, 3, 10); got != 5 {
		t.Fatalf("stale request moved read_seq backward: got %d, want 5", got)
	}
	// Requested seq exceeding conversation maxSeq is clamped to maxSeq.
	if got := clampAndAdvanceReadSeq(2, 99, 7); got != 7 {
		t.Fatalf("got %d, want 7", got)
	}
	// Negative requested seq is clamped.
	if got := clampAndAdvanceReadSeq(0, -5, 10); got != 0 {
		t.Fatalf("got %d, want 0", got)
	}
}

func TestDetectAndValidateImageFormat(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, G: 100, B: 50, A: 255})

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	if ct, ext, err := detectAndValidateImageFormat(pngBuf.Bytes()); err != nil || ct != "image/png" || ext != "png" {
		t.Fatalf("PNG validation failed: ct=%q ext=%q err=%v", ct, ext, err)
	}

	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	if ct, ext, err := detectAndValidateImageFormat(jpgBuf.Bytes()); err != nil || ct != "image/jpeg" || ext != "jpg" {
		t.Fatalf("JPEG validation failed: ct=%q ext=%q err=%v", ct, ext, err)
	}

	var gifBuf bytes.Buffer
	if err := gif.Encode(&gifBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	if ct, ext, err := detectAndValidateImageFormat(gifBuf.Bytes()); err != nil || ct != "image/gif" || ext != "gif" {
		t.Fatalf("GIF validation failed: ct=%q ext=%q err=%v", ct, ext, err)
	}

	webpImage, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	if ct, ext, err := detectAndValidateImageFormat(webpImage); err != nil || ct != "image/webp" || ext != "webp" {
		t.Fatalf("WEBP validation failed: ct=%q ext=%q err=%v", ct, ext, err)
	}
	corrupt := append([]byte(nil), webpImage[:26]...)
	binary.LittleEndian.PutUint32(corrupt[4:8], uint32(len(corrupt)-8))
	binary.LittleEndian.PutUint32(corrupt[16:20], uint32(len(corrupt)-20))
	for name, input := range map[string][]byte{
		"header only": webpImage[:12], "truncated container": webpImage[:len(webpImage)-1], "truncated frame": corrupt,
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := detectAndValidateImageFormat(input); err == nil {
				t.Fatal("expected an invalid WebP to be rejected")
			}
		})
	}

	if _, _, err := detectAndValidateImageFormat([]byte("<html>not an image</html>")); err == nil {
		t.Fatal("expected non-image payload to be rejected")
	}
}
