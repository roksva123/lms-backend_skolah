package repository

import (
	"lms-backend/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ─── Class Repository ─────────────────────────────────────────────────────────

type ClassRepository interface {
	Create(class *model.Class) error
	FindByID(id uuid.UUID) (*model.Class, error)
	FindAll(page, limit int) ([]model.Class, int64, error)
	Update(class *model.Class) error
	Delete(id uuid.UUID) error
	AddStudent(classID, studentID uuid.UUID) error
	RemoveStudent(classID, studentID uuid.UUID) error
	FindStudents(classID uuid.UUID) ([]model.User, error)
	AddTeacher(classID, teacherID uuid.UUID) error
	RemoveTeacher(classID, teacherID uuid.UUID) error
	FindTeachers(classID uuid.UUID) ([]model.User, error)
}

type classRepository struct{ db *gorm.DB }

func NewClassRepository(db *gorm.DB) ClassRepository { return &classRepository{db} }

func (r *classRepository) Create(c *model.Class) error { return r.db.Create(c).Error }
func (r *classRepository) FindByID(id uuid.UUID) (*model.Class, error) {
	var c model.Class
	err := r.db.Preload("AcademicYear").First(&c, "id = ?", id).Error
	return &c, err
}
func (r *classRepository) FindAll(page, limit int) ([]model.Class, int64, error) {
	var classes []model.Class
	var total int64
	r.db.Model(&model.Class{}).Count(&total)
	err := r.db.Preload("AcademicYear").Offset((page - 1) * limit).Limit(limit).Find(&classes).Error
	return classes, total, err
}
func (r *classRepository) Update(c *model.Class) error { return r.db.Save(c).Error }
func (r *classRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Class{}, "id = ?", id).Error
}
func (r *classRepository) AddStudent(classID, studentID uuid.UUID) error {
	return r.db.Exec("INSERT INTO class_students (class_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING", classID, studentID).Error
}
func (r *classRepository) RemoveStudent(classID, studentID uuid.UUID) error {
	return r.db.Exec("DELETE FROM class_students WHERE class_id = ? AND user_id = ?", classID, studentID).Error
}
func (r *classRepository) FindStudents(classID uuid.UUID) ([]model.User, error) {
	var users []model.User
	err := r.db.Joins("JOIN class_students cs ON cs.user_id = users.id").Where("cs.class_id = ?", classID).Find(&users).Error
	return users, err
}
func (r *classRepository) AddTeacher(classID, teacherID uuid.UUID) error {
	return r.db.Exec("INSERT INTO class_teachers (class_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING", classID, teacherID).Error
}
func (r *classRepository) RemoveTeacher(classID, teacherID uuid.UUID) error {
	return r.db.Exec("DELETE FROM class_teachers WHERE class_id = ? AND user_id = ?", classID, teacherID).Error
}
func (r *classRepository) FindTeachers(classID uuid.UUID) ([]model.User, error) {
	var users []model.User
	err := r.db.Joins("JOIN class_teachers ct ON ct.user_id = users.id").Where("ct.class_id = ?", classID).Find(&users).Error
	return users, err
}

// ─── Subject Repository ───────────────────────────────────────────────────────

type SubjectRepository interface {
	Create(s *model.Subject) error
	FindByID(id uuid.UUID) (*model.Subject, error)
	FindAll(page, limit int) ([]model.Subject, int64, error)
	Update(s *model.Subject) error
	Delete(id uuid.UUID) error
}

type subjectRepository struct{ db *gorm.DB }

func NewSubjectRepository(db *gorm.DB) SubjectRepository { return &subjectRepository{db} }

func (r *subjectRepository) Create(s *model.Subject) error { return r.db.Create(s).Error }
func (r *subjectRepository) FindByID(id uuid.UUID) (*model.Subject, error) {
	var s model.Subject
	err := r.db.First(&s, "id = ?", id).Error
	return &s, err
}
func (r *subjectRepository) FindAll(page, limit int) ([]model.Subject, int64, error) {
	var subjects []model.Subject
	var total int64
	r.db.Model(&model.Subject{}).Count(&total)
	err := r.db.Offset((page - 1) * limit).Limit(limit).Find(&subjects).Error
	return subjects, total, err
}
func (r *subjectRepository) Update(s *model.Subject) error { return r.db.Save(s).Error }
func (r *subjectRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Subject{}, "id = ?", id).Error
}

// ─── Course Repository ────────────────────────────────────────────────────────

