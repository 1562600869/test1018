package main

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Member struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Role     string `json:"role"`
}

type Milestone struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	TargetDate  string `json:"target_date"`
	Description string `json:"description"`
}

type Task struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	AssigneeID   int64   `json:"assignee_id"`
	MilestoneID  int64   `json:"milestone_id"`
	Priority     string  `json:"priority"`
	HoursEst     float64 `json:"hours_est"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
	CompletedAt  *string `json:"completed_at"`
	AssigneeName string  `json:"assignee_name,omitempty"`
	MilestoneName string `json:"milestone_name,omitempty"`
}

type MilestoneProgress struct {
	MilestoneID   int64  `json:"milestone_id"`
	MilestoneName string `json:"milestone_name"`
	Completed     int    `json:"completed"`
	Total         int    `json:"total"`
	Message       string `json:"message,omitempty"`
}

type MemberWeeklyRank struct {
	MemberID   int64  `json:"member_id"`
	Nickname   string `json:"nickname"`
	Role       string `json:"role"`
	Completed  int    `json:"completed"`
}

var db *sql.DB

func InitDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		role TEXT NOT NULL CHECK(role IN ('程序','美术','音效','策划','测试'))
	);
	CREATE TABLE IF NOT EXISTS milestones (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		target_date TEXT NOT NULL,
		description TEXT DEFAULT ''
	);
	CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		assignee_id INTEGER NOT NULL REFERENCES members(id),
		milestone_id INTEGER NOT NULL REFERENCES milestones(id),
		priority TEXT NOT NULL CHECK(priority IN ('P0','P1','P2','P3')),
		hours_est REAL NOT NULL DEFAULT 0,
		status TEXT NOT NULL CHECK(status IN ('待办','进行中','已完成','已搁置')) DEFAULT '待办',
		created_at TEXT NOT NULL,
		completed_at TEXT
	);`

	_, err = db.Exec(schema)
	return err
}

func CreateMember(nickname, role string) (*Member, error) {
	res, err := db.Exec("INSERT INTO members (nickname, role) VALUES (?, ?)", nickname, role)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Member{ID: id, Nickname: nickname, Role: role}, nil
}

func ListMembers() ([]Member, error) {
	rows, err := db.Query("SELECT id, nickname, role FROM members ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.Nickname, &m.Role); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}

func UpdateMember(id int64, nickname, role string) (*Member, error) {
	_, err := db.Exec("UPDATE members SET nickname=?, role=? WHERE id=?", nickname, role, id)
	if err != nil {
		return nil, err
	}
	return &Member{ID: id, Nickname: nickname, Role: role}, nil
}

func DeleteMember(id int64) error {
	_, err := db.Exec("DELETE FROM members WHERE id=?", id)
	return err
}

func CreateMilestone(name, targetDate, description string) (*Milestone, error) {
	res, err := db.Exec("INSERT INTO milestones (name, target_date, description) VALUES (?, ?, ?)", name, targetDate, description)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Milestone{ID: id, Name: name, TargetDate: targetDate, Description: description}, nil
}

func ListMilestones() ([]Milestone, error) {
	rows, err := db.Query("SELECT id, name, target_date, description FROM milestones ORDER BY target_date")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var milestones []Milestone
	for rows.Next() {
		var ms Milestone
		if err := rows.Scan(&ms.ID, &ms.Name, &ms.TargetDate, &ms.Description); err != nil {
			return nil, err
		}
		milestones = append(milestones, ms)
	}
	return milestones, nil
}

func UpdateMilestone(id int64, name, targetDate, description string) (*Milestone, error) {
	_, err := db.Exec("UPDATE milestones SET name=?, target_date=?, description=? WHERE id=?", name, targetDate, description, id)
	if err != nil {
		return nil, err
	}
	return &Milestone{ID: id, Name: name, TargetDate: targetDate, Description: description}, nil
}

func DeleteMilestone(id int64) error {
	_, err := db.Exec("DELETE FROM milestones WHERE id=?", id)
	return err
}

func CreateTask(title string, assigneeID, milestoneID int64, priority string, hoursEst float64) (*Task, error) {
	now := time.Now().Format("2006-01-02T15:04:05Z07:00")
	res, err := db.Exec(
		"INSERT INTO tasks (title, assignee_id, milestone_id, priority, hours_est, status, created_at) VALUES (?, ?, ?, ?, ?, '待办', ?)",
		title, assigneeID, milestoneID, priority, hoursEst, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Task{
		ID: id, Title: title, AssigneeID: assigneeID, MilestoneID: milestoneID,
		Priority: priority, HoursEst: hoursEst, Status: "待办", CreatedAt: now,
	}, nil
}

func ListTasks(milestoneID int64) ([]Task, error) {
	query := `SELECT t.id, t.title, t.assignee_id, t.milestone_id, t.priority, t.hours_est, t.status, t.created_at, t.completed_at,
		m.nickname, ms.name
		FROM tasks t
		JOIN members m ON t.assignee_id = m.id
		JOIN milestones ms ON t.milestone_id = ms.id`
	var rows *sql.Rows
	var err error
	if milestoneID > 0 {
		query += " WHERE t.milestone_id = ? ORDER BY t.priority, t.id"
		rows, err = db.Query(query, milestoneID)
	} else {
		query += " ORDER BY t.priority, t.id"
		rows, err = db.Query(query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.AssigneeID, &t.MilestoneID, &t.Priority, &t.HoursEst, &t.Status, &t.CreatedAt, &t.CompletedAt, &t.AssigneeName, &t.MilestoneName); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func UpdateTask(id int64, title string, assigneeID, milestoneID int64, priority string, hoursEst float64, status string) (*Task, error) {
	var completedAt *string
	if status == "已完成" {
		now := time.Now().Format("2006-01-02T15:04:05Z07:00")
		completedAt = &now
	} else {
		completedAt = nil
	}
	_, err := db.Exec(
		"UPDATE tasks SET title=?, assignee_id=?, milestone_id=?, priority=?, hours_est=?, status=?, completed_at=? WHERE id=?",
		title, assigneeID, milestoneID, priority, hoursEst, status, completedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &Task{
		ID: id, Title: title, AssigneeID: assigneeID, MilestoneID: milestoneID,
		Priority: priority, HoursEst: hoursEst, Status: status, CompletedAt: completedAt,
	}, nil
}

func DeleteTask(id int64) error {
	_, err := db.Exec("DELETE FROM tasks WHERE id=?", id)
	return err
}

func GetMilestoneProgress() ([]MilestoneProgress, error) {
	query := `SELECT ms.id, ms.name,
		COUNT(CASE WHEN t.status = '已完成' THEN 1 END),
		COUNT(t.id)
		FROM milestones ms
		LEFT JOIN tasks t ON t.milestone_id = ms.id
		GROUP BY ms.id
		ORDER BY ms.target_date`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []MilestoneProgress
	for rows.Next() {
		var mp MilestoneProgress
		if err := rows.Scan(&mp.MilestoneID, &mp.MilestoneName, &mp.Completed, &mp.Total); err != nil {
			return nil, err
		}
		result = append(result, mp)
	}
	return result, nil
}

func GetMemberWeeklyRank() ([]MemberWeeklyRank, error) {
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := now.AddDate(0, 0, -(weekday - 1)).Format("2006-01-02")

	query := `SELECT m.id, m.nickname, m.role, COUNT(t.id) as cnt
		FROM members m
		LEFT JOIN tasks t ON t.assignee_id = m.id AND t.status = '已完成' AND t.completed_at >= ?
		GROUP BY m.id
		ORDER BY cnt DESC`
	rows, err := db.Query(query, monday)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []MemberWeeklyRank
	for rows.Next() {
		var r MemberWeeklyRank
		if err := rows.Scan(&r.MemberID, &r.Nickname, &r.Role, &r.Completed); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, nil
}
