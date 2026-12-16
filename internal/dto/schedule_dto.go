package dto

// LessonResponse — одно занятие (карточка в списке и экран «Подробнее»).
type LessonResponse struct {
	ID              int64          `json:"id"`
	Kind            string         `json:"kind"` // theory | practice
	Date            string         `json:"date"` // YYYY-MM-DD
	StartTime       string         `json:"startTime"`
	EndTime         string         `json:"endTime"`
	DurationMinutes int            `json:"durationMinutes"`
	Hours           int            `json:"hours"` // академические часы
	Topic           string         `json:"topic"`
	Description     *string        `json:"description"`
	Status          string         `json:"status"`     // planned | done | cancelled
	Attendance      *string        `json:"attendance"` // present | absent_excused | absent | null
	Staff           *LessonStaff   `json:"staff"`      // преподаватель или инструктор
	Vehicle         *LessonVehicle `json:"vehicle"`    // только для практики
	Place           LessonPlace    `json:"place"`
}

type LessonStaff struct {
	Name      string `json:"name"`      // «Егорова Елена Викторовна»
	ShortName string `json:"shortName"` // «Егорова Е. В.»
}

type LessonVehicle struct {
	Model string `json:"model"`
	Plate string `json:"plate"`
}

type LessonPlace struct {
	Name    *string `json:"name"`
	Address *string `json:"address"`
}

// GET /students/me/schedule
type ScheduleResponse struct {
	Tab  string        `json:"tab"`
	Type string        `json:"type"`
	Days []ScheduleDay `json:"days"`
}

type ScheduleDay struct {
	Date    string           `json:"date"`
	Lessons []LessonResponse `json:"lessons"`
}

// GET /students/me/schedule/summary — четыре карточки сверху
type ScheduleSummary struct {
	Conducted  ConductedStat   `json:"conducted"`
	Course     CourseProgress  `json:"course"`
	Attended   AttendedStat    `json:"attended"`
	Missed     MissedStat      `json:"missed"`
	NextLesson *LessonResponse `json:"nextLesson"`
}

type ConductedStat struct {
	Lessons  int `json:"lessons"`
	Theory   int `json:"theory"`
	Practice int `json:"practice"`
}

type CourseProgress struct {
	HoursDone  int `json:"hoursDone"`
	HoursTotal int `json:"hoursTotal"`
	Percent    int `json:"percent"`
}

type AttendedStat struct {
	Lessons int     `json:"lessons"`
	Percent float64 `json:"percent"`
}

type MissedStat struct {
	Lessons     int     `json:"lessons"`
	LastExcused *bool   `json:"lastExcused"`
	LastReason  *string `json:"lastReason"`
}
