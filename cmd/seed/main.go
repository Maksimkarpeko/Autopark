package main

import (
	"log"
	"time"

	"autoschool/internal/config"
	"autoschool/internal/database"
	"autoschool/migrations"
	"autoschool/pkg/hash"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("база: %v", err)
	}
	defer db.Close()
	if err := database.Migrate(db, migrations.FS); err != nil {
		log.Fatalf("миграции: %v", err)
	}

	const studentEmail = "a.smirnov2004@example.com"

	var exists int
	if err := db.QueryRow(`SELECT COUNT(1) FROM users WHERE email = ?`, studentEmail).Scan(&exists); err != nil {
		log.Fatal(err)
	}
	// Справочники и уведомления безопасны для повторного запуска: на уже
	// загруженной базе они просто не дублируются, в отличие от основного сида.
	for _, m := range []struct {
		name, unit, note string
		stock, minStock  float64
	}{
		{"Масло моторное 5W-30", "л", "Для учебных автомобилей", 24, 6},
		{"Фильтр масляный", "шт", "", 12, 3},
		{"Тормозная жидкость DOT-4", "л", "", 8, 2},
		{"Щётки стеклоочистителя", "шт", "", 16, 4},
	} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO materials (name, unit, note, stock, min_stock)
			VALUES (?, ?, ?, ?, ?)`, m.name, m.unit, m.note, m.stock, m.minStock); err != nil {
			log.Fatal(err)
		}
	}
	for role, text := range map[string]string{
		"admin":      "Проверьте журнал действий за сегодня",
		"teacher":    "Не забудьте отметить посещаемость и итоги экзамена",
		"instructor": "Внесите результаты вождения и расход материалов",
		"mechanic":   "Проверьте остатки материалов и доступность автомобилей",
		"student":    "Ближайшее занятие и результаты экзамена доступны в расписании",
	} {
		if _, err := db.Exec(`INSERT INTO notifications (role, title, body, kind)
			SELECT ?, 'Напоминание', ?, 'info'
			WHERE NOT EXISTS (SELECT 1 FROM notifications WHERE role = ? AND title = 'Напоминание')`,
			role, text, role); err != nil {
			log.Fatal(err)
		}
	}

	if exists > 0 {
		log.Println("демо-данные уже загружены — пропускаю")
		return
	}

	studentPass, err := hash.Password("12345678")
	if err != nil {
		log.Fatal(err)
	}
	adminPass, err := hash.Password("admin12345")
	if err != nil {
		log.Fatal(err)
	}
	staffPass, err := hash.Password("staff12345")
	if err != nil {
		log.Fatal(err)
	}

	// Даты считаем от сегодняшнего дня: d(-3) — три месяца назад, d(8) — через 8 месяцев.
	d := func(months int) string {
		return time.Now().AddDate(0, months, 0).Format("2006-01-02")
	}

	// Всё в одной транзакции: загрузится целиком или не загрузится вообще.
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback()

	insert := func(query string, args ...any) int64 {
		res, err := tx.Exec(query, args...)
		if err != nil {
			log.Fatalf("сид: %v\nзапрос: %s", err, query)
		}
		id, _ := res.LastInsertId()
		return id
	}

	teacherID := insert(`INSERT INTO employees
		(last_name, first_name, middle_name, position, classroom, experience_years)
		VALUES ('Смирнова', 'Елена', 'Викторовна', 'teacher', '204', 9)`)

	instructorID := insert(`INSERT INTO employees
		(last_name, first_name, middle_name, position, experience_years)
		VALUES ('Ковалёв', 'Сергей', 'Николаевич', 'instructor', 12)`)

	siteID := insert(`INSERT INTO training_sites (name, address)
		VALUES ('Автодром «Северный»', 'г. Гомель, ул. Речицкий просп. 11')`)

	vehicleID := insert(`INSERT INTO vehicles
		(employee_id, brand, model, plate, year, transmission, category, note)
		VALUES (?, 'Hyundai', 'Solaris', 'о 742 вв 777', 2020, 'manual', 'B',
		        'Механическая трансмиссия, доп. педали сертифицированы')`, instructorID)

	groupID := insert(`INSERT INTO groups
		(name, branch, category, study_form, start_date, planned_end_date,
		 theory_hours_total, driving_hours_total, teacher_id, site_id)
		VALUES ('24-В', 'Сокол', 'B', 'evening', ?, ?, 134, 56, ?, ?)`,
		d(-3), d(1), teacherID, siteID)

	studentID := insert(`INSERT INTO students
		(group_id, instructor_id, vehicle_id, last_name, first_name, middle_name,
		 birth_date, phone, email, address, status)
		VALUES (?, ?, ?, 'Смирнов', 'Алексей', 'Владимирович',
		        '2004-05-14', '+375 (29) 482-19-05', ?, 'г. Гомель, ул. Федюнинского, д. 9',
		        'studying')`,
		groupID, instructorID, vehicleID, studentEmail)

	insert(`INSERT INTO users (email, password_hash, role, student_id) VALUES (?, ?, 'student', ?)`,
		studentEmail, studentPass, studentID)

	adminEmpID := insert(`INSERT INTO employees (last_name, first_name, middle_name, position, phone)
		VALUES ('Орлова', 'Марина', 'Сергеевна', 'admin', '+375 (29) 100-20-30')`)
	hrEmpID := insert(`INSERT INTO employees (last_name, first_name, middle_name, position)
		VALUES ('Новикова', 'Ирина', 'Павловна', 'hr')`)

	insert(`INSERT INTO users (email, password_hash, role, employee_id) VALUES ('admin@example.com', ?, 'admin', ?)`,
		adminPass, adminEmpID)
	insert(`INSERT INTO users (email, password_hash, role, employee_id) VALUES ('hr@example.com', ?, 'hr', ?)`,
		staffPass, hrEmpID)
	insert(`INSERT INTO users (email, password_hash, role, employee_id) VALUES ('teacher@example.com', ?, 'teacher', ?)`,
		staffPass, teacherID)
	insert(`INSERT INTO users (email, password_hash, role, employee_id) VALUES ('instructor@example.com', ?, 'instructor', ?)`,
		staffPass, instructorID)
	// ---------- Механик, второй автомобиль, ТО, вторая площадка ----------
	mechEmpID := insert(`INSERT INTO employees (last_name, first_name, middle_name, position)
		VALUES ('Петренко', 'Виктор', 'Иванович', 'mechanic')`)
	insert(`INSERT INTO users (email, password_hash, role, employee_id) VALUES ('mechanic@example.com', ?, 'mechanic', ?)`,
		staffPass, mechEmpID)

	insert(`INSERT INTO vehicle_maintenance (vehicle_id, kind, performed_at, next_due_at, mileage, note, employee_id)
		VALUES (?, 'ТО-1', ?, ?, 15200, 'Замена масла и фильтров', ?)`, vehicleID, d(-3), d(3), mechEmpID)
	insert(`INSERT INTO vehicles (brand, model, plate, year, transmission, category, status, note)
		VALUES ('Kia', 'Rio', 'а 315 вс 777', 2021, 'auto', 'B', 'maintenance', 'Резервный, автоматическая коробка')`)
	insert(`INSERT INTO training_sites (name, address) VALUES ('Площадка «Южная»', 'г. Гомель, ул. Южная, д. 3')`)
	insert(`INSERT INTO contracts
		(student_id, number, signed_at, price, status, archive_number, pdn_consent_received)
		VALUES (?, 'АШ-842/24', ?, 1800, 'active', '842', 1)`, studentID, d(-3))

	// ---------- Ещё две группы и несколько учащихся ----------
	groupAID := insert(`INSERT INTO groups
		(name, branch, category, study_form, status, start_date, planned_end_date, teacher_id, site_id)
		VALUES ('24-А', 'Сокол', 'B', 'day', 'exam_prep', ?, ?, ?, ?)`, d(-5), d(1), teacherID, siteID)
	groupCID := insert(`INSERT INTO groups
		(name, branch, category, study_form, status, start_date, planned_end_date, teacher_id, site_id)
		VALUES ('24-С', 'Сокол', 'A', 'weekend', 'studying', ?, ?, ?, ?)`, d(-2), d(4), teacherID, siteID)

	extra := []struct {
		last, first, middle, contract string
		group                         int64
	}{
		{"Волков", "Дмитрий", "Андреевич", "АШ-845/24", groupID},
		{"Морозов", "Кирилл", "Сергеевич", "АШ-848/24", groupID},
		{"Соколова", "Анна", "Павловна", "АШ-851/24", groupID},
		{"Лебедев", "Игорь", "Вадимович", "АШ-854/24", groupAID},
	}
	for _, e := range extra {
		sid := insert(`INSERT INTO students (group_id, last_name, first_name, middle_name, status)
			VALUES (?, ?, ?, ?, 'studying')`, e.group, e.last, e.first, e.middle)
		insert(`INSERT INTO contracts (student_id, number, signed_at, price, status)
			VALUES (?, ?, ?, 1800, 'active')`, sid, e.contract, d(-3))
	}

	insert(`INSERT INTO student_documents (student_id, doc_type, number, issued_at, issued_by)
		VALUES (?, 'passport', 'Серия 4518 № 918274', '2022-05-20', 'РВД по г. Гомель')`, studentID)

	insert(`INSERT INTO student_documents (student_id, doc_type, number, issued_at, valid_until)
		VALUES (?, 'medical', 'МС-48192', ?, ?)`, studentID, d(-4), d(8))

	// ---------- Занятия ----------
	day := func(offset int) string {
		return time.Now().AddDate(0, 0, offset).Format("2006-01-02")
	}

	theoryTopics := []string{
		"Основы законодательства в сфере дорожного движения",
		"Дорожные знаки и дорожная разметка",
		"Начало движения, маневрирование",
		"Расположение транспортных средств на проезжей части",
		"Скорость движения",
		"Обгон, опережение, встречный разъезд",
		"Остановка и стоянка",
		"Основы безопасного управления транспортным средством",
	}
	practiceTopics := []string{
		"Начало движения, подъезд к бордюру",
		"Эстакада",
		"Параллельная парковка и заезд в бокс задним ходом",
		"Вождение по городу",
		"Развороты и движение задним ходом",
	}

	addTheoryG := func(group int64, date, topic, start, end, room, status string) int64 {
		return insert(`INSERT INTO theory_lessons
			(group_id, teacher_id, topic, lesson_date, start_time, end_time, hours, location, address, format, status)
			VALUES (?, ?, ?, ?, ?, ?, 2, ?, 'Главный корпус', 'Очный лекторий', ?)`,
			group, teacherID, topic, date, start, end, room, status)
	}
	addTheory := func(date, topic, status string) int64 {
		return addTheoryG(groupID, date, topic, "18:30", "20:00", "Аудитория 204", status)
	}
	addPractice := func(date, topic, status string) int64 {
		return insert(`INSERT INTO practice_lessons
			(student_id, instructor_id, vehicle_id, site_id, topic, lesson_date, start_time, end_time, hours, spot, status)
			VALUES (?, ?, ?, ?, ?, ?, '14:00', '15:30', 2, 'площадка № 2', ?)`,
			studentID, instructorID, vehicleID, siteID, topic, date, status)
	}

	// 47 проведённых лекций; на одной ученик отсутствовал по справке → засчитано 46 × 2 = 92 ч
	for i := 0; i < 47; i++ {
		id := addTheory(day(-85+int(float64(i)*1.6)), theoryTopics[i%len(theoryTopics)], "done")
		if i == 20 {
			insert(`INSERT INTO attendance (student_id, theory_lesson_id, status, absence_reason)
				VALUES (?, ?, 'absent_excused', 'Справка от врача')`, studentID, id)
		} else {
			insert(`INSERT INTO attendance (student_id, theory_lesson_id, status)
				VALUES (?, ?, 'present')`, studentID, id)
		}
	}
	// 19 проведённых занятий по вождению → 19 × 2 = 38 ч
	for i := 0; i < 19; i++ {
		id := addPractice(day(-80+i*4), practiceTopics[i%len(practiceTopics)], "done")
		insert(`INSERT INTO attendance (student_id, practice_lesson_id, status)
			VALUES (?, ?, 'present')`, studentID, id)
	}

	// Предстоящие
	addPractice(day(1), "Параллельная парковка и заезд в бокс задним ходом", "planned")
	addTheory(day(3), "Проезд регулируемых и нерегулируемых перекрёстков", "planned")
	addPractice(day(5), "Вождение по городу", "planned")
	addTheory(day(7), "Обгон, опережение, встречный разъезд", "planned")
	addPractice(day(10), "Экзаменационный маршрут", "planned")
	addTheoryG(groupAID, day(3), "Сигналы регулировщика и светофора", "10:00", "11:30", "Аудитория 102", "planned")
	addTheoryG(groupCID, day(6), "Дорожные знаки особых предписаний", "10:00", "11:30", "Аудитория 102", "planned")

	// ---------- Экзамены и результаты ----------
	insert(`UPDATE students SET admission_confirmed = 1 WHERE id = ?`, studentID)

	notice := "При себе иметь паспорт и индивидуальную книжку учёта вождения."

	insert(`INSERT INTO exams
		(group_id, kind, title, short_title, summary, description, stage, session,
		 exam_date, start_time, location, location_note, questions_count, max_errors,
		 arrival_minutes, commission_chair, notice)
		VALUES (?, 'internal_theory',
		 'Внутренний теоретический экзамен (допуск к ГАИ)',
		 'Внутренний экзамен: Теория ПДД',
		 'Теоретическая часть аттестации автошколы • 20 билетов',
		 'Официальная предэкзаменационная аттестация курсантов категории «В» перед направлением в регистрационно-экзаменационный отдел.',
		 'Этап I: квалификационный контроль', '05-24',
		 ?, '10:00', 'Класс № 1, Центр', 'Центральный филиал', 20, 1,
		 15, 'Дмитриев В. А.', ?)`, groupID, day(8), notice)

	insert(`INSERT INTO exams
		(group_id, kind, title, short_title, summary, description, stage, session,
		 exam_date, start_time, location, location_note, questions_count, max_errors,
		 arrival_minutes, commission_chair, notice)
		VALUES (?, 'internal_practical',
		 'Внутренний практический экзамен: Автодром и Город',
		 'Внутренний практический экзамен: Автодром и Город',
		 'Комплексная оценка навыков управления ТС категории «В»',
		 'Практическая часть внутренней аттестации: упражнения на закрытой площадке и движение по городскому маршруту.',
		 'Этап II: практический контроль', '05-24',
		 ?, '09:00', 'Автодром «Северный»', 'Сектор закрытой площадки + маршрут № 4', NULL, NULL,
		 15, 'Дмитриев В. А.', ?)`, groupID, day(15), notice)

	insert(`INSERT INTO exams
		(group_id, kind, title, short_title, summary, description, stage, session,
		 exam_date, start_time, location, location_note, questions_count, max_errors,
		 arrival_minutes, commission_chair, notice)
		VALUES (?, 'gai',
		 'Государственный экзамен в ГАИ (Теория + Практика)',
		 'Государственный экзамен в ГАИ (Теория + Практика)',
		 'Итоговая государственная аттестация на право управления ТС категории «В»',
		 'Государственный экзамен в регистрационно-экзаменационном подразделении ГАИ.',
		 'Этап III: госаккредитация', '05-24',
		 ?, '08:30', 'ГАИ № 2', 'ул. Твердского, д. 8, стр. 1', NULL, NULL,
		 15, NULL, ?)`, groupID, day(22), notice)

	insert(`INSERT INTO training_results
		(student_id, kind, result_date, title, subtitle, outcome, grade, comment) VALUES
		(?, 'theory',   ?, 'Контрольный тест: «Знаки приоритета и разметка»',
		    'Раздел 3 ПДД • Проверка регламентов дорожных ориентиров',
		    'passed', '20 из 20', 'верных ответов (100% точность)'),
		(?, 'practice', ?, 'Контрольный зачёт: «Упражнения на автодроме»',
		    'Эстакада, параллельная парковка, въезд в бокс задним ходом',
		    'passed', '0 штрафных баллов', 'Все упражнения зафиксированы таймингом'),
		(?, 'theory',   ?, 'Промежуточное тестирование: «Проезд перекрёстков»',
		    'Регулируемые и нерегулируемые перекрёстки неравнозначных дорог',
		    'passed', '19 из 20', 'верных ответов (1 ошибка, норматив выполнен)'),
		(?, 'theory',   ?, 'Тестирование: «Основы безопасности движения»',
		    'Тормозной путь, дистанция, распределение внимания водителя',
		    'passed', '20 из 20', 'верных ответов (без замечаний)')`,
		studentID, day(-3), studentID, day(-8), studentID, day(-15), studentID, day(-28))

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	log.Println("демо-данные загружены")
	log.Println("  учащийся: " + studentEmail + " / 12345678")
	log.Println("  админ:    admin@example.com / admin12345")
	log.Println("  кадры/преподаватель/инструктор: hr@ / teacher@ / instructor@example.com / staff12345")
	log.Println("  механик: mechanic@example.com / staff12345")
}
