package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

const (
	MaxLogoSizeBytes            = 2 * 1024 * 1024   // 2 MB
	MaxFormCoverSizeBytes       = 5 * 1024 * 1024   // 5 MB
	MaxAcademyImageSizeBytes    = 5 * 1024 * 1024   // 5 MB
	MaxAcademyDocumentSizeBytes = 20 * 1024 * 1024  // 20 MB
	MaxAcademyVideoSizeBytes    = 500 * 1024 * 1024 // 500 MB
	MaxClubCoverSizeBytes       = 5 * 1024 * 1024   // 5 MB
	MaxClubGpxSizeBytes         = 10 * 1024 * 1024  // 10 MB
	VideoPresignTTL             = 15 * time.Minute
)

var (
	ErrInvalidImageType     = errors.New("invalid image type: only PNG, JPEG, and WEBP are allowed")
	ErrInvalidDocumentType  = errors.New("invalid document type: only PDF, DOCX, XLSX, PPTX, TXT, and CSV are allowed")
	ErrInvalidVideoType     = errors.New("invalid video type: only MP4, WebM, and MOV are allowed")
	ErrInvalidGPXType       = errors.New("invalid GPX file")
	ErrFileTooLarge         = errors.New("file exceeds maximum allowed size")
	ErrObjectNotFound       = errors.New("stored object not found")
	ErrStorageLimitExceeded = errors.New("storage limit reached for this tenant")
)

// QuotaTracker controla i comptabilitza l'espai d'emmagatzematge consumit per cada tenant.
type QuotaTracker interface {
	CheckStorageAvailable(ctx context.Context, tenantID string, deltaBytes int64) error
	CheckAndReserveStorage(ctx context.Context, tenantID string, deltaBytes int64) error
	ReleaseStorage(ctx context.Context, tenantID string, bytes int64) error
}

var allowedImageExt = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

var allowedDocumentMime = map[string]string{
	".pdf":  "application/pdf",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".txt":  "text/plain; charset=utf-8",
	".csv":  "text/csv; charset=utf-8",
}

var allowedVideoExt = map[string]string{
	"video/mp4":       ".mp4",
	"video/webm":      ".webm",
	"video/quicktime": ".mov",
}

// VideoPresignResult conté la URL pre-signada (R2) o l'endpoint local autenticada (dev).
type VideoPresignResult struct {
	Key       string
	UploadURL string
	Method    string
	Headers   map[string]string
	ExpiresAt time.Time
	Mode      string // "r2" | "local"
}

// UploadResult conté la clau i la URL pública del fitxer pujat.
type UploadResult struct {
	Key string
	URL string
}

// Uploader permet pujar imatges de branding (Cloudflare R2 o fallback local en dev).
type Uploader interface {
	UploadTenantLogo(ctx context.Context, tenantID string, data []byte) (UploadResult, error)
}

type R2Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	PublicURL       string
	LocalDir        string
	RequireR2       bool
}

type Service struct {
	s3Client  *s3.Client
	bucket    string
	publicURL string
	localDir  string
	useR2     bool
	quota     QuotaTracker
}

// SetQuotaTracker injecta el controlador de quota d'emmagatzematge per tenant.
func (s *Service) SetQuotaTracker(q QuotaTracker) {
	s.quota = q
}

func tenantIDFromKey(key string) string {
	parts := strings.Split(strings.TrimLeft(key, "/"), "/")
	if len(parts) >= 2 && parts[0] == "tenants" {
		return parts[1]
	}
	return ""
}