type CourseRepository interface {
	Create(c *model.Course) error
	FindByID(id uuid.UUID) (*model.Course, error)
	FindAll(search string, page, limit int) ([]model.Course, int64, error)
	FindByTeacher(teacherID uuid.UUID, page, limit int) ([]model.Course, int64, error)
	Update(c *model.Course) error
	Delete(id uuid.UUID) error
	Enroll(courseID, studentID uuid.UUID) error
	Unenroll(courseID, studentID uuid.UUID) error
	FindStudents(courseID uuid.UUID) ([]model.User, error)
	IsEnrolled(courseID, studentID uuid.UUID) bool
}

type courseRepository struct{ db *gorm.DB }

func NewCourseRepository(db *gorm.DB) CourseRepository { return &courseRepository{db} }

func (r *courseRepository) Create(c *model.Course) error { return r.db.Create(c).Error }
func (r *courseRepository) FindByID(id uuid.UUID) (*model.Course, error) {
	var c model.Course
	err := r.db.Preload("Subject").Preload("Teacher").Preload("Class").First(&c, "id = ?", id).Error
	return &c, err
}
func (r *courseRepository) FindAll(search string, page, limit int) ([]model.Course, int64, error) {
	var courses []model.Course
	var total int64
	q := r.db.Model(&model.Course{})
	if search != "" {
		q = q.Where("title ILIKE ?", "%"+search+"%")
	}
	q.Count(&total)
	err := q.Preload("Subject").Preload("Teacher").Offset((page - 1) * limit).Limit(limit).Find(&courses).Error
	return courses, total, err
}
func (r *courseRepository) FindByTeacher(teacherID uuid.UUID, page, limit int) ([]model.Course, int64, error) {
	var courses []model.Course
	var total int64
	r.db.Model(&model.Course{}).Where("teacher_id = ?", teacherID).Count(&total)
	err := r.db.Where("teacher_id = ?", teacherID).Offset((page - 1) * limit).Limit(limit).Find(&courses).Error
	return courses, total, err
}
func (r *courseRepository) Update(c *model.Course) error { return r.db.Save(c).Error }
func (r *courseRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Course{}, "id = ?", id).Error
}
func (r *courseRepository) Enroll(courseID, studentID uuid.UUID) error {
	return r.db.Exec("INSERT INTO course_enrollments (course_id, user_id, enrolled_at) VALUES (?, ?, ?) ON CONFLICT DO NOTHING", courseID, studentID, time.Now()).Error
}
func (r *courseRepository) Unenroll(courseID, studentID uuid.UUID) error {
	return r.db.Exec("DELETE FROM course_enrollments WHERE course_id = ? AND user_id = ?", courseID, studentID).Error
}
func (r *courseRepository) FindStudents(courseID uuid.UUID) ([]model.User, error) {
	var users []model.User
	err := r.db.Joins("JOIN course_enrollments ce ON ce.user_id = users.id").Where("ce.course_id = ?", courseID).Find(&users).Error
	return users, err
}
func (r *courseRepository) IsEnrolled(courseID, studentID uuid.UUID) bool {
	var count int64
	r.db.Raw("SELECT COUNT(*) FROM course_enrollments WHERE course_id = ? AND user_id = ?", courseID, studentID).Scan(&count)
	return count > 0
}

// ─── Module Repository ────────────────────────────────────────────────────────

type ModuleRepository interface {
	Create(m *model.Module) error
	FindByID(id uuid.UUID) (*model.Module, error)
	FindByCourse(courseID uuid.UUID) ([]model.Module, error)
	Update(m *model.Module) error
	Delete(id uuid.UUID) error
}

type moduleRepository struct{ db *gorm.DB }

func NewModuleRepository(db *gorm.DB) ModuleRepository { return &moduleRepository{db} }

func (r *moduleRepository) Create(m *model.Module) error { return r.db.Create(m).Error }
func (r *moduleRepository) FindByID(id uuid.UUID) (*model.Module, error) {
	var m model.Module
	err := r.db.Preload("Lessons").First(&m, "id = ?", id).Error
	return &m, err
}
func (r *moduleRepository) FindByCourse(courseID uuid.UUID) ([]model.Module, error) {
	var modules []model.Module
	err := r.db.Where("course_id = ?", courseID).Order("order ASC").Preload("Lessons").Find(&modules).Error
	return modules, err
}
func (r *moduleRepository) Update(m *model.Module) error { return r.db.Save(m).Error }
func (r *moduleRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Module{}, "id = ?", id).Error
}

// ─── Lesson Repository ────────────────────────────────────────────────────────

type LessonRepository interface {
	Create(l *model.Lesson) error
	FindByID(id uuid.UUID) (*model.Lesson, error)
	FindByModule(moduleID uuid.UUID) ([]model.Lesson, error)
	Update(l *model.Lesson) error
	Delete(id uuid.UUID) error
	MarkComplete(userID, lessonID uuid.UUID) error
}

type lessonRepository struct{ db *gorm.DB }

func NewLessonRepository(db *gorm.DB) LessonRepository { return &lessonRepository{db} }

func (r *lessonRepository) Create(l *model.Lesson) error { return r.db.Create(l).Error }
func (r *lessonRepository) FindByID(id uuid.UUID) (*model.Lesson, error) {
	var l model.Lesson
	err := r.db.First(&l, "id = ?", id).Error
	return &l, err
}
func (r *lessonRepository) FindByModule(moduleID uuid.UUID) ([]model.Lesson, error) {
	var lessons []model.Lesson
	err := r.db.Where("module_id = ?", moduleID).Order("order ASC").Find(&lessons).Error
	return lessons, err
}
func (r *lessonRepository) Update(l *model.Lesson) error { return r.db.Save(l).Error }
func (r *lessonRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Lesson{}, "id = ?", id).Error
}
func (r *lessonRepository) MarkComplete(userID, lessonID uuid.UUID) error {
	now := time.Now()
	return r.db.Exec(`
		INSERT INTO lesson_progress (user_id, lesson_id, is_completed, completed_at)
		VALUES (?, ?, true, ?)
		ON CONFLICT (user_id, lesson_id) DO UPDATE SET is_completed = true, completed_at = ?`,
		userID, lessonID, now, now).Error
}

// ─── Assignment Repository ────────────────────────────────────────────────────

type AssignmentRepository interface {
	Create(a *model.Assignment) error
	FindByID(id uuid.UUID) (*model.Assignment, error)
	FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Assignment, int64, error)
	Update(a *model.Assignment) error
	Delete(id uuid.UUID) error
	CreateSubmission(s *model.Submission) error
	FindSubmission(assignmentID, studentID uuid.UUID) (*model.Submission, error)
	FindSubmissions(assignmentID uuid.UUID, page, limit int) ([]model.Submission, int64, error)
	FindSubmissionByID(id uuid.UUID) (*model.Submission, error)
	UpdateSubmission(s *model.Submission) error
	FindUserSubmissions(userID uuid.UUID, page, limit int) ([]model.Submission, int64, error)
}

type assignmentRepository struct{ db *gorm.DB }

func NewAssignmentRepository(db *gorm.DB) AssignmentRepository { return &assignmentRepository{db} }

func (r *assignmentRepository) Create(a *model.Assignment) error { return r.db.Create(a).Error }
func (r *assignmentRepository) FindByID(id uuid.UUID) (*model.Assignment, error) {
	var a model.Assignment
	err := r.db.Preload("Course").First(&a, "id = ?", id).Error
	return &a, err
}
func (r *assignmentRepository) FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Assignment, int64, error) {
	var assignments []model.Assignment
	var total int64
	r.db.Model(&model.Assignment{}).Where("course_id = ?", courseID).Count(&total)
	err := r.db.Where("course_id = ?", courseID).Offset((page - 1) * limit).Limit(limit).Find(&assignments).Error
	return assignments, total, err
}
func (r *assignmentRepository) Update(a *model.Assignment) error { return r.db.Save(a).Error }
func (r *assignmentRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Assignment{}, "id = ?", id).Error
}
func (r *assignmentRepository) CreateSubmission(s *model.Submission) error {
	return r.db.Create(s).Error
}
func (r *assignmentRepository) FindSubmission(assignmentID, studentID uuid.UUID) (*model.Submission, error) {
	var s model.Submission
	err := r.db.First(&s, "assignment_id = ? AND student_id = ?", assignmentID, studentID).Error
	return &s, err
}
func (r *assignmentRepository) FindSubmissions(assignmentID uuid.UUID, page, limit int) ([]model.Submission, int64, error) {
	var submissions []model.Submission
	var total int64
	r.db.Model(&model.Submission{}).Where("assignment_id = ?", assignmentID).Count(&total)
	err := r.db.Where("assignment_id = ?", assignmentID).Preload("Student").Offset((page - 1) * limit).Limit(limit).Find(&submissions).Error
	return submissions, total, err
}
func (r *assignmentRepository) FindSubmissionByID(id uuid.UUID) (*model.Submission, error) {
	var s model.Submission
	err := r.db.Preload("Student").Preload("Assignment").First(&s, "id = ?", id).Error
	return &s, err
}
func (r *assignmentRepository) UpdateSubmission(s *model.Submission) error {
	return r.db.Save(s).Error
}
func (r *assignmentRepository) FindUserSubmissions(userID uuid.UUID, page, limit int) ([]model.Submission, int64, error) {
	var submissions []model.Submission
	var total int64
	r.db.Model(&model.Submission{}).Where("student_id = ?", userID).Count(&total)
	err := r.db.Where("student_id = ?", userID).Preload("Assignment").Offset((page - 1) * limit).Limit(limit).Find(&submissions).Error
	return submissions, total, err
}

// ─── Quiz Repository ──────────────────────────────────────────────────────────

type QuizRepository interface {
	Create(q *model.Quiz) error
	FindByID(id uuid.UUID) (*model.Quiz, error)
	FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Quiz, int64, error)
	Update(q *model.Quiz) error
	Delete(id uuid.UUID) error
	AddQuestion(q *model.Question) error
	UpdateQuestion(q *model.Question) error
	DeleteQuestion(id uuid.UUID) error
	FindQuestion(id uuid.UUID) (*model.Question, error)
	CreateAttempt(a *model.QuizAttempt) error
	UpdateAttempt(a *model.QuizAttempt) error
	FindAttemptsByQuiz(quizID uuid.UUID, page, limit int) ([]model.QuizAttempt, int64, error)
	FindAttemptByStudent(quizID, studentID uuid.UUID) (*model.QuizAttempt, error)
}

type quizRepository struct{ db *gorm.DB }

func NewQuizRepository(db *gorm.DB) QuizRepository { return &quizRepository{db} }

func (r *quizRepository) Create(q *model.Quiz) error { return r.db.Create(q).Error }
func (r *quizRepository) FindByID(id uuid.UUID) (*model.Quiz, error) {
	var q model.Quiz
	err := r.db.Preload("Questions.Options").First(&q, "id = ?", id).Error
	return &q, err
}
func (r *quizRepository) FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Quiz, int64, error) {
	var quizzes []model.Quiz
	var total int64
	r.db.Model(&model.Quiz{}).Where("course_id = ?", courseID).Count(&total)
	err := r.db.Where("course_id = ?", courseID).Offset((page - 1) * limit).Limit(limit).Find(&quizzes).Error
	return quizzes, total, err
}
func (r *quizRepository) Update(q *model.Quiz) error { return r.db.Save(q).Error }
func (r *quizRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Quiz{}, "id = ?", id).Error
}
func (r *quizRepository) AddQuestion(q *model.Question) error { return r.db.Create(q).Error }
func (r *quizRepository) UpdateQuestion(q *model.Question) error { return r.db.Save(q).Error }
func (r *quizRepository) DeleteQuestion(id uuid.UUID) error {
	return r.db.Delete(&model.Question{}, "id = ?", id).Error
}
func (r *quizRepository) FindQuestion(id uuid.UUID) (*model.Question, error) {
	var q model.Question
	err := r.db.Preload("Options").First(&q, "id = ?", id).Error
	return &q, err
}
func (r *quizRepository) CreateAttempt(a *model.QuizAttempt) error { return r.db.Create(a).Error }
func (r *quizRepository) UpdateAttempt(a *model.QuizAttempt) error { return r.db.Save(a).Error }
func (r *quizRepository) FindAttemptsByQuiz(quizID uuid.UUID, page, limit int) ([]model.QuizAttempt, int64, error) {
	var attempts []model.QuizAttempt
	var total int64
	r.db.Model(&model.QuizAttempt{}).Where("quiz_id = ?", quizID).Count(&total)
	err := r.db.Where("quiz_id = ?", quizID).Preload("Answers").Offset((page - 1) * limit).Limit(limit).Find(&attempts).Error
	return attempts, total, err
}
func (r *quizRepository) FindAttemptByStudent(quizID, studentID uuid.UUID) (*model.QuizAttempt, error) {
	var a model.QuizAttempt
	err := r.db.First(&a, "quiz_id = ? AND student_id = ?", quizID, studentID).Error
	return &a, err
}

// ─── Grade Repository ─────────────────────────────────────────────────────────

type GradeRepository interface {
	Create(g *model.Grade) error
	FindByID(id uuid.UUID) (*model.Grade, error)
	FindByStudent(studentID uuid.UUID, page, limit int) ([]model.Grade, int64, error)
	FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Grade, int64, error)
	FindByClass(classID uuid.UUID) ([]model.Grade, error)
	Update(g *model.Grade) error
}

