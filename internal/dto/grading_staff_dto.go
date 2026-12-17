package dto

// ---------- Посещаемость ----------

type AttendanceMark struct {
	StudentID int64  `json:"studentId"`
	Status    string `json:"status"` // present | absent_excused | absent
	Reason    string `json:"reason"`
	Comment   string `json:"comment"`
}

type AttendanceRequest struct {
	Items []AttendanceMark `json:"items"`
}

type AttendanceItem struct {
	StudentID   int64   `json:"studentId"`
	StudentName string  `json:"studentName"`
	Status      string  `json:"status"`
	Reason      *string `json:"reason"`
	Comment     *string `json:"comment"`
	MarkedAt    *string `json:"markedAt"`
}

type AttendanceListResponse struct {
	LessonID int64            `json:"lessonId"`
	Kind     string           `json:"kind"`
	Items    []AttendanceItem `json:"items"`
}

// ---------- Результаты обучения ----------

type ResultListQuery struct {
	StudentID int64
	Kind      string // theory | practice
	From, To  string
	Page      int
	PageSize  int
}

type ResultRequest struct {
	StudentID int64  `json:"studentId"`
	Kind      string `json:"kind"` // theory | practice
	LessonID  int64  `json:"lessonId"`
	Date      string `json:"date"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	Outcome   string `json:"outcome"` // passed | failed | pending
	Grade     string `json:"grade"`
	Comment   string `json:"comment"`
}

type ResultResponse struct {
	ID          int64   `json:"id"`
	StudentID   int64   `json:"studentId"`
	StudentName string  `json:"studentName"`
	Kind        string  `json:"kind"`
	LessonID    *int64  `json:"lessonId"`
	Date        string  `json:"date"`
	Title       string  `json:"title"`
	Subtitle    *string `json:"subtitle"`
	Outcome     string  `json:"outcome"`
	Grade       *string `json:"grade"`
	Comment     *string `json:"comment"`
	RecordedAt  *string `json:"recordedAt"`
}

type ResultListResponse struct {
	Items    []ResultResponse `json:"items"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

// ---------- Экзамены ----------

type ExamListQuery struct {
	GroupID  int64
	Kind     string
	Status   string
	From, To string
	Page     int
	PageSize int
}

type ExamRequest struct {
	GroupID         int64  `json:"groupId"`
	Kind            string `json:"kind"` // internal_theory | internal_practical | gai
	Title           string `json:"title"`
	ShortTitle      string `json:"shortTitle"`
	Summary         string `json:"summary"`
	Description     string `json:"description"`
	Stage           string `json:"stage"`
	Session         string `json:"session"`
	Date            string `json:"date"`
	StartTime       string `json:"startTime"`
	Location        string `json:"location"`
	LocationNote    string `json:"locationNote"`
	QuestionsCount  *int   `json:"questionsCount"`
	MaxErrors       *int   `json:"maxErrors"`
	ArrivalMinutes  int    `json:"arrivalMinutes"`
	CommissionChair string `json:"commissionChair"`
	Notice          string `json:"notice"`
	Status          string `json:"status"` // planned | done | cancelled
}

type StaffExamResponse struct {
	ID              int64   `json:"id"`
	GroupID         int64   `json:"groupId"`
	GroupName       string  `json:"groupName"`
	StudentsCount   int     `json:"studentsCount"`
	Kind            string  `json:"kind"`
	Title           string  `json:"title"`
	ShortTitle      string  `json:"shortTitle"`
	Summary         *string `json:"summary"`
	Description     *string `json:"description"`
	Stage           *string `json:"stage"`
	Session         *string `json:"session"`
	Date            string  `json:"date"`
	StartTime       string  `json:"startTime"`
	Location        *string `json:"location"`
	LocationNote    *string `json:"locationNote"`
	QuestionsCount  *int    `json:"questionsCount"`
	MaxErrors       *int    `json:"maxErrors"`
	ArrivalMinutes  int     `json:"arrivalMinutes"`
	CommissionChair *string `json:"commissionChair"`
	Notice          *string `json:"notice"`
	Status          string  `json:"status"`
	ResultsCount    int     `json:"resultsCount"`
}

type ExamDetailResponse struct {
	Exam    StaffExamResponse    `json:"exam"`
	Results []ExamResultResponse `json:"results"`
}

type ExamListResponse struct {
	Items    []StaffExamResponse `json:"items"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}

// ---------- Результаты экзаменов и пересдачи ----------

type ExamResultRequest struct {
	StudentID int64  `json:"studentId"`
	Outcome   string `json:"outcome"` // passed | failed
	Score     string `json:"score"`
	Comment   string `json:"comment"`
}

type ExamResultResponse struct {
	ID          int64   `json:"id"`
	ExamID      int64   `json:"examId"`
	StudentID   int64   `json:"studentId"`
	StudentName string  `json:"studentName"`
	AttemptNo   int     `json:"attemptNo"`
	Outcome     string  `json:"outcome"`
	Score       *string `json:"score"`
	Comment     *string `json:"comment"`
	RecordedAt  *string `json:"recordedAt"`
}

type ExamResultListResponse struct {
	ExamID int64                `json:"examId"`
	Items  []ExamResultResponse `json:"items"`
}
