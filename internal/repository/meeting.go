package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
)

type Meeting struct {
	ID        int       `db:"id" json:"id"`
	Title     string    `db:"title" json:"title"`
	DateTime  time.Time `db:"date_time" json:"date_time"`
	Status    string    `db:"status" json:"status"`
	CreatedBy int       `db:"created_by" json:"created_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type MeetingRepo interface {
	Create(meeting Meeting) (*Meeting, error)
	GetAll() ([]Meeting, error)
	GetByID(id int) (*Meeting, error)
	Update(meeting Meeting) error
}

type meetingRepo struct {
	db *sqlx.DB
}

func NewMeetingRepo(db *sqlx.DB) MeetingRepo {
	return &meetingRepo{db: db}
}

func (r *meetingRepo) Create(meeting Meeting) (*Meeting, error) {
	err := r.db.QueryRow(
		`INSERT INTO meetings (title, date_time, status, created_by, created_at)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		meeting.Title, meeting.DateTime, "planned", meeting.CreatedBy, time.Now(),
	).Scan(&meeting.ID)
	if err != nil {
		return nil, err
	}
	meeting.Status = "planned"
	meeting.CreatedAt = time.Now()
	return &meeting, nil
}

func (r *meetingRepo) GetAll() ([]Meeting, error) {
	var meetings []Meeting
	err := r.db.Select(&meetings, "SELECT id, title, date_time, status, created_by, created_at FROM meetings ORDER BY date_time")
	return meetings, err
}

func (r *meetingRepo) GetByID(id int) (*Meeting, error) {
	var m Meeting
	err := r.db.Get(&m, "SELECT id, title, date_time, status, created_by, created_at FROM meetings WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *meetingRepo) Update(meeting Meeting) error {
	_, err := r.db.Exec("UPDATE meetings SET title=$1, date_time=$2, status=$3 WHERE id=$4",
		meeting.Title, meeting.DateTime, meeting.Status, meeting.ID)
	return err
}