package errors

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorResponse represents a standardized error response for HTTP clients
type ErrorResponse struct {
	Code      int    `json:"code"`                 // HTTP status code
	Message   string `json:"message"`              // Human-readable error message
	ErrorCode string `json:"error_code,omitempty"` // Machine-readable error code
	Details   string `json:"details,omitempty"`    // Additional error details
}

// GRPCToHTTPStatus converts gRPC status codes to HTTP status codes
func GRPCToHTTPStatus(code codes.Code) int {
	switch code {
	case codes.OK:
		return http.StatusOK
	case codes.Canceled:
		return http.StatusRequestTimeout
	case codes.Unknown:
		return http.StatusInternalServerError
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	case codes.FailedPrecondition:
		return http.StatusBadRequest
	case codes.Aborted:
		return http.StatusConflict
	case codes.OutOfRange:
		return http.StatusBadRequest
	case codes.Unimplemented:
		return http.StatusNotImplemented
	case codes.Internal:
		return http.StatusInternalServerError
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	case codes.DataLoss:
		return http.StatusInternalServerError
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}

// GRPCCodeToString converts gRPC status codes to readable string identifiers
func GRPCCodeToString(code codes.Code) string {
	switch code {
	case codes.OK:
		return "OK"
	case codes.Canceled:
		return "CANCELLED"
	case codes.Unknown:
		return "UNKNOWN"
	case codes.InvalidArgument:
		return "INVALID_ARGUMENT"
	case codes.DeadlineExceeded:
		return "DEADLINE_EXCEEDED"
	case codes.NotFound:
		return "NOT_FOUND"
	case codes.AlreadyExists:
		return "ALREADY_EXISTS"
	case codes.PermissionDenied:
		return "PERMISSION_DENIED"
	case codes.ResourceExhausted:
		return "RESOURCE_EXHAUSTED"
	case codes.FailedPrecondition:
		return "FAILED_PRECONDITION"
	case codes.Aborted:
		return "ABORTED"
	case codes.OutOfRange:
		return "OUT_OF_RANGE"
	case codes.Unimplemented:
		return "UNIMPLEMENTED"
	case codes.Internal:
		return "INTERNAL"
	case codes.Unavailable:
		return "UNAVAILABLE"
	case codes.DataLoss:
		return "DATA_LOSS"
	case codes.Unauthenticated:
		return "UNAUTHENTICATED"
	default:
		return "UNKNOWN"
	}
}

// CustomHTTPError writes a custom HTTP error response with standardized format
// This is the grpc-gateway v2 error handler signature
func CustomHTTPError(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
	// Extract gRPC status from error
	st, ok := status.FromError(err)
	if !ok {
		// If not a gRPC error, treat as internal server error
		st = status.New(codes.Internal, err.Error())
	}

	// Convert gRPC code to HTTP status
	httpStatus := GRPCToHTTPStatus(st.Code())

	// Create error response
	errResp := ErrorResponse{
		Code:      httpStatus,
		Message:   st.Message(),
		ErrorCode: GRPCCodeToString(st.Code()),
	}

	// Add details if available
	if len(st.Details()) > 0 {
		detailsJSON, _ := json.Marshal(st.Details())
		errResp.Details = string(detailsJSON)
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)

	// Encode and write response
	json.NewEncoder(w).Encode(errResp)
}

// WriteError is a helper function to write error responses from HTTP handlers
func WriteError(w http.ResponseWriter, httpStatus int, message string, errorCode string) {
	errResp := ErrorResponse{
		Code:      httpStatus,
		Message:   message,
		ErrorCode: errorCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	json.NewEncoder(w).Encode(errResp)
}

// WriteErrorFromGRPCCode is a helper to write errors using gRPC codes
func WriteErrorFromGRPCCode(w http.ResponseWriter, code codes.Code, message string) {
	httpStatus := GRPCToHTTPStatus(code)
	WriteError(w, httpStatus, message, GRPCCodeToString(code))
}
