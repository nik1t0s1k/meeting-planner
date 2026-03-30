package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"meeting-planner/internal/repository"
	"meeting-planner/internal/service"
)

type MeetingHandler struct {
	Service service.MeetingService
}

func NewMeetingHandler(s service.MeetingService) *MeetingHandler {
	return &MeetingHandler{Service: s}
}

func (h *MeetingHandler) CreateMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var meeting repository.Meeting
	if err := json.NewDecoder(r.Body).Decode(&meeting); err != nil {
		http.Error(w, "Неверный JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	userRole := r.Header.Get("X-User-Role")
	if userRole == "" {
		userRole = "employee"
	}

	created, err := h.Service.CreateMeeting(meeting, userRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *MeetingHandler) GetMeetings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	meetings, err := h.Service.GetAllMeetings()
	if err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(meetings)
}

func (h *MeetingHandler) GetMeetingByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid meeting id", http.StatusBadRequest)
		return
	}
	meeting, err := h.Service.GetMeetingByID(id)
	if err != nil {
		http.Error(w, "Meeting not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(meeting)
}

func (h *MeetingHandler) UpdateMeeting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid meeting id", http.StatusBadRequest)
		return
	}
	var meeting repository.Meeting
	if err := json.NewDecoder(r.Body).Decode(&meeting); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	meeting.ID = id
	userRole := r.Header.Get("X-User-Role")
	if err := h.Service.UpdateMeeting(meeting, userRole); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
}