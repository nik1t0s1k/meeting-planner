package service

import (
	"errors"
	"meeting-planner/internal/repository"
)

type TopicService interface {
	AddTopic(topic repository.Topic, userRole string) (*repository.Topic, error)
	GetTopics(meetingID int, statusFilter, search string) ([]repository.Topic, error)
	ApproveTopic(topicID int, userRole string) error
	RejectTopic(topicID int, userRole string) error
	UpdateOrder(topicID, orderNo int, userRole string) error
	DeleteTopic(topicID, userID int, userRole string) error
}

type topicService struct {
	repo repository.TopicRepo
}

func NewTopicService(repo repository.TopicRepo) TopicService {
	return &topicService{repo: repo}
}

func (s *topicService) AddTopic(topic repository.Topic, userRole string) (*repository.Topic, error) {
	if topic.Title == "" {
		return nil, errors.New("title обязателен")
	}
	return s.repo.Create(topic)
}

func (s *topicService) GetTopics(meetingID int, statusFilter, search string) ([]repository.Topic, error) {
	return s.repo.GetByMeeting(meetingID, statusFilter, search)
}

func (s *topicService) ApproveTopic(topicID int, userRole string) error {
	if userRole != "admin" {
		return errors.New("только admin может менять статус")
	}
	return s.repo.UpdateStatus(topicID, "approved")
}

func (s *topicService) RejectTopic(topicID int, userRole string) error {
	if userRole != "admin" {
		return errors.New("только admin может менять статус")
	}
	return s.repo.UpdateStatus(topicID, "rejected")
}

func (s *topicService) UpdateOrder(topicID, orderNo int, userRole string) error {
	if userRole != "admin" {
		return errors.New("только admin может менять порядок")
	}
	return s.repo.UpdateOrder(topicID, orderNo)
}

func (s *topicService) DeleteTopic(topicID, userID int, userRole string) error {
	authorID, err := s.repo.GetAuthorID(topicID)
	if err != nil {
		return err
	}

	if userRole != "admin" && authorID != userID {
		return errors.New("нельзя удалить чужую тему")
	}

	status, err := s.repo.GetStatus(topicID)
	if err != nil {
		return err
	}

	if userRole != "admin" && status != "pending" {
		return errors.New("можно удалить только pending тему")
	}

	return s.repo.Delete(topicID)
}