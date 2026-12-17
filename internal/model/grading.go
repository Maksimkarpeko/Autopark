package model

// Attendance — одна отметка посещаемости; ровно одно из полей занятия заполнено.
type Attendance struct {
	StudentID        int64
	TheoryLessonID   *int64
	PracticeLessonID *int64
	Status           string // present | absent_excused | absent
	Reason           *string
	Comment          *string
	MarkedBy         *int64
}

type AttendanceRow struct {
	ID           int64
	StudentID    int64
	StudentLast  string
	StudentFirst string
	Status       string
	Reason       *string
	Comment      *string
	MarkedBy     *int64
	MarkedAt     string
}

// TrainingResult — результат обучения, который вносит преподаватель или инструктор.
type TrainingResult struct {
	ID               int64
	StudentID        int64
	Kind             string // theory | practice
	TheoryLessonID   *int64
	PracticeLessonID *int64
	Date             string
	Title            string
	Subtitle         *string
	Outcome          string // passed | failed | pending
	Grade            *string
	Comment          *string
	RecordedBy       *int64
}

type TrainingResultFull struct {
	TrainingResult
	StudentName string
	RecordedAt  string
}

// Exam — экзамен, который организует администратор.
type Exam struct {
	ID              int64
	GroupID         int64
	Kind            string // internal_theory | internal_practical | gai
	Title           string
	ShortTitle      string
	Summary         *string
	Description     *string
	Stage           *string
	Session         *string
	Date            string
	StartTime       string
	Location        *string
	LocationNote    *string
	QuestionsCount  *int
	MaxErrors       *int
	ArrivalMinutes  int
	CommissionChair *string
	Notice          *string
	Status          string // planned | done | cancelled
}

type ExamFull struct {
	Exam
	GroupName     string
	StudentsCount int
	ResultsCount  int
}

// ExamResult — одна попытка сдачи экзамена; attempt_no растёт при пересдачах.
type ExamResult struct {
	ID         int64
	ExamID     int64
	StudentID  int64
	AttemptNo  int
	Outcome    string // passed | failed
	Score      *string
	Comment    *string
	RecordedBy *int64
}

type ExamResultRow struct {
	ExamResult
	StudentName string
	RecordedAt  string
}
