package dto

type ExamResponse struct {
	ID              int64   `json:"id"`
	Kind            string  `json:"kind"` // internal_theory | internal_practical | gai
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
	Status          string  `json:"status"`    // planned | done | cancelled
	Admission       string  `json:"admission"` // scheduled | awaiting_admission | admitted | passed | failed | cancelled
	Attempt         *int    `json:"attempt"`
	Score           *string `json:"score"`
	ResultComment   *string `json:"resultComment"`
}

// GET /students/me/exams/next
type NextExamResponse struct {
	Exam *ExamResponse `json:"exam"` // null — ближайших экзаменов нет
}

// GET /students/me/exams
type ExamsResponse struct {
	AdmissionConfirmed bool           `json:"admissionConfirmed"`
	Items              []ExamResponse `json:"items"`
}

// GET /students/me/results
type ResultItem struct {
	Date     string  `json:"date"`
	Kind     string  `json:"kind"` // theory | practice | exam
	Title    string  `json:"title"`
	Subtitle *string `json:"subtitle"`
	Outcome  string  `json:"outcome"` // passed | failed | pending
	Grade    *string `json:"grade"`
	Comment  *string `json:"comment"`
}

type ResultsSummary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Pending int `json:"pending"`
}

type ResultsResponse struct {
	Type      string         `json:"type"`
	Summary   ResultsSummary `json:"summary"`
	UpdatedAt *string        `json:"updatedAt"`
	Items     []ResultItem   `json:"items"`
}
