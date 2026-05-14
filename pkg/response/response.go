package response

import (
    "encoding/json"
    "net/http"
)

// APIResponse adalah standar response JSON.
type APIResponse struct {
    Success bool        `json:"success"`
    Message string      `json:"message,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Errors  interface{} `json:"errors,omitempty"`
    Meta    *Meta       `json:"meta,omitempty"`
}

// Meta untuk pagination
type Meta struct {
    Total       int64 `json:"total"`
    CurrentPage int   `json:"current_page"`
    LastPage    int   `json:"last_page"`
    Limit       int   `json:"limit"`
}

// JSON mengirim response JSON standar.
func JSON(w http.ResponseWriter, code int, success bool, message string, data interface{}, errors interface{}, meta *Meta) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)

    resp := APIResponse{
        Success: success,
        Message: message,
        Data:    data,
        Errors:  errors,
        Meta:    meta,
    }

    _ = json.NewEncoder(w).Encode(resp)
}

// Success mengirim response 200/201 berhasil.
func Success(w http.ResponseWriter, code int, message string, data interface{}) {
    JSON(w, code, true, message, data, nil, nil)
}

// Error mengirim response error.
func Error(w http.ResponseWriter, code int, message string, errors interface{}) {
    JSON(w, code, false, message, nil, errors, nil)
}
