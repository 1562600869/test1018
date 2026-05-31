package main

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
)

var validRoles = map[string]bool{"程序": true, "美术": true, "音效": true, "策划": true, "测试": true}
var validPriorities = map[string]bool{"P0": true, "P1": true, "P2": true, "P3": true}
var validStatuses = map[string]bool{"待办": true, "进行中": true, "已完成": true, "已搁置": true}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleMembers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		members, err := ListMembers()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if members == nil {
			members = []Member{}
		}
		writeJSON(w, 200, members)
	case http.MethodPost:
		var m Member
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, 400, "invalid request body")
			return
		}
		if m.Nickname == "" || m.Role == "" {
			writeError(w, 400, "nickname and role are required")
			return
		}
		if !validRoles[m.Role] {
			writeError(w, 400, "role must be one of: 程序/美术/音效/策划/测试")
			return
		}
		created, err := CreateMember(m.Nickname, m.Role)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)
	default:
		writeError(w, 405, "method not allowed")
	}
}

func handleMemberByID(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodPut:
		var m Member
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, 400, "invalid request body")
			return
		}
		if m.Nickname == "" || m.Role == "" {
			writeError(w, 400, "nickname and role are required")
			return
		}
		if !validRoles[m.Role] {
			writeError(w, 400, "role must be one of: 程序/美术/音效/策划/测试")
			return
		}
		updated, err := UpdateMember(id, m.Nickname, m.Role)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, updated)
	case http.MethodDelete:
		if err := DeleteMember(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"status": "deleted"})
	default:
		writeError(w, 405, "method not allowed")
	}
}

func handleMilestones(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		milestones, err := ListMilestones()
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if milestones == nil {
			milestones = []Milestone{}
		}
		writeJSON(w, 200, milestones)
	case http.MethodPost:
		var ms Milestone
		if err := json.NewDecoder(r.Body).Decode(&ms); err != nil {
			writeError(w, 400, "invalid request body")
			return
		}
		if ms.Name == "" || ms.TargetDate == "" {
			writeError(w, 400, "name and target_date are required")
			return
		}
		created, err := CreateMilestone(ms.Name, ms.TargetDate, ms.Description)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)
	default:
		writeError(w, 405, "method not allowed")
	}
}

func handleMilestoneByID(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodPut:
		var ms Milestone
		if err := json.NewDecoder(r.Body).Decode(&ms); err != nil {
			writeError(w, 400, "invalid request body")
			return
		}
		updated, err := UpdateMilestone(id, ms.Name, ms.TargetDate, ms.Description)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, updated)
	case http.MethodDelete:
		if err := DeleteMilestone(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"status": "deleted"})
	default:
		writeError(w, 405, "method not allowed")
	}
}

func handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		var milestoneID int64
		if mid := r.URL.Query().Get("milestone_id"); mid != "" {
			milestoneID, _ = strconv.ParseInt(mid, 10, 64)
		}
		tasks, err := ListTasks(milestoneID)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		if tasks == nil {
			tasks = []Task{}
		}
		writeJSON(w, 200, tasks)
	case http.MethodPost:
		var t Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, 400, "invalid request body")
			return
		}
		if t.Title == "" {
			writeError(w, 400, "title is required")
			return
		}
		if !validPriorities[t.Priority] {
			writeError(w, 400, "priority must be one of: P0/P1/P2/P3")
			return
		}
		if t.HoursEst <= 0 || t.HoursEst != math.Trunc(t.HoursEst) {
			writeError(w, 400, "hours_est must be a positive integer")
			return
		}
		created, err := CreateTask(t.Title, t.AssigneeID, t.MilestoneID, t.Priority, t.HoursEst)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, created)
	default:
		writeError(w, 405, "method not allowed")
	}
}

func handleTaskByID(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodPut:
		var t Task
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, 400, "invalid request body")
			return
		}
		if t.Title == "" {
			writeError(w, 400, "title is required")
			return
		}
		if !validPriorities[t.Priority] {
			writeError(w, 400, "priority must be one of: P0/P1/P2/P3")
			return
		}
		if !validStatuses[t.Status] {
			writeError(w, 400, "status must be one of: 待办/进行中/已完成/已搁置")
			return
		}
		if t.HoursEst <= 0 || t.HoursEst != math.Trunc(t.HoursEst) {
			writeError(w, 400, "hours_est must be a positive integer")
			return
		}
		updated, err := UpdateTask(id, t.Title, t.AssigneeID, t.MilestoneID, t.Priority, t.HoursEst, t.Status)
		if err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, updated)
	case http.MethodDelete:
		if err := DeleteTask(id); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"status": "deleted"})
	default:
		writeError(w, 405, "method not allowed")
	}
}

func handleMilestoneProgress(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	progress, err := GetMilestoneProgress()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if progress == nil {
		progress = []MilestoneProgress{}
	}
	for i := range progress {
		if progress[i].Total == 0 {
			progress[i].Message = "暂无任务"
		}
	}
	writeJSON(w, 200, progress)
}

func handleMemberWeeklyRank(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	rank, err := GetMemberWeeklyRank()
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	if rank == nil {
		rank = []MemberWeeklyRank{}
	}
	writeJSON(w, 200, rank)
}

func extractID(path string) (int64, bool) {
	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")
	if len(parts) == 0 {
		return 0, false
	}
	id, err := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func Router(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api")

	switch {
	case path == "/members" && r.Method == http.MethodGet:
		handleMembers(w, r)
	case path == "/members" && r.Method == http.MethodPost:
		handleMembers(w, r)
	case strings.HasPrefix(path, "/members/"):
		id, ok := extractID(path)
		if !ok {
			writeError(w, 400, "invalid member id")
			return
		}
		handleMemberByID(w, r, id)
	case path == "/milestones" && r.Method == http.MethodGet:
		handleMilestones(w, r)
	case path == "/milestones" && r.Method == http.MethodPost:
		handleMilestones(w, r)
	case strings.HasPrefix(path, "/milestones/"):
		id, ok := extractID(path)
		if !ok {
			writeError(w, 400, "invalid milestone id")
			return
		}
		handleMilestoneByID(w, r, id)
	case path == "/tasks":
		handleTasks(w, r)
	case strings.HasPrefix(path, "/tasks/"):
		id, ok := extractID(path)
		if !ok {
			writeError(w, 400, "invalid task id")
			return
		}
		handleTaskByID(w, r, id)
	case path == "/stats/milestone-progress":
		handleMilestoneProgress(w, r)
	case path == "/stats/member-weekly-rank":
		handleMemberWeeklyRank(w, r)
	default:
		writeError(w, 404, "not found")
	}
}
