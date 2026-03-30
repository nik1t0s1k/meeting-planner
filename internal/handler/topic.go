package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"meeting-planner/internal/repository"
	"meeting-planner/internal/service"
)

type TopicHandler struct {
	Service service.TopicService
}

func NewTopicHandler(s service.TopicService) *TopicHandler {
	return &TopicHandler{Service: s}
}

func (h *TopicHandler) AddTopic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var topic repository.Topic
	if err := json.NewDecoder(r.Body).Decode(&topic); err != nil {
		http.Error(w, "Неверный JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	userRole := r.Header.Get("X-User-Role")
	topic.AuthorID, _ = strconv.Atoi(r.Header.Get("X-User-Id"))

	created, err := h.Service.AddTopic(topic, userRole)
	if err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *TopicHandler) GetTopics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	meetingID, _ := strconv.Atoi(r.URL.Query().Get("meeting_id"))
	statusFilter := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")

	topics, err := h.Service.GetTopics(meetingID, statusFilter, search)
	if err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(topics)
}

func (h *TopicHandler) ApproveTopic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topicID, _ := strconv.Atoi(r.URL.Query().Get("id"))
	userRole := r.Header.Get("X-User-Role")

	if err := h.Service.ApproveTopic(topicID, userRole); err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *TopicHandler) RejectTopic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topicID, _ := strconv.Atoi(r.URL.Query().Get("id"))
	userRole := r.Header.Get("X-User-Role")

	if err := h.Service.RejectTopic(topicID, userRole); err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *TopicHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topicID, _ := strconv.Atoi(r.URL.Query().Get("id"))
	orderNo, _ := strconv.Atoi(r.URL.Query().Get("order_no"))
	userRole := r.Header.Get("X-User-Role")

	if err := h.Service.UpdateOrder(topicID, orderNo, userRole); err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *TopicHandler) DeleteTopic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	topicID, _ := strconv.Atoi(r.URL.Query().Get("id"))
	userID, _ := strconv.Atoi(r.Header.Get("X-User-Id"))
	userRole := r.Header.Get("X-User-Role")

	if err := h.Service.DeleteTopic(topicID, userID, userRole); err != nil {
		http.Error(w, "Ошибка сервиса: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}