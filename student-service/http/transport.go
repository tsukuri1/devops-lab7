package http

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/student-service/student"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/gorilla/mux"

	"example.com/student-service/transport"
)

func NewService(endpoints transport.Endpoints, logger log.Logger) http.Handler {
	r := mux.NewRouter()
	options := []kithttp.ServerOption{
		kithttp.ServerErrorLogger(logger),
		kithttp.ServerErrorEncoder(encodeError),
	}

	r.Methods("POST").Path("/students").Handler(kithttp.NewServer(
		endpoints.Create, decodeCreateRequest, encodeResponse, options...,
	))
	r.Methods("GET").Path("/students/{id}").Handler(kithttp.NewServer(
		endpoints.GetByID, decodeGetByIDRequest, encodeResponse, options...,
	))
	r.Methods("PATCH").Path("/students/{id}/group").Handler(kithttp.NewServer(
		endpoints.ChangeGroup, decodeChangeGroupRequest, encodeResponse, options...,
	))

	return r
}

func decodeCreateRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req transport.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req.Student); err != nil {
		return nil, student.ErrInvalidStudent
	}
	return req, nil
}

func decodeGetByIDRequest(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	return transport.GetByIDRequest{ID: vars["id"]}, nil
}

func decodeChangeGroupRequest(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	req := transport.ChangeGroupRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, student.ErrInvalidGroup
	}
	req.ID = vars["id"]
	return req, nil
}

func encodeResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	status := http.StatusInternalServerError
	if errors.Is(err, student.ErrStudentNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, student.ErrInvalidGroup) || errors.Is(err, student.ErrInvalidStudent) {
		status = http.StatusBadRequest
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
}