type gradeRepository struct{ db *gorm.DB }

func NewGradeRepository(db *gorm.DB) GradeRepository { return &gradeRepository{db} }

func (r *gradeRepository) Create(g *model.Grade) error { return r.db.Create(g).Error }
func (r *gradeRepository) FindByID(id uuid.UUID) (*model.Grade, error) {
	var g model.Grade
	err := r.db.Preload("Student").Preload("Course").First(&g, "id = ?", id).Error
	return &g, err
}
func (r *gradeRepository) FindByStudent(studentID uuid.UUID, page, limit int) ([]model.Grade, int64, error) {
	var grades []model.Grade
	var total int64
	r.db.Model(&model.Grade{}).Where("student_id = ?", studentID).Count(&total)
	err := r.db.Where("student_id = ?", studentID).Preload("Course").Offset((page - 1) * limit).Limit(limit).Find(&grades).Error
	return grades, total, err
}
func (r *gradeRepository) FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Grade, int64, error) {
	var grades []model.Grade
	var total int64
	r.db.Model(&model.Grade{}).Where("course_id = ?", courseID).Count(&total)
	err := r.db.Where("course_id = ?", courseID).Preload("Student").Offset((page - 1) * limit).Limit(limit).Find(&grades).Error
	return grades, total, err
}
func (r *gradeRepository) FindByClass(classID uuid.UUID) ([]model.Grade, error) {
	var grades []model.Grade
	err := r.db.Joins("JOIN users u ON u.id = grades.student_id").
		Joins("JOIN class_students cs ON cs.user_id = u.id").
		Where("cs.class_id = ?", classID).
		Preload("Student").Preload("Course").Find(&grades).Error
	return grades, err
}
func (r *gradeRepository) Update(g *model.Grade) error { return r.db.Save(g).Error }

// ─── Schedule Repository ──────────────────────────────────────────────────────

type ScheduleRepository interface {
	Create(s *model.Schedule) error
	FindByID(id uuid.UUID) (*model.Schedule, error)
	FindAll(classID, teacherID *uuid.UUID, page, limit int) ([]model.Schedule, int64, error)
	Update(s *model.Schedule) error
	Delete(id uuid.UUID) error
	CreateEvent(e *model.Event) error
	FindEvents(page, limit int) ([]model.Event, int64, error)
	FindEventByID(id uuid.UUID) (*model.Event, error)
	UpdateEvent(e *model.Event) error
	DeleteEvent(id uuid.UUID) error
}

type scheduleRepository struct{ db *gorm.DB }

func NewScheduleRepository(db *gorm.DB) ScheduleRepository { return &scheduleRepository{db} }

func (r *scheduleRepository) Create(s *model.Schedule) error { return r.db.Create(s).Error }
func (r *scheduleRepository) FindByID(id uuid.UUID) (*model.Schedule, error) {
	var s model.Schedule
	err := r.db.Preload("Class").Preload("Subject").Preload("Teacher").First(&s, "id = ?", id).Error
	return &s, err
}
func (r *scheduleRepository) FindAll(classID, teacherID *uuid.UUID, page, limit int) ([]model.Schedule, int64, error) {
	var schedules []model.Schedule
	var total int64
	q := r.db.Model(&model.Schedule{})
	if classID != nil {
		q = q.Where("class_id = ?", classID)
	}
	if teacherID != nil {
		q = q.Where("teacher_id = ?", teacherID)
	}
	q.Count(&total)
	err := q.Preload("Class").Preload("Subject").Preload("Teacher").Offset((page - 1) * limit).Limit(limit).Find(&schedules).Error
	return schedules, total, err
}
func (r *scheduleRepository) Update(s *model.Schedule) error { return r.db.Save(s).Error }
func (r *scheduleRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Schedule{}, "id = ?", id).Error
}
func (r *scheduleRepository) CreateEvent(e *model.Event) error  { return r.db.Create(e).Error }
func (r *scheduleRepository) FindEvents(page, limit int) ([]model.Event, int64, error) {
	var events []model.Event
	var total int64
	r.db.Model(&model.Event{}).Count(&total)
	err := r.db.Offset((page - 1) * limit).Limit(limit).Find(&events).Error
	return events, total, err
}
func (r *scheduleRepository) FindEventByID(id uuid.UUID) (*model.Event, error) {
	var e model.Event
	err := r.db.First(&e, "id = ?", id).Error
	return &e, err
}
func (r *scheduleRepository) UpdateEvent(e *model.Event) error { return r.db.Save(e).Error }
func (r *scheduleRepository) DeleteEvent(id uuid.UUID) error {
	return r.db.Delete(&model.Event{}, "id = ?", id).Error
}

// ─── Attendance Repository ────────────────────────────────────────────────────

type AttendanceRepository interface {
	Create(a *model.Attendance) error
	FindByID(id uuid.UUID) (*model.Attendance, error)
	FindByClass(classID uuid.UUID, date *time.Time, page, limit int) ([]model.Attendance, int64, error)
	FindByStudent(studentID uuid.UUID, page, limit int) ([]model.Attendance, int64, error)
	Update(a *model.Attendance) error
}

type attendanceRepository struct{ db *gorm.DB }

func NewAttendanceRepository(db *gorm.DB) AttendanceRepository { return &attendanceRepository{db} }

func (r *attendanceRepository) Create(a *model.Attendance) error { return r.db.Create(a).Error }
func (r *attendanceRepository) FindByID(id uuid.UUID) (*model.Attendance, error) {
	var a model.Attendance
	err := r.db.Preload("Student").Preload("Class").First(&a, "id = ?", id).Error
	return &a, err
}
func (r *attendanceRepository) FindByClass(classID uuid.UUID, date *time.Time, page, limit int) ([]model.Attendance, int64, error) {
	var records []model.Attendance
	var total int64
	q := r.db.Model(&model.Attendance{}).Where("class_id = ?", classID)
	if date != nil {
		q = q.Where("DATE(date) = DATE(?)", date)
	}
	q.Count(&total)
	err := q.Preload("Student").Offset((page - 1) * limit).Limit(limit).Find(&records).Error
	return records, total, err
}
func (r *attendanceRepository) FindByStudent(studentID uuid.UUID, page, limit int) ([]model.Attendance, int64, error) {
	var records []model.Attendance
	var total int64
	r.db.Model(&model.Attendance{}).Where("student_id = ?", studentID).Count(&total)
	err := r.db.Where("student_id = ?", studentID).Preload("Class").Offset((page - 1) * limit).Limit(limit).Find(&records).Error
	return records, total, err
}
func (r *attendanceRepository) Update(a *model.Attendance) error { return r.db.Save(a).Error }

// ─── Forum Repository ─────────────────────────────────────────────────────────

type ForumRepository interface {
	Create(f *model.Forum) error
	FindByID(id uuid.UUID) (*model.Forum, error)
	FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Forum, int64, error)
	Update(f *model.Forum) error
	Delete(id uuid.UUID) error
	AddComment(c *model.Comment) error
	UpdateComment(c *model.Comment) error
	DeleteComment(id uuid.UUID) error
	FindCommentByID(id uuid.UUID) (*model.Comment, error)
	ToggleLike(userID, forumID uuid.UUID) (bool, error)
}

type forumRepository struct{ db *gorm.DB }

func NewForumRepository(db *gorm.DB) ForumRepository { return &forumRepository{db} }

func (r *forumRepository) Create(f *model.Forum) error { return r.db.Create(f).Error }
func (r *forumRepository) FindByID(id uuid.UUID) (*model.Forum, error) {
	var f model.Forum
	err := r.db.Preload("Author").Preload("Comments.Author").First(&f, "id = ?", id).Error
	return &f, err
}
func (r *forumRepository) FindByCourse(courseID uuid.UUID, page, limit int) ([]model.Forum, int64, error) {
	var forums []model.Forum
	var total int64
	r.db.Model(&model.Forum{}).Where("course_id = ?", courseID).Count(&total)
	err := r.db.Where("course_id = ?", courseID).Preload("Author").Offset((page - 1) * limit).Limit(limit).Find(&forums).Error
	return forums, total, err
}
func (r *forumRepository) Update(f *model.Forum) error { return r.db.Save(f).Error }
func (r *forumRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Forum{}, "id = ?", id).Error
}
func (r *forumRepository) AddComment(c *model.Comment) error { return r.db.Create(c).Error }
func (r *forumRepository) UpdateComment(c *model.Comment) error { return r.db.Save(c).Error }
func (r *forumRepository) DeleteComment(id uuid.UUID) error {
	return r.db.Delete(&model.Comment{}, "id = ?", id).Error
}
func (r *forumRepository) FindCommentByID(id uuid.UUID) (*model.Comment, error) {
	var c model.Comment
	err := r.db.First(&c, "id = ?", id).Error
	return &c, err
}
func (r *forumRepository) ToggleLike(userID, forumID uuid.UUID) (bool, error) {
	var like model.ForumLike
	err := r.db.First(&like, "user_id = ? AND forum_id = ?", userID, forumID).Error
	if err == gorm.ErrRecordNotFound {
		r.db.Create(&model.ForumLike{UserID: userID, ForumID: forumID, CreatedAt: time.Now()})
		r.db.Model(&model.Forum{}).Where("id = ?", forumID).UpdateColumn("like_count", gorm.Expr("like_count + 1"))
		return true, nil
	}
	r.db.Delete(&like)
	r.db.Model(&model.Forum{}).Where("id = ?", forumID).UpdateColumn("like_count", gorm.Expr("like_count - 1"))
	return false, nil
}

