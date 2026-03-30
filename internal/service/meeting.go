package service

import (
	"errors"
	"time"

	"meeting-planner/internal/repository"
)

type MeetingService interface {
	CreateMeeting(meeting repository.Meeting, userRole string) (*repository.Meeting, error)
	GetAllMeetings() ([]repository.Meeting, error)
	GetMeetingByID(id int) (*repository.Meeting, error)
	UpdateMeeting(meeting repository.Meeting, userRole string) error
}

type meetingService struct {
	repo repository.MeetingRepo
}

func NewMeetingService(repo repository.MeetingRepo) MeetingService {
	return &meetingService{repo: repo}
}

func (s *meetingService) CreateMeeting(meeting repository.Meeting, userRole string) (*repository.Meeting, error) {
	if userRole != "admin" {
		return nil, errors.New("только admin может создавать встречи")
	}
	if meeting.Title == "" {
		return nil, errors.New("title обязателен")
	}
	if meeting.DateTime.Before(time.Now()) {
		return nil, errors.New("дата встречи не может быть в прошлом")
	}
	return s.repo.Create(meeting)
}

func (s *meetingService) GetAllMeetings() ([]repository.Meeting, error) {
	return s.repo.GetAll()
}

func (s *meetingService) GetMeetingByID(id int) (*repository.Meeting, error) {
	return s.repo.GetByID(id)
}

func (s *meetingService) UpdateMeeting(meeting repository.Meeting, userRole string) error {
	if userRole != "admin" {
		return errors.New("только admin может редактировать встречи")
	}
	if meeting.Title == "" {
		return errors.New("title обязателен")
	}
	if meeting.DateTime.Before(time.Now()) && meeting.Status != "completed" {
		return errors.New("дата встречи не может быть в прошлом, если она не завершена")
	}
	return s.repo.Update(meeting)
}