package response

import (
	"encoding/json"
	"net/http"
)

func SuccessResponse(w http.ResponseWriter,statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"response": map[string]interface{}{
			"status": message,
			"code":   statusCode,
			"data":   data,
		},
	})
}