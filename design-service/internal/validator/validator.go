package validator

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strings"

	"design-service/internal/models"
)

const (
	MaxFileSize        = 10 * 1024 * 1024 // 10MB
	MaxJSONSize        = 5 * 1024 * 1024  // 5MB
	CompressionMinSize = 1024             // Compress if JSON > 1KB
)

// Allowed MIME types
var (
	AllowedImageMimeTypes = map[string]bool{
		"image/png":  true,
		"image/jpeg": true,
		"image/jpg":  true,
	}

	AllowedFontMimeTypes = map[string]bool{
		"font/ttf":                true,
		"font/otf":                true,
		"application/x-font-ttf":  true,
		"application/x-font-otf":  true,
		"application/octet-stream": true, // Some browsers send this for fonts
	}
)

// Validator handles validation logic
type Validator struct{}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateCanvasJSON validates the canvas JSON structure
func (v *Validator) ValidateCanvasJSON(canvasJSON models.JSONB) error {
	if canvasJSON == nil {
		return errors.New("canvas_json cannot be null")
	}

	// Convert to JSON bytes to check size
	jsonBytes, err := json.Marshal(canvasJSON)
	if err != nil {
		return fmt.Errorf("invalid JSON structure: %w", err)
	}

	if len(jsonBytes) > MaxJSONSize {
		return fmt.Errorf("canvas JSON exceeds maximum size of %d bytes", MaxJSONSize)
	}

	// Basic structure validation - should have version and objects
	if _, ok := canvasJSON["version"]; !ok {
		return errors.New("canvas_json must contain 'version' field")
	}

	if _, ok := canvasJSON["objects"]; !ok {
		return errors.New("canvas_json must contain 'objects' field")
	}

	return nil
}

// CompressJSON compresses JSON if it exceeds the minimum size
func (v *Validator) CompressJSON(canvasJSON models.JSONB) ([]byte, bool, error) {
	jsonBytes, err := json.Marshal(canvasJSON)
	if err != nil {
		return nil, false, err
	}

	// Only compress if larger than minimum size
	if len(jsonBytes) < CompressionMinSize {
		return jsonBytes, false, nil
	}

	var buf bytes.Buffer
	gzipWriter := gzip.NewWriter(&buf)

	if _, err := gzipWriter.Write(jsonBytes); err != nil {
		return nil, false, err
	}

	if err := gzipWriter.Close(); err != nil {
		return nil, false, err
	}

	return buf.Bytes(), true, nil
}

// DecompressJSON decompresses gzipped JSON
func (v *Validator) DecompressJSON(data []byte) (models.JSONB, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	var result models.JSONB
	if err := json.Unmarshal(decompressed, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// ValidateFile validates uploaded file
func (v *Validator) ValidateFile(fileHeader *multipart.FileHeader, assetType string) error {
	// Check file size
	if fileHeader.Size > MaxFileSize {
		return fmt.Errorf("file size %d exceeds maximum allowed size of %d bytes", fileHeader.Size, MaxFileSize)
	}

	if fileHeader.Size == 0 {
		return errors.New("file is empty")
	}

	// Open file to check content
	file, err := fileHeader.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Read first 512 bytes to detect content type
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Detect content type
	contentType := fileHeader.Header.Get("Content-Type")

	// Validate based on asset type
	switch assetType {
	case "image":
		if !AllowedImageMimeTypes[contentType] {
			return fmt.Errorf("invalid image mime type: %s. Allowed: png, jpeg, jpg", contentType)
		}

		// Additional check: verify it's actually an image by magic numbers
		if !v.isValidImageMagicNumber(buffer[:n]) {
			return errors.New("file content does not match image format")
		}

	case "font":
		if !AllowedFontMimeTypes[contentType] {
			// Be more lenient with fonts as browsers vary in content-type
			ext := strings.ToLower(fileHeader.Filename[strings.LastIndex(fileHeader.Filename, ".")+1:])
			if ext != "ttf" && ext != "otf" {
				return fmt.Errorf("invalid font file extension: %s. Allowed: ttf, otf", ext)
			}
		}

	default:
		return fmt.Errorf("invalid asset type: %s", assetType)
	}

	return nil
}

// isValidImageMagicNumber checks if the file starts with valid image magic numbers
func (v *Validator) isValidImageMagicNumber(data []byte) bool {
	if len(data) < 4 {
		return false
	}

	// PNG magic number: 89 50 4E 47
	if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return true
	}

	// JPEG magic number: FF D8 FF
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return true
	}

	return false
}

// ValidateDesignName validates design name
func (v *Validator) ValidateDesignName(name string) error {
	if name == "" {
		return errors.New("design name cannot be empty")
	}
	if len(name) > 255 {
		return errors.New("design name too long (max 255 characters)")
	}
	return nil
}

// ValidateTemplateName validates template name
func (v *Validator) ValidateTemplateName(name string) error {
	if name == "" {
		return errors.New("template name cannot be empty")
	}
	if len(name) > 255 {
		return errors.New("template name too long (max 255 characters)")
	}
	return nil
}