// ─── Notification Repository ──────────────────────────────────────────────────

type NotificationRepository interface {
	Create(n *model.Notification) error
	FindByUser(userID uuid.UUID, page, limit int) ([]model.Notification, int64, error)
	MarkRead(id uuid.UUID) error
	MarkAllRead(userID uuid.UUID) error
	Delete(id uuid.UUID) error
	CountUnread(userID uuid.UUID) int64
}

type notificationRepository struct{ db *gorm.DB }

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db}
}

func (r *notificationRepository) Create(n *model.Notification) error { return r.db.Create(n).Error }
func (r *notificationRepository) FindByUser(userID uuid.UUID, page, limit int) ([]model.Notification, int64, error) {
	var notifs []model.Notification
	var total int64
	r.db.Model(&model.Notification{}).Where("user_id = ?", userID).Count(&total)
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&notifs).Error
	return notifs, total, err
}
func (r *notificationRepository) MarkRead(id uuid.UUID) error {
	return r.db.Model(&model.Notification{}).Where("id = ?", id).Update("is_read", true).Error
}
func (r *notificationRepository) MarkAllRead(userID uuid.UUID) error {
	return r.db.Model(&model.Notification{}).Where("user_id = ?", userID).Update("is_read", true).Error
}
func (r *notificationRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Notification{}, "id = ?", id).Error
}
func (r *notificationRepository) CountUnread(userID uuid.UUID) int64 {
	var count int64
	r.db.Model(&model.Notification{}).Where("user_id = ? AND is_read = false", userID).Count(&count)
	return count
}

// ─── Announcement Repository ──────────────────────────────────────────────────

type AnnouncementRepository interface {
	Create(a *model.Announcement) error
	FindByID(id uuid.UUID) (*model.Announcement, error)
	FindAll(target string, page, limit int) ([]model.Announcement, int64, error)
	Update(a *model.Announcement) error
	Delete(id uuid.UUID) error
}

type announcementRepository struct{ db *gorm.DB }

func NewAnnouncementRepository(db *gorm.DB) AnnouncementRepository {
	return &announcementRepository{db}
}

func (r *announcementRepository) Create(a *model.Announcement) error { return r.db.Create(a).Error }
func (r *announcementRepository) FindByID(id uuid.UUID) (*model.Announcement, error) {
	var a model.Announcement
	err := r.db.Preload("Author").First(&a, "id = ?", id).Error
	return &a, err
}
func (r *announcementRepository) FindAll(target string, page, limit int) ([]model.Announcement, int64, error) {
	var announcements []model.Announcement
	var total int64
	q := r.db.Model(&model.Announcement{})
	if target != "" {
		q = q.Where("target = ? OR target = 'all'", target)
	}
	q.Count(&total)
	err := q.Preload("Author").Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&announcements).Error
	return announcements, total, err
}
func (r *announcementRepository) Update(a *model.Announcement) error { return r.db.Save(a).Error }
func (r *announcementRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.Announcement{}, "id = ?", id).Error
}

// ─── Analytics Repository ─────────────────────────────────────────────────────

type AnalyticsRepository interface {
	GetDashboardStats() (map[string]interface{}, error)
	GetStudentProgress(studentID uuid.UUID) (map[string]interface{}, error)
	GetCourseStats(courseID uuid.UUID) (map[string]interface{}, error)
	GetTopStudents(limit int) ([]map[string]interface{}, error)
}

type analyticsRepository struct{ db *gorm.DB }

func NewAnalyticsRepository(db *gorm.DB) AnalyticsRepository { return &analyticsRepository{db} }

func (r *analyticsRepository) GetDashboardStats() (map[string]interface{}, error) {
	var totalStudents, totalTeachers, totalCourses, totalClasses int64
	r.db.Model(&model.User{}).Where("role = ?", model.RoleStudent).Count(&totalStudents)
	r.db.Model(&model.User{}).Where("role = ?", model.RoleTeacher).Count(&totalTeachers)
	r.db.Model(&model.Course{}).Count(&totalCourses)
	r.db.Model(&model.Class{}).Count(&totalClasses)
	return map[string]interface{}{
		"total_students": totalStudents,
		"total_teachers": totalTeachers,
		"total_courses":  totalCourses,
		"total_classes":  totalClasses,
	}, nil
}