// NewService crea un servei d'emmagatzematge Cloudflare R2 amb fallback local si no hi ha credencials.
func NewService(ctx context.Context, cfg R2Config) (*Service, error) {
	localDir := cfg.LocalDir
	if localDir == "" {
		localDir = "./uploads"
	}

	if cfg.AccountID == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" || cfg.Bucket == "" {
		if cfg.RequireR2 {
			return nil, errors.New("R2 storage credentials (R2_ACCOUNT_ID, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY, R2_BUCKET) are required in production")
		}
		if err := os.MkdirAll(localDir, 0o750); err != nil {
			return nil, fmt.Errorf("create local uploads dir: %w", err)
		}
		return &Service{
			localDir: localDir,
			useR2:    false,
		}, nil
	}

	endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)
	awsCfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion("auto"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load r2 config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})

	return &Service{
		s3Client:  client,
		bucket:    cfg.Bucket,
		publicURL: strings.TrimRight(cfg.PublicURL, "/"),
		localDir:  localDir,
		useR2:     true,
	}, nil
}

// UseR2 indica si el servei està operant contra Cloudflare R2 (true) o fallback local (false).
func (s *Service) UseR2() bool {
	return s.useR2
}

// DetectAndValidateImage comprova la mida i el MIME real dels bytes (rebutjant SVG o qualsevol altre format).
func DetectAndValidateImage(data []byte, maxSize int) (string, string, error) {
	if len(data) == 0 {
		return "", "", ErrInvalidImageType
	}
	if len(data) > maxSize {
		return "", "", ErrFileTooLarge
	}

	mimeType := http.DetectContentType(data)
	ext, ok := allowedImageExt[mimeType]
	if !ok {
		return "", "", ErrInvalidImageType
	}
	return mimeType, ext, nil
}

// UploadTenantLogo valida la imatge i la desa sota tenants/<tenant_id>/branding/<uuid>.<ext>.
func (s *Service) UploadTenantLogo(ctx context.Context, tenantID string, data []byte) (UploadResult, error) {
	return s.uploadImage(ctx, tenantID, "branding", data, MaxLogoSizeBytes)
}

// UploadFormCover valida la imatge i la desa sota tenants/<tenant_id>/form/<uuid>.<ext>.
func (s *Service) UploadFormCover(ctx context.Context, tenantID string, data []byte) (UploadResult, error) {
	return s.uploadImage(ctx, tenantID, "form", data, MaxFormCoverSizeBytes)
}

// UploadAcademyCover valida la imatge i la desa sota tenants/<tenant_id>/academy/covers/<uuid>.<ext>.
func (s *Service) UploadAcademyCover(ctx context.Context, tenantID string, data []byte) (UploadResult, error) {
	return s.uploadImage(ctx, tenantID, "academy/covers", data, MaxAcademyImageSizeBytes)
}

// UploadAcademyImage valida la imatge i la desa sota tenants/<tenant_id>/academy/images/<uuid>.<ext>.
func (s *Service) UploadAcademyImage(ctx context.Context, tenantID string, data []byte) (UploadResult, error) {
	return s.uploadImage(ctx, tenantID, "academy/images", data, MaxAcademyImageSizeBytes)
}

// UploadClubCover valida la imatge i la desa sota tenants/<tenant_id>/club/covers/<uuid>.<ext>.
func (s *Service) UploadClubCover(ctx context.Context, tenantID string, data []byte) (UploadResult, error) {
	return s.uploadImage(ctx, tenantID, "club/covers", data, MaxClubCoverSizeBytes)
}

// UploadClubGpx desa un fitxer GPX ja validat sota tenants/<tenant_id>/club/gpx/<uuid>.gpx.
func (s *Service) UploadClubGpx(ctx context.Context, tenantID string, data []byte) (UploadResult, error) {
	if len(data) == 0 {
		return UploadResult{}, ErrInvalidGPXType
	}
	if len(data) > MaxClubGpxSizeBytes {
		return UploadResult{}, ErrFileTooLarge
	}
	if s.quota != nil {
		if err := s.quota.CheckAndReserveStorage(ctx, tenantID, int64(len(data))); err != nil {
			return UploadResult{}, err
		}
	}

	key := fmt.Sprintf("tenants/%s/club/gpx/%s.gpx", tenantID, uuid.NewString())
	if s.useR2 {
		_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(data),
			ContentType: aws.String("application/gpx+xml"),
		})
		if err != nil {
			if s.quota != nil {
				_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
			}
			return UploadResult{}, fmt.Errorf("upload gpx to r2: %w", err)
		}
		return UploadResult{Key: key, URL: s.objectPublicURL(key)}, nil
	}

	targetPath, err := s.safeLocalPath(key)
	if err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o750); err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, fmt.Errorf("create upload subdir: %w", err)
	}
	if err := os.WriteFile(targetPath, data, 0o640); err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, fmt.Errorf("write local gpx: %w", err)
	}
	return UploadResult{Key: key, URL: "/api/uploads/" + key}, nil
}

// ReadObject llegeix el contingut binari d'un objecte des de R2 o del disc local.
func (s *Service) ReadObject(ctx context.Context, key string) ([]byte, error) {
	if strings.TrimSpace(key) == "" {
		return nil, ErrObjectNotFound
	}
	if s.useR2 {
		out, err := s.s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		})
		if err != nil {
			return nil, ErrObjectNotFound
		}
		defer func() { _ = out.Body.Close() }()
		return io.ReadAll(io.LimitReader(out.Body, MaxClubGpxSizeBytes+1))
	}

	targetPath, err := s.safeLocalPath(key)
	if err != nil {
		return nil, ErrObjectNotFound
	}
	data, err := os.ReadFile(targetPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrObjectNotFound
		}
		return nil, err
	}
	return data, nil
}

// DetectAndValidateDocument comprova mida, extensió i signatura/contingut bàsic d'un document.
func DetectAndValidateDocument(filename string, data []byte, maxSize int) (string, string, error) {
	if len(data) == 0 {
		return "", "", ErrInvalidDocumentType
	}
	if len(data) > maxSize {
		return "", "", ErrFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	canonicalMime, ok := allowedDocumentMime[ext]
	if !ok {
		return "", "", ErrInvalidDocumentType
	}

	switch ext {
	case ".pdf":
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return "", "", ErrInvalidDocumentType
		}
	case ".docx", ".xlsx", ".pptx":
		if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
			return "", "", ErrInvalidDocumentType
		}
	case ".txt", ".csv":
		if bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
			return "", "", ErrInvalidDocumentType
		}
		detected := http.DetectContentType(data)
		if strings.HasPrefix(detected, "text/html") || strings.Contains(detected, "svg") || strings.HasPrefix(detected, "application/") {
			return "", "", ErrInvalidDocumentType
		}
	}

	return canonicalMime, ext, nil
}

// UploadAcademyDocument valida i desa un document sota tenants/<tenant_id>/academy/documents/<uuid><ext>.
func (s *Service) UploadAcademyDocument(ctx context.Context, tenantID, filename string, data []byte) (UploadResult, string, error) {
	mimeType, ext, err := DetectAndValidateDocument(filename, data, MaxAcademyDocumentSizeBytes)
	if err != nil {
		return UploadResult{}, "", err
	}
	if s.quota != nil {
		if err := s.quota.CheckAndReserveStorage(ctx, tenantID, int64(len(data))); err != nil {
			return UploadResult{}, "", err
		}
	}

	key := fmt.Sprintf("tenants/%s/academy/documents/%s%s", tenantID, uuid.NewString(), ext)
	if s.useR2 {
		_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(data),
			ContentType: aws.String(mimeType),
		})
		if err != nil {
			if s.quota != nil {
				_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
			}
			return UploadResult{}, "", fmt.Errorf("upload document to r2: %w", err)
		}
		return UploadResult{Key: key, URL: s.objectPublicURL(key)}, mimeType, nil
	}

	targetPath, err := s.safeLocalPath(key)
	if err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, "", err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o750); err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, "", fmt.Errorf("create upload subdir: %w", err)
	}
	if err := os.WriteFile(targetPath, data, 0o640); err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, "", fmt.Errorf("write local document: %w", err)
	}
	return UploadResult{Key: key, URL: "/api/uploads/" + key}, mimeType, nil
}

// PresignAcademyVideoUpload genera una URL pre-signada (R2) o una ruta local autenticada (dev).
func (s *Service) PresignAcademyVideoUpload(ctx context.Context, tenantID, lessonID, uploadToken, mimeType string, sizeBytes int64) (VideoPresignResult, error) {
	ext, ok := allowedVideoExt[strings.TrimSpace(strings.ToLower(mimeType))]
	if !ok {
		return VideoPresignResult{}, ErrInvalidVideoType
	}
	if sizeBytes <= 0 {
		return VideoPresignResult{}, ErrInvalidVideoType
	}
	if sizeBytes > MaxAcademyVideoSizeBytes {
		return VideoPresignResult{}, ErrFileTooLarge
	}
	if s.quota != nil {
		if err := s.quota.CheckStorageAvailable(ctx, tenantID, sizeBytes); err != nil {
			return VideoPresignResult{}, err
		}
	}

	normalizedMime := strings.TrimSpace(strings.ToLower(mimeType))
	key := fmt.Sprintf("tenants/%s/academy/videos/%s%s", tenantID, uuid.NewString(), ext)
	expiresAt := time.Now().UTC().Add(VideoPresignTTL)

	if s.useR2 {
		presignClient := s3.NewPresignClient(s.s3Client)
		req, err := presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
			Bucket:        aws.String(s.bucket),
			Key:           aws.String(key),
			ContentType:   aws.String(normalizedMime),
			ContentLength: aws.Int64(sizeBytes),
		}, s3.WithPresignExpires(VideoPresignTTL))
		if err != nil {
			return VideoPresignResult{}, fmt.Errorf("presign video put: %w", err)
		}
		return VideoPresignResult{
			Key:       key,
			UploadURL: req.URL,
			Method:    http.MethodPut,
			Headers:   map[string]string{"Content-Type": normalizedMime},
			ExpiresAt: expiresAt,
			Mode:      "r2",
		}, nil
	}

	return VideoPresignResult{
		Key:       key,
		UploadURL: fmt.Sprintf("/api/academy/lessons/%s/videos/local-upload/%s", lessonID, uploadToken),
		Method:    http.MethodPut,
		Headers:   map[string]string{"Content-Type": normalizedMime},
		ExpiresAt: expiresAt,
		Mode:      "local",
	}, nil
}

// SaveLocalVideoStream desa un vídeo en streaming dins del directori local (només entorn dev).
func (s *Service) SaveLocalVideoStream(_ context.Context, key string, r io.Reader, maxBytes int64) (int64, error) {
	targetPath, err := s.safeLocalPath(key)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o750); err != nil {
		return 0, fmt.Errorf("create local video dir: %w", err)
	}
	tmpPath := targetPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return 0, fmt.Errorf("create temp video file: %w", err)
	}
	written, copyErr := io.Copy(f, io.LimitReader(r, maxBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return 0, fmt.Errorf("write local video: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return 0, fmt.Errorf("close local video: %w", closeErr)
	}
	if written == 0 {
		_ = os.Remove(tmpPath)
		return 0, ErrInvalidVideoType
	}
	if written > maxBytes {
		_ = os.Remove(tmpPath)
		return 0, ErrFileTooLarge
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return 0, fmt.Errorf("finalize local video: %w", err)
	}
	return written, nil
}

// VerifyUploadedObject comprova que un objecte existeix a R2 o al disc local i retorna URL i mida.
func (s *Service) VerifyUploadedObject(ctx context.Context, key string) (string, int64, error) {
	var (
		url  string
		size int64
	)
	if s.useR2 {
		out, err := s.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		})
		if err != nil {
			return "", 0, ErrObjectNotFound
		}
		if out.ContentLength != nil {
			size = *out.ContentLength
		}
		url = s.objectPublicURL(key)
	} else {
		targetPath, err := s.safeLocalPath(key)
		if err != nil {
			return "", 0, ErrObjectNotFound
		}
		info, err := os.Stat(targetPath)
		if err != nil || info.IsDir() {
			return "", 0, ErrObjectNotFound
		}
		url = "/api/uploads/" + key
		size = info.Size()
	}

	if s.quota != nil && size > 0 {
		if tid := tenantIDFromKey(key); tid != "" {
			if err := s.quota.CheckAndReserveStorage(ctx, tid, size); err != nil {
				_ = s.deleteRawObject(ctx, key)
				return "", 0, err
			}
		}
	}
	return url, size, nil
}

func (s *Service) deleteRawObject(ctx context.Context, key string) error {
	if s.useR2 {
		_, err := s.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(key),
		})
		return err
	}
	targetPath, err := s.safeLocalPath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(targetPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// DeleteObject elimina de forma best-effort un objecte a R2 o disc local i allibera quota.
func (s *Service) DeleteObject(ctx context.Context, key string) error {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	var freedBytes int64
	if s.quota != nil {
		if s.useR2 {
			if out, err := s.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
				Bucket: aws.String(s.bucket),
				Key:    aws.String(key),
			}); err == nil && out.ContentLength != nil {
				freedBytes = *out.ContentLength
			}
		} else if targetPath, err := s.safeLocalPath(key); err == nil {
			if info, err := os.Stat(targetPath); err == nil && !info.IsDir() {
				freedBytes = info.Size()
			}
		}
	}
	if err := s.deleteRawObject(ctx, key); err != nil {
		return err
	}
	if s.quota != nil && freedBytes > 0 {
		if tid := tenantIDFromKey(key); tid != "" {
			_ = s.quota.ReleaseStorage(ctx, tid, freedBytes)
		}
	}
	return nil
}

func (s *Service) objectPublicURL(key string) string {
	if s.publicURL != "" {
		return s.publicURL + "/" + key
	}
	return key
}

func (s *Service) safeLocalPath(key string) (string, error) {
	cleanBase, err := filepath.Abs(s.localDir)
	if err != nil {
		return "", err
	}
	cleanKey := filepath.Clean(filepath.FromSlash(strings.TrimLeft(key, "/")))
	if cleanKey == "." || strings.HasPrefix(cleanKey, "..") {
		return "", errors.New("invalid storage key")
	}
	target := filepath.Join(cleanBase, cleanKey)
	if !strings.HasPrefix(target, cleanBase+string(os.PathSeparator)) {
		return "", errors.New("storage key escapes local directory")
	}
	return target, nil
}

func (s *Service) uploadImage(ctx context.Context, tenantID, subdir string, data []byte, maxSize int) (UploadResult, error) {
	mimeType, ext, err := DetectAndValidateImage(data, maxSize)
	if err != nil {
		return UploadResult{}, err
	}
	if s.quota != nil {
		if err := s.quota.CheckAndReserveStorage(ctx, tenantID, int64(len(data))); err != nil {
			return UploadResult{}, err
		}
	}

	key := fmt.Sprintf("tenants/%s/%s/%s%s", tenantID, subdir, uuid.NewString(), ext)

	if s.useR2 {
		_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(data),
			ContentType: aws.String(mimeType),
		})
		if err != nil {
			if s.quota != nil {
				_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
			}
			return UploadResult{}, fmt.Errorf("upload to r2: %w", err)
		}
		publicURL := key
		if s.publicURL != "" {
			publicURL = s.publicURL + "/" + key
		}
		return UploadResult{Key: key, URL: publicURL}, nil
	}

	targetPath, err := s.safeLocalPath(key)
	if err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o750); err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, fmt.Errorf("create upload subdir: %w", err)
	}
	if err := os.WriteFile(targetPath, data, 0o640); err != nil {
		if s.quota != nil {
			_ = s.quota.ReleaseStorage(ctx, tenantID, int64(len(data)))
		}
		return UploadResult{}, fmt.Errorf("write local upload: %w", err)
	}
	return UploadResult{
		Key: key,
		URL: "/api/uploads/" + key,
	}, nil
}
