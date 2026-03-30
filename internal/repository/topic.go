package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
)

type Topic struct {
	ID          int       `db:"id" json:"id"`
	MeetingID   int       `db:"meeting_id" json:"meeting_id"`
	AuthorID    int       `db:"author_id" json:"author_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	Status      string    `db:"status" json:"status"`
	OrderNo     int       `db:"order_no" json:"order_no"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type TopicRepo interface {
	Create(topic Topic) (*Topic, error)
	GetByMeeting(meetingID int, statusFilter, search string) ([]Topic, error)
	UpdateStatus(topicID int, status string) error
	UpdateOrder(topicID, orderNo int) error
	Delete(topicID int) error
	GetAuthorID(topicID int) (int, error)
	GetStatus(topicID int) (string, error)
}

type topicRepo struct {
	db *sqlx.DB
}

func NewTopicRepo(db *sqlx.DB) TopicRepo {
	return &topicRepo{db: db}
}

func (r *topicRepo) Create(topic Topic) (*Topic, error) {
	err := r.db.QueryRow(
		`INSERT INTO topics (meeting_id, author_id, title, description, status, order_no, created_at)
		 VALUES ($1, $2, $3, $4, 'pending', 0, $5) RETURNING id, created_at`,
		topic.MeetingID, topic.AuthorID, topic.Title, topic.Description, time.Now(),
	).Scan(&topic.ID, &topic.CreatedAt)
	if err != nil {
		return nil, err
	}
	topic.Status = "pending"
	topic.OrderNo = 0
	return &topic, nil
}

func (r *topicRepo) GetByMeeting(meetingID int, statusFilter, search string) ([]Topic, error) {
	var topics []Topic
	query := "SELECT * FROM topics WHERE meeting_id=$1"
	args := []interface{}{meetingID}
	if statusFilter != "" && statusFilter != "all" {
		query += " AND status=$2"
		args = append(args, statusFilter)
	}
	if search != "" {
		if statusFilter != "" && statusFilter != "all" {
			query += " AND title ILIKE $3"
			args = append(args, "%"+search+"%")
		} else {
			query += " AND title ILIKE $2"
			args = append(args, "%"+search+"%")
		}
	}
	query += " ORDER BY order_no"
	err := r.db.Select(&topics, query, args...)
	return topics, err
}

func (r *topicRepo) UpdateStatus(topicID int, status string) error {
	_, err := r.db.Exec("UPDATE topics SET status=$1 WHERE id=$2", status, topicID)
	return err
}

func (r *topicRepo) UpdateOrder(topicID, orderNo int) error {
	_, err := r.db.Exec("UPDATE topics SET order_no=$1 WHERE id=$2", orderNo, topicID)
	return err
}

func (r *topicRepo) Delete(topicID int) error {
	_, err := r.db.Exec("DELETE FROM topics WHERE id=$1", topicID)
	return err
}

func (r *topicRepo) GetAuthorID(topicID int) (int, error) {
	var authorID int
	err := r.db.Get(&authorID, "SELECT author_id FROM topics WHERE id=$1", topicID)
	return authorID, err
}

func (r *topicRepo) GetStatus(topicID int) (string, error) {
	var status string
	err := r.db.Get(&status, "SELECT status FROM topics WHERE id=$1", topicID)
	return status, err
}