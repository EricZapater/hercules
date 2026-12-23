package storage

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeValidPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestDetectAndValidateImage(t *testing.T) {
	pngBytes := makeValidPNG(t)
	mime, ext, err := DetectAndValidateImage(pngBytes, MaxLogoSizeBytes)
	if err != nil {
		t.Fatalf("expected valid png, got error: %v", err)
	}
	if mime != "image/png" || ext != ".png" {
		t.Fatalf("unexpected mime/ext: %s %s", mime, ext)
	}

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	if _, _, err := DetectAndValidateImage(svg, MaxLogoSizeBytes); !errors.Is(err, ErrInvalidImageType) {
		t.Fatalf("expected ErrInvalidImageType for SVG, got %v", err)
	}

	tooBig := make([]byte, MaxLogoSizeBytes+1)
	copy(tooBig, pngBytes)
	if _, _, err := DetectAndValidateImage(tooBig, MaxLogoSizeBytes); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
}

func TestUploadTenantLogoLocalFallback(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(context.Background(), R2Config{LocalDir: dir})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	res, err := svc.UploadTenantLogo(context.Background(), "tenant-abc", makeValidPNG(t))
	if err != nil {
		t.Fatalf("upload logo: %v", err)
	}
	if !strings.HasPrefix(res.Key, "tenants/tenant-abc/branding/") || !strings.HasSuffix(res.Key, ".png") {
		t.Fatalf("unexpected key: %s", res.Key)
	}
	if res.URL != "/api/uploads/"+res.Key {
		t.Fatalf("unexpected url: %s", res.URL)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(res.Key))); err != nil {
		t.Fatalf("expected file written locally: %v", err)
	}
}

func TestUploadFormCoverLocalFallbackAndLimit(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(context.Background(), R2Config{LocalDir: dir})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	pngBytes := makeValidPNG(t)
	res, err := svc.UploadFormCover(context.Background(), "tenant-xyz", pngBytes)
	if err != nil {
		t.Fatalf("upload cover: %v", err)
	}
	if !strings.HasPrefix(res.Key, "tenants/tenant-xyz/form/") || !strings.HasSuffix(res.Key, ".png") {
		t.Fatalf("unexpected key: %s", res.Key)
	}

	tooBig := make([]byte, MaxFormCoverSizeBytes+1)
	copy(tooBig, pngBytes)
	if _, err := svc.UploadFormCover(context.Background(), "tenant-xyz", tooBig); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
}

func TestAcademyMediaStorageLocalFallback(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(context.Background(), R2Config{LocalDir: dir})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	// Portada i galeria
	pngBytes := makeValidPNG(t)
	cover, err := svc.UploadAcademyCover(context.Background(), "t-1", pngBytes)
	if err != nil {
		t.Fatalf("upload cover: %v", err)
	}
	if !strings.HasPrefix(cover.Key, "tenants/t-1/academy/covers/") {
		t.Fatalf("unexpected cover key: %s", cover.Key)
	}
	img, err := svc.UploadAcademyImage(context.Background(), "t-1", pngBytes)
	if err != nil {
		t.Fatalf("upload image: %v", err)
	}
	if !strings.HasPrefix(img.Key, "tenants/t-1/academy/images/") {
		t.Fatalf("unexpected image key: %s", img.Key)
	}

	// Document PDF vàlid i rebuig de fals PDF / SVG
	doc, mime, err := svc.UploadAcademyDocument(context.Background(), "t-1", "guia.pdf", []byte("%PDF-1.7\ncontent"))
	if err != nil {
		t.Fatalf("upload pdf: %v", err)
	}
	if mime != "application/pdf" || !strings.HasPrefix(doc.Key, "tenants/t-1/academy/documents/") {
		t.Fatalf("unexpected doc result: %s %s", mime, doc.Key)
	}
	if _, _, err := svc.UploadAcademyDocument(context.Background(), "t-1", "fake.pdf", []byte("not a pdf")); !errors.Is(err, ErrInvalidDocumentType) {
		t.Fatalf("expected ErrInvalidDocumentType for fake pdf, got %v", err)
	}
	if _, _, err := svc.UploadAcademyDocument(context.Background(), "t-1", "evil.html", []byte("<script>alert(1)</script>")); !errors.Is(err, ErrInvalidDocumentType) {
		t.Fatalf("expected ErrInvalidDocumentType for html, got %v", err)
	}

	// Vídeo presign local + stream + verify + delete
	presign, err := svc.PresignAcademyVideoUpload(context.Background(), "t-1", "l-1", "tok-1", "video/mp4", 12)
	if err != nil {
		t.Fatalf("presign video: %v", err)
	}
	if presign.Mode != "local" || !strings.Contains(presign.UploadURL, "/api/academy/lessons/l-1/videos/local-upload/tok-1") {
		t.Fatalf("unexpected presign: %+v", presign)
	}
	if _, err := svc.PresignAcademyVideoUpload(context.Background(), "t-1", "l-1", "tok-2", "video/avi", 12); !errors.Is(err, ErrInvalidVideoType) {
		t.Fatalf("expected ErrInvalidVideoType, got %v", err)
	}
	if _, err := svc.PresignAcademyVideoUpload(context.Background(), "t-1", "l-1", "tok-3", "video/mp4", MaxAcademyVideoSizeBytes+1); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}

	if _, err := svc.SaveLocalVideoStream(context.Background(), presign.Key, bytes.NewReader([]byte("0123456789ab")), MaxAcademyVideoSizeBytes); err != nil {
		t.Fatalf("save video stream: %v", err)
	}
	url, size, err := svc.VerifyUploadedObject(context.Background(), presign.Key)
	if err != nil || size != 12 || url != "/api/uploads/"+presign.Key {
		t.Fatalf("verify uploaded object failed: url=%s size=%d err=%v", url, size, err)
	}
	if err := svc.DeleteObject(context.Background(), presign.Key); err != nil {
		t.Fatalf("delete object: %v", err)
	}
	if _, _, err := svc.VerifyUploadedObject(context.Background(), presign.Key); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("expected ErrObjectNotFound after delete, got %v", err)
	}
}

func TestClubStorageLocalFallback(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewService(context.Background(), R2Config{LocalDir: dir})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}

	pngBytes := makeValidPNG(t)
	cover, err := svc.UploadClubCover(context.Background(), "t-club", pngBytes)
	if err != nil {
		t.Fatalf("upload club cover: %v", err)
	}
	if !strings.HasPrefix(cover.Key, "tenants/t-club/club/covers/") || !strings.HasSuffix(cover.Key, ".png") {
		t.Fatalf("unexpected club cover key: %s", cover.Key)
	}

	gpxPayload := []byte(`<?xml version="1.0"?><gpx version="1.1"><trk><trkseg><trkpt lat="42.0" lon="1.5"></trkpt></trkseg></trk></gpx>`)
	gpxRes, err := svc.UploadClubGpx(context.Background(), "t-club", gpxPayload)
	if err != nil {
		t.Fatalf("upload club gpx: %v", err)
	}
	if !strings.HasPrefix(gpxRes.Key, "tenants/t-club/club/gpx/") || !strings.HasSuffix(gpxRes.Key, ".gpx") {
		t.Fatalf("unexpected club gpx key: %s", gpxRes.Key)
	}

	readBack, err := svc.ReadObject(context.Background(), gpxRes.Key)
	if err != nil {
		t.Fatalf("read object: %v", err)
	}
	if !bytes.Equal(readBack, gpxPayload) {
		t.Fatalf("read object mismatch: got %q", string(readBack))
	}

	if _, err := svc.ReadObject(context.Background(), "tenants/t-club/club/gpx/missing.gpx"); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("expected ErrObjectNotFound, got %v", err)
	}
	if _, err := svc.ReadObject(context.Background(), "../../etc/passwd"); !errors.Is(err, ErrObjectNotFound) {
		t.Fatalf("expected ErrObjectNotFound on traversal, got %v", err)
	}

	if _, err := svc.UploadClubGpx(context.Background(), "t-club", nil); !errors.Is(err, ErrInvalidGPXType) {
		t.Fatalf("expected ErrInvalidGPXType for empty gpx, got %v", err)
	}
	tooBig := make([]byte, MaxClubGpxSizeBytes+1)
	if _, err := svc.UploadClubGpx(context.Background(), "t-club", tooBig); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge for oversized gpx, got %v", err)
	}
}