func (r *analyticsRepository) GetStudentProgress(studentID uuid.UUID) (map[string]interface{}, error) {
	var enrolledCourses int64
	var completedLessons int64
	r.db.Raw("SELECT COUNT(*) FROM course_enrollments WHERE user_id = ?", studentID).Scan(&enrolledCourses)
	r.db.Model(&model.LessonProgress{}).Where("user_id = ? AND is_completed = true", studentID).Count(&completedLessons)
	return map[string]interface{}{
		"enrolled_courses":   enrolledCourses,
		"completed_lessons":  completedLessons,
	}, nil
}

func (r *analyticsRepository) GetCourseStats(courseID uuid.UUID) (map[string]interface{}, error) {
	var enrolledCount int64
	r.db.Raw("SELECT COUNT(*) FROM course_enrollments WHERE course_id = ?", courseID).Scan(&enrolledCount)
	return map[string]interface{}{
		"enrolled_students": enrolledCount,
	}, nil
}

func (r *analyticsRepository) GetTopStudents(limit int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	r.db.Raw(`
		SELECT u.id, u.name, u.email, AVG(g.score) as avg_score
		FROM users u
		JOIN grades g ON g.student_id = u.id
		WHERE u.role = 'student'
		GROUP BY u.id, u.name, u.email
		ORDER BY avg_score DESC
		LIMIT ?`, limit).Scan(&results)
	return results, nil
}

// ─── Settings Repository ──────────────────────────────────────────────────────

type SettingsRepository interface {
	GetSchoolSettings() (*model.SchoolSettings, error)
	SaveSchoolSettings(s *model.SchoolSettings) error
	GetActiveAcademicYear() (*model.AcademicYear, error)
	CreateAcademicYear(a *model.AcademicYear) error
	UpdateAcademicYear(a *model.AcademicYear) error
	FindAcademicYears() ([]model.AcademicYear, error)
	GetSemesters() ([]model.Semester, error)
	CreateSemester(s *model.Semester) error
}

type settingsRepository struct{ db *gorm.DB }

func NewSettingsRepository(db *gorm.DB) SettingsRepository { return &settingsRepository{db} }

func (r *settingsRepository) GetSchoolSettings() (*model.SchoolSettings, error) {
	var s model.SchoolSettings
	err := r.db.First(&s).Error
	if err == gorm.ErrRecordNotFound {
		s = model.SchoolSettings{}
		r.db.Create(&s)
		return &s, nil
	}
	return &s, err
}
func (r *settingsRepository) SaveSchoolSettings(s *model.SchoolSettings) error {
	return r.db.Save(s).Error
}
func (r *settingsRepository) GetActiveAcademicYear() (*model.AcademicYear, error) {
	var a model.AcademicYear
	err := r.db.First(&a, "is_active = true").Error
	return &a, err
}
func (r *settingsRepository) CreateAcademicYear(a *model.AcademicYear) error {
	return r.db.Create(a).Error
}
func (r *settingsRepository) UpdateAcademicYear(a *model.AcademicYear) error {
	return r.db.Save(a).Error
}
func (r *settingsRepository) FindAcademicYears() ([]model.AcademicYear, error) {
	var years []model.AcademicYear
	err := r.db.Find(&years).Error
	return years, err
}
func (r *settingsRepository) GetSemesters() ([]model.Semester, error) {
	var semesters []model.Semester
	err := r.db.Preload("AcademicYear").Find(&semesters).Error
	return semesters, err
}
func (r *settingsRepository) CreateSemester(s *model.Semester) error {
	return r.db.Create(s).Error
}

// ─── File Repository ──────────────────────────────────────────────────────────

type FileRepository interface {
	Create(f *model.File) error
	FindByID(id uuid.UUID) (*model.File, error)
	Delete(id uuid.UUID) error
}

type fileRepository struct{ db *gorm.DB }

func NewFileRepository(db *gorm.DB) FileRepository { return &fileRepository{db} }

func (r *fileRepository) Create(f *model.File) error { return r.db.Create(f).Error }
func (r *fileRepository) FindByID(id uuid.UUID) (*model.File, error) {
	var f model.File
	err := r.db.First(&f, "id = ?", id).Error
	return &f, err
}
func (r *fileRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.File{}, "id = ?", id).Error
}
