package service

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/twitchtv/twirp"
)

const (
	disableConferenceMediaPublishingPath = "/room/media/disable"
	enableConferenceMediaPublishingPath  = "/room/media/enable"
)

type enableConferenceMediaPublishingRequest struct {
	Room string `json:"room"`
}

func (s *LivekitServer) setupConferenceMediaPublishingRoutes(mux *http.ServeMux) {
	if s.roomService == nil {
		return
	}

	mux.HandleFunc(disableConferenceMediaPublishingPath, s.handleDisableConferenceMediaPublishing)
	mux.HandleFunc(enableConferenceMediaPublishingPath, s.handleEnableConferenceMediaPublishing)
}

func (s *LivekitServer) handleDisableConferenceMediaPublishing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		HandleErrorJson(w, r, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}

	var req SetConferenceMediaPublishingRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		HandleErrorJson(w, r, http.StatusBadRequest, err)
		return
	}

	res, err := s.roomService.DisableConferenceCameraAndMicrophonePublishing(r.Context(), &req)
	if err != nil {
		HandleErrorJson(w, r, twirpErrorToHTTPStatus(err), err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func (s *LivekitServer) handleEnableConferenceMediaPublishing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		HandleErrorJson(w, r, http.StatusMethodNotAllowed, errors.New("method not allowed"))
		return
	}

	var req enableConferenceMediaPublishingRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		HandleErrorJson(w, r, http.StatusBadRequest, err)
		return
	}

	res, err := s.roomService.EnableConferenceCameraAndMicrophonePublishing(r.Context(), req.Room)
	if err != nil {
		HandleErrorJson(w, r, twirpErrorToHTTPStatus(err), err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func twirpErrorToHTTPStatus(err error) int {
	var twerr twirp.Error
	if errors.As(err, &twerr) {
		switch twerr.Code() {
		case twirp.InvalidArgument:
			return http.StatusBadRequest
		case twirp.NotFound:
			return http.StatusNotFound
		case twirp.Unauthenticated:
			return http.StatusUnauthorized
		case twirp.PermissionDenied:
			return http.StatusForbidden
		default:
			return http.StatusInternalServerError
		}
	}

	return http.StatusInternalServerError
}
