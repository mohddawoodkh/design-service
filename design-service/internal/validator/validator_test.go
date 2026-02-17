package validator

import (
	"strings"
	"testing"

	"design-service/internal/models"
)

func TestValidateCanvasJSON(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name      string
		canvasJSON models.JSONB
		wantErr   bool
		errMsg    string
	}{
		{
			name: "valid canvas JSON",
			canvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{},
			},
			wantErr: false,
		},
		{
			name:       "nil canvas JSON",
			canvasJSON: nil,
			wantErr:    true,
			errMsg:     "canvas_json cannot be null",
		},
		{
			name: "missing version field",
			canvasJSON: models.JSONB{
				"objects": []interface{}{},
			},
			wantErr: true,
			errMsg:  "must contain 'version' field",
		},
		{
			name: "missing objects field",
			canvasJSON: models.JSONB{
				"version": "1.0",
			},
			wantErr: true,
			errMsg:  "must contain 'objects' field",
		},
		{
			name: "valid canvas with objects",
			canvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{
					map[string]interface{}{
						"type": "rect",
						"x":    100,
						"y":    100,
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateCanvasJSON(tt.canvasJSON)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateCanvasJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("ValidateCanvasJSON() error = %v, want error containing %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestCompressJSON(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name           string
		canvasJSON     models.JSONB
		wantCompressed bool
		wantErr        bool
	}{
		{
			name: "small JSON - no compression",
			canvasJSON: models.JSONB{
				"version": "1.0",
				"objects": []interface{}{},
			},
			wantCompressed: false,
			wantErr:        false,
		},
		{
			name: "large JSON - should compress",
			canvasJSON: func() models.JSONB {
				objects := make([]interface{}, 100)
				for i := range objects {
					objects[i] = map[string]interface{}{
						"type": "rect",
						"x":    i * 10,
						"y":    i * 10,
						"data": strings.Repeat("test", 10),
					}
				}
				return models.JSONB{
					"version": "1.0",
					"objects": objects,
				}
			}(),
			wantCompressed: true,
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, compressed, err := v.CompressJSON(tt.canvasJSON)
			if (err != nil) != tt.wantErr {
				t.Errorf("CompressJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if compressed != tt.wantCompressed {
				t.Errorf("CompressJSON() compressed = %v, want %v", compressed, tt.wantCompressed)
			}
			if data == nil {
				t.Error("CompressJSON() returned nil data")
			}
		})
	}
}

func TestValidateDesignName(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid name",
			input:   "My Design",
			wantErr: false,
		},
		{
			name:    "empty name",
			input:   "",
			wantErr: true,
		},
		{
			name:    "very long name",
			input:   strings.Repeat("a", 300),
			wantErr: true,
		},
		{
			name:    "max length name",
			input:   strings.Repeat("a", 255),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateDesignName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDesignName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateTemplateName(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid template name",
			input:   "Business Card Template",
			wantErr: false,
		},
		{
			name:    "empty template name",
			input:   "",
			wantErr: true,
		},
		{
			name:    "too long template name",
			input:   strings.Repeat("x", 300),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := v.ValidateTemplateName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTemplateName() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidImageMagicNumber(t *testing.T) {
	v := NewValidator()

	tests := []struct {
		name  string
		data  []byte
		want  bool
	}{
		{
			name: "valid PNG",
			data: []byte{0x89, 0x50, 0x4E, 0x47},
			want: true,
		},
		{
			name: "valid JPEG",
			data: []byte{0xFF, 0xD8, 0xFF, 0xE0},
			want: true,
		},
		{
			name: "invalid magic number",
			data: []byte{0x00, 0x00, 0x00, 0x00},
			want: false,
		},
		{
			name: "too short data",
			data: []byte{0x89, 0x50},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := v.isValidImageMagicNumber(tt.data); got != tt.want {
				t.Errorf("isValidImageMagicNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}

// BenchmarkCompressJSON benchmarks JSON compression
func BenchmarkCompressJSON(b *testing.B) {
	v := NewValidator()

	// Create a large canvas JSON
	objects := make([]interface{}, 100)
	for i := range objects {
		objects[i] = map[string]interface{}{
			"type":   "rect",
			"x":      i * 10,
			"y":      i * 10,
			"width":  100,
			"height": 100,
			"fill":   "#FF0000",
		}
	}
	canvasJSON := models.JSONB{
		"version": "1.0",
		"objects": objects,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = v.CompressJSON(canvasJSON)
	}
}

// BenchmarkValidateCanvasJSON benchmarks canvas validation
func BenchmarkValidateCanvasJSON(b *testing.B) {
	v := NewValidator()
	canvasJSON := models.JSONB{
		"version": "1.0",
		"objects": []interface{}{
			map[string]interface{}{
				"type": "rect",
				"x":    100,
				"y":    100,
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = v.ValidateCanvasJSON(canvasJSON)
	}
}
