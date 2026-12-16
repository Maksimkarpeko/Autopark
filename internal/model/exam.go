package model

// ExamRow — экзамен группы + последняя попытка конкретного учащегося (если она есть).
type ExamRow struct {
	ID              int64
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

	// последняя попытка этого ученика; nil — результата ещё нет
	Attempt       *int
	Outcome       *string // passed | failed
	Score         *string
	ResultComment *string
	RecordedAt    *string
}

type TrainingResultRow struct {
	Kind       string // theory | practice
	Date       string
	Title      string
	Subtitle   *string
	Outcome    string // passed | failed | pending
	Grade      *string
	Comment    *string
	RecordedAt string
}
