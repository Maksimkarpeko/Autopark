package dto

// LessonRequest — одна форма и для лекции, и для вождения: лишние поля игнорируются.
type LessonRequest struct {
	// теория
	GroupID   *int64 `json:"groupId"`
	TeacherID *int64 `json:"teacherId"` // только администратор; по умолчанию преподаватель группы
	// практика
	StudentID    *int64 `json:"studentId"`
	InstructorID *int64 `json:"instructorId"` // только администратор; по умолчанию инструктор учащегося
	VehicleID    *int64 `json:"vehicleId"`    // по умолчанию автомобиль учащегося
	SiteID       *int64 `json:"siteId"`       // по умолчанию площадка группы
	// общее
	Topic       string `json:"topic"`
	Description string `json:"description"`
	Date        string `json:"date"`      // ГГГГ-ММ-ДД
	StartTime   string `json:"startTime"` // ЧЧ:ММ
	EndTime     string `json:"endTime"`
	Location    string `json:"location"` // теория: аудитория; практика: сектор площадки
	Address     string `json:"address"`  // теория: корпус
	Format      string `json:"format"`   // теория: «Очный лекторий»
}

type RescheduleRequest struct {
	Date      string `json:"date"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
}

type LessonListQuery struct {
	Kind      string
	From, To  string
	Status    string
	GroupID   int64
	PersonID  int64 // для администратора: фильтр по преподавателю или инструктору
	StudentID int64
}

type GroupBrief struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	StudentsCount int    `json:"studentsCount"`
}

type AttendanceCounts struct {
	Present int `json:"present"`
	Absent  int `json:"absent"`
	Excused int `json:"excused"`
	Marked  int `json:"marked"` // всего отметок
}

type StaffLessonResponse struct {
	ID              int64            `json:"id"`
	Kind            string           `json:"kind"` // theory | practice
	Date            string           `json:"date"`
	StartTime       string           `json:"startTime"`
	EndTime         string           `json:"endTime"`
	DurationMinutes int              `json:"durationMinutes"`
	Hours           int              `json:"hours"` // академические часы
	Topic           string           `json:"topic"`
	Description     *string          `json:"description"`
	Status          string           `json:"status"` // planned | done | cancelled
	Format          *string          `json:"format"`
	Place           LessonPlace      `json:"place"`
	Group           *GroupBrief      `json:"group"`
	Staff           *RefResponse     `json:"staff"`   // преподаватель или инструктор
	Student         *RefResponse     `json:"student"` // только практика
	Vehicle         *VehicleRef      `json:"vehicle"`
	Site            *RefResponse     `json:"site"`
	Attendance      AttendanceCounts `json:"attendance"`
	JournalFilled   bool             `json:"journalFilled"`
}

type LessonListResponse struct {
	From  string                `json:"from"`
	To    string                `json:"to"`
	Total int                   `json:"total"`
	Items []StaffLessonResponse `json:"items"`
}

// «Нагрузка по трудовому договору»
type WorkloadResponse struct {
	From           string `json:"from"`
	To             string `json:"to"`
	Lessons        int    `json:"lessons"` // без отменённых
	PlannedHours   int    `json:"plannedHours"`
	DoneHours      int    `json:"doneHours"`
	PlannedMinutes int    `json:"plannedMinutes"`
	DoneMinutes    int    `json:"doneMinutes"`
	NormHours      int    `json:"normHours"`
	LoadPercent    int    `json:"loadPercent"` // может быть больше 100 — перегрузка
}
