package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"design-service/internal/models"

	"github.com/google/uuid"
)

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// respondError sends an error response
func respondError(w http.ResponseWriter, statusCode int, message string, err error) {
	errorMsg := message
	if err != nil {
		log.Printf("Error: %s - %v", message, err)
		errorMsg = err.Error()
	}

	response := models.ErrorResponse{
		Error:   message,
		Message: errorMsg,
	}

	respondJSON(w, statusCode, response)
}

// parseUUID extracts and parses a UUID from the URL path
func parseUUID(r *http.Request, paramName string) (uuid.UUID, error) {
	// Extract ID from path (e.g., /designs/{id})
	path := r.URL.Path
	segments := strings.Split(strings.Trim(path, "/"), "/")

	// Find the segment after the resource name
	for i, segment := range segments {
		if i > 0 && segments[i-1] != "" {
			if id, err := uuid.Parse(segment); err == nil {
				return id, nil
			}
		}
	}

	// If path parsing fails, try to get from last segment
	if len(segments) > 0 {
		lastSegment := segments[len(segments)-1]
		// Skip if it's a known endpoint like "duplicate" or "versions"
		if lastSegment != "duplicate" && lastSegment != "versions" && lastSegment != "upload" {
			return uuid.Parse(lastSegment)
		}
		// For paths like /designs/{id}/duplicate, get the second-to-last segment
		if len(segments) > 1 {
			return uuid.Parse(segments[len(segments)-2])
		}
	}

	return uuid.Nil, fmt.Errorf("invalid UUID in path")
}
