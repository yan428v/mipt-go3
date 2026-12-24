package api

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, ErrorResponse{Error: message})
}

func (h *handler) writeGRPCError(w http.ResponseWriter, r *http.Request, err error) {
	grpcStatus := status.Convert(err)
	switch grpcStatus.Code() {
	case codes.InvalidArgument:
		writeError(w, http.StatusBadRequest, grpcStatus.Message())
	case codes.Unauthenticated:
		writeError(w, http.StatusUnauthorized, grpcStatus.Message())
	case codes.FailedPrecondition, codes.Aborted, codes.AlreadyExists:
		writeError(w, http.StatusConflict, grpcStatus.Message())
	case codes.DeadlineExceeded:
		writeError(w, http.StatusGatewayTimeout, grpcStatus.Message())
	default:
		h.logger.Error("gRPC call failed",
			"method", r.Method, "path", r.URL.Path,
			"grpc_code", grpcStatus.Code().String(), "grpc_message", grpcStatus.Message(),
		)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}
