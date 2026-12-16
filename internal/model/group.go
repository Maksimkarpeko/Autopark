package model

type Group struct {
	ID                int64
	Name              string
	Branch            *string
	Category          string
	StudyForm         string // day | evening | weekend
	Status            string // studying | exam_prep | finished
	StartDate         string
	PlannedEndDate    *string
	TheoryHoursTotal  int
	DrivingHoursTotal int
	TeacherID         *int64
	SiteID            *int64
}

type TrainingSite struct {
	ID      int64
	Name    string
	Address *string
}

type GroupRow struct {
	Group
	TeacherLast     *string
	TeacherFirst    *string
	TeacherMiddle   *string
	SiteName        *string
	StudentsCount   int
	TheoryHoursDone int      // проведённые часы теории группы
	AvgAttendance   *float64 // средняя посещаемость теории, %; nil — отметок ещё нет
}
