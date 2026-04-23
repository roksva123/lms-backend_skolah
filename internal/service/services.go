package service

import (
	"errors"
	"lms-backend/config"
	"lms-backend/internal/model"
	"lms-backend/internal/repository"
	"time"

	"github.com/google/uuid"
)

// ─── User Service ─────────────────────────────────────────────────────────────

type UserService interface {
	GetAll(search string, page, limit int) ([]model.User, int64, error)
	GetByID(id uuid.UUID) (*model.User, error)
	Update(id uuid.UUID, req UpdateUserRequest) (*model.User, error)
	Delete(id uuid.UUID) error
	UpdateStatus(id uuid.UUID, status model.UserStatus) error
	UpdateRole(id uuid.UUID, role model.Role) error
}

type UpdateUserRequest struct {
	Name        string     `json:"name"`
	Phone       string     `json:"phone"`
	Address     string     `json:"address"`
	DateOfBirth *time.Time `json:"date_of_birth"`
	NIS         string     `json:"nis"`
	NIP         string     `json:"nip"`
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) GetAll(search string, page, limit int) ([]model.User, int64, error) {
	return s.repo.FindAll(search, page, limit)
}
func (s *userService) GetByID(id uuid.UUID) (*model.User, error) {
	return s.repo.FindByID(id)
}
func (s *userService) Update(id uuid.UUID, req UpdateUserRequest) (*model.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if req.Name != "" {
		user.Name = req.Name
	}
	user.Phone = req.Phone
	user.Address = req.Address
	user.DateOfBirth = req.DateOfBirth
	user.NIS = req.NIS
	user.NIP = req.NIP
	err = s.repo.Update(user)
	return user, err
}
func (s *userService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
func (s *userService) UpdateStatus(id uuid.UUID, status model.UserStatus) error {
	return s.repo.UpdateStatus(id, status)
}
func (s *userService) UpdateRole(id uuid.UUID, role model.Role) error {
	return s.repo.UpdateRole(id, role)
}

// ─── Class Service ────────────────────────────────────────────────────────────

type ClassService interface {
	Create(req CreateClassRequest) (*model.Class, error)
	GetAll(page, limit int) ([]model.Class, int64, error)
	GetByID(id uuid.UUID) (*model.Class, error)
	Update(id uuid.UUID, req CreateClassRequest) (*model.Class, error)
	Delete(id uuid.UUID) error
	AddStudent(classID, studentID uuid.UUID) error
	RemoveStudent(classID, studentID uuid.UUID) error
	GetStudents(classID uuid.UUID) ([]model.User, error)
	AddTeacher(classID, teacherID uuid.UUID) error
	RemoveTeacher(classID, teacherID uuid.UUID) error
	GetTeachers(classID uuid.UUID) ([]model.User, error)
}

type CreateClassRequest struct {
	Name           string    `json:"name" binding:"required"`
	Grade          string    `json:"grade"`
	Description    string    `json:"description"`
	AcademicYearID uuid.UUID `json:"academic_year_id"`
}

type classService struct {
	repo     repository.ClassRepository
	userRepo repository.UserRepository
}

func NewClassService(repo repository.ClassRepository, userRepo repository.UserRepository) ClassService {
	return &classService{repo, userRepo}
}

func (s *classService) Create(req CreateClassRequest) (*model.Class, error) {
	class := &model.Class{
		Name: req.Name, Grade: req.Grade,
		Description: req.Description, AcademicYearID: req.AcademicYearID,
	}
	return class, s.repo.Create(class)
}
func (s *classService) GetAll(page, limit int) ([]model.Class, int64, error) {
	return s.repo.FindAll(page, limit)
}
func (s *classService) GetByID(id uuid.UUID) (*model.Class, error) {
	return s.repo.FindByID(id)
}
func (s *classService) Update(id uuid.UUID, req CreateClassRequest) (*model.Class, error) {
	class, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("class not found")
	}
	class.Name = req.Name
	class.Grade = req.Grade
	class.Description = req.Description
	return class, s.repo.Update(class)
}
func (s *classService) Delete(id uuid.UUID) error        { return s.repo.Delete(id) }
func (s *classService) AddStudent(classID, studentID uuid.UUID) error {
	return s.repo.AddStudent(classID, studentID)
}
func (s *classService) RemoveStudent(classID, studentID uuid.UUID) error {
	return s.repo.RemoveStudent(classID, studentID)
}
func (s *classService) GetStudents(classID uuid.UUID) ([]model.User, error) {
	return s.repo.FindStudents(classID)
}
func (s *classService) AddTeacher(classID, teacherID uuid.UUID) error {
	return s.repo.AddTeacher(classID, teacherID)
}
func (s *classService) RemoveTeacher(classID, teacherID uuid.UUID) error {
	return s.repo.RemoveTeacher(classID, teacherID)
}
func (s *classService) GetTeachers(classID uuid.UUID) ([]model.User, error) {
	return s.repo.FindTeachers(classID)
}

// ─── Subject Service ──────────────────────────────────────────────────────────

type SubjectService interface {
	Create(req CreateSubjectRequest) (*model.Subject, error)
	GetAll(page, limit int) ([]model.Subject, int64, error)
	GetByID(id uuid.UUID) (*model.Subject, error)
	Update(id uuid.UUID, req CreateSubjectRequest) (*model.Subject, error)
	Delete(id uuid.UUID) error
}

type CreateSubjectRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type subjectService struct{ repo repository.SubjectRepository }

func NewSubjectService(repo repository.SubjectRepository) SubjectService {
	return &subjectService{repo}
}

func (s *subjectService) Create(req CreateSubjectRequest) (*model.Subject, error) {
	sub := &model.Subject{Name: req.Name, Code: req.Code, Description: req.Description, Icon: req.Icon}
	return sub, s.repo.Create(sub)
}
func (s *subjectService) GetAll(page, limit int) ([]model.Subject, int64, error) {
	return s.repo.FindAll(page, limit)
}
func (s *subjectService) GetByID(id uuid.UUID) (*model.Subject, error) {
	return s.repo.FindByID(id)
}
func (s *subjectService) Update(id uuid.UUID, req CreateSubjectRequest) (*model.Subject, error) {
	sub, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("subject not found")
	}
	sub.Name = req.Name
	sub.Code = req.Code
	sub.Description = req.Description
	sub.Icon = req.Icon
	return sub, s.repo.Update(sub)
}
func (s *subjectService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }

// ─── Course Service ───────────────────────────────────────────────────────────

type CourseService interface {
	Create(req CreateCourseRequest, teacherID uuid.UUID) (*model.Course, error)
	GetAll(search string, page, limit int) ([]model.Course, int64, error)
	GetByID(id uuid.UUID) (*model.Course, error)
	Update(id uuid.UUID, req CreateCourseRequest) (*model.Course, error)
	Delete(id uuid.UUID) error
	Publish(id uuid.UUID, publish bool) error
	Enroll(courseID, studentID uuid.UUID) error
	Unenroll(courseID, studentID uuid.UUID) error
	GetStudents(courseID uuid.UUID) ([]model.User, error)
}

type CreateCourseRequest struct {
	Title       string       `json:"title" binding:"required"`
	Description string       `json:"description"`
	SubjectID   uuid.UUID    `json:"subject_id"`
	ClassID     *uuid.UUID   `json:"class_id"`
	Status      model.CourseStatus `json:"status"`
}

type courseService struct {
	repo     repository.CourseRepository
	userRepo repository.UserRepository
}

func NewCourseService(repo repository.CourseRepository, userRepo repository.UserRepository) CourseService {
	return &courseService{repo, userRepo}
}

func (s *courseService) Create(req CreateCourseRequest, teacherID uuid.UUID) (*model.Course, error) {
	course := &model.Course{
		Title: req.Title, Description: req.Description,
		SubjectID: req.SubjectID, TeacherID: teacherID,
		ClassID: req.ClassID, Status: model.CourseStatusDraft,
	}
	return course, s.repo.Create(course)
}
func (s *courseService) GetAll(search string, page, limit int) ([]model.Course, int64, error) {
	return s.repo.FindAll(search, page, limit)
}
func (s *courseService) GetByID(id uuid.UUID) (*model.Course, error) {
	return s.repo.FindByID(id)
}
func (s *courseService) Update(id uuid.UUID, req CreateCourseRequest) (*model.Course, error) {
	course, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("course not found")
	}
	course.Title = req.Title
	course.Description = req.Description
	course.SubjectID = req.SubjectID
	return course, s.repo.Update(course)
}
func (s *courseService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }
func (s *courseService) Publish(id uuid.UUID, publish bool) error {
	course, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("course not found")
	}
	if publish {
		course.Status = model.CourseStatusPublished
	} else {
		course.Status = model.CourseStatusDraft
	}
	return s.repo.Update(course)
}
func (s *courseService) Enroll(courseID, studentID uuid.UUID) error {
	return s.repo.Enroll(courseID, studentID)
}
func (s *courseService) Unenroll(courseID, studentID uuid.UUID) error {
	return s.repo.Unenroll(courseID, studentID)
}
func (s *courseService) GetStudents(courseID uuid.UUID) ([]model.User, error) {
	return s.repo.FindStudents(courseID)
}

// ─── Module Service ───────────────────────────────────────────────────────────

type ModuleService interface {
	CreateModule(courseID uuid.UUID, req CreateModuleRequest) (*model.Module, error)
	GetModules(courseID uuid.UUID) ([]model.Module, error)
	GetModuleByID(id uuid.UUID) (*model.Module, error)
	UpdateModule(id uuid.UUID, req CreateModuleRequest) (*model.Module, error)
	DeleteModule(id uuid.UUID) error
	CreateLesson(moduleID uuid.UUID, req CreateLessonRequest) (*model.Lesson, error)
	GetLessons(moduleID uuid.UUID) ([]model.Lesson, error)
	GetLessonByID(id uuid.UUID) (*model.Lesson, error)
	UpdateLesson(id uuid.UUID, req CreateLessonRequest) (*model.Lesson, error)
	DeleteLesson(id uuid.UUID) error
	MarkLessonComplete(userID, lessonID uuid.UUID) error
}

type CreateModuleRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	Order       int    `json:"order"`
}

type CreateLessonRequest struct {
	Title       string           `json:"title" binding:"required"`
	Content     string           `json:"content"`
	Type        model.LessonType `json:"type"`
	FileURL     string           `json:"file_url"`
	Duration    int              `json:"duration"`
	Order       int              `json:"order"`
	IsPublished bool             `json:"is_published"`
}

type moduleService struct {
	moduleRepo repository.ModuleRepository
	lessonRepo repository.LessonRepository
}

func NewModuleService(moduleRepo repository.ModuleRepository, lessonRepo repository.LessonRepository) ModuleService {
	return &moduleService{moduleRepo, lessonRepo}
}

func (s *moduleService) CreateModule(courseID uuid.UUID, req CreateModuleRequest) (*model.Module, error) {
	m := &model.Module{CourseID: courseID, Title: req.Title, Description: req.Description, Order: req.Order}
	return m, s.moduleRepo.Create(m)
}
func (s *moduleService) GetModules(courseID uuid.UUID) ([]model.Module, error) {
	return s.moduleRepo.FindByCourse(courseID)
}
func (s *moduleService) GetModuleByID(id uuid.UUID) (*model.Module, error) {
	return s.moduleRepo.FindByID(id)
}
func (s *moduleService) UpdateModule(id uuid.UUID, req CreateModuleRequest) (*model.Module, error) {
	m, err := s.moduleRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("module not found")
	}
	m.Title = req.Title
	m.Description = req.Description
	m.Order = req.Order
	return m, s.moduleRepo.Update(m)
}
func (s *moduleService) DeleteModule(id uuid.UUID) error { return s.moduleRepo.Delete(id) }

func (s *moduleService) CreateLesson(moduleID uuid.UUID, req CreateLessonRequest) (*model.Lesson, error) {
	l := &model.Lesson{
		ModuleID: moduleID, Title: req.Title, Content: req.Content,
		Type: req.Type, FileURL: req.FileURL, Duration: req.Duration,
		Order: req.Order, IsPublished: req.IsPublished,
	}
	return l, s.lessonRepo.Create(l)
}
func (s *moduleService) GetLessons(moduleID uuid.UUID) ([]model.Lesson, error) {
	return s.lessonRepo.FindByModule(moduleID)
}
func (s *moduleService) GetLessonByID(id uuid.UUID) (*model.Lesson, error) {
	return s.lessonRepo.FindByID(id)
}
func (s *moduleService) UpdateLesson(id uuid.UUID, req CreateLessonRequest) (*model.Lesson, error) {
	l, err := s.lessonRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("lesson not found")
	}
	l.Title = req.Title
	l.Content = req.Content
	l.Type = req.Type
	l.FileURL = req.FileURL
	l.Duration = req.Duration
	l.Order = req.Order
	l.IsPublished = req.IsPublished
	return l, s.lessonRepo.Update(l)
}
func (s *moduleService) DeleteLesson(id uuid.UUID) error { return s.lessonRepo.Delete(id) }
func (s *moduleService) MarkLessonComplete(userID, lessonID uuid.UUID) error {
	return s.lessonRepo.MarkComplete(userID, lessonID)
}

// ─── Assignment Service ───────────────────────────────────────────────────────

type AssignmentService interface {
	Create(courseID uuid.UUID, req CreateAssignmentRequest) (*model.Assignment, error)
	GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Assignment, int64, error)
	GetByID(id uuid.UUID) (*model.Assignment, error)
	Update(id uuid.UUID, req CreateAssignmentRequest) (*model.Assignment, error)
	Delete(id uuid.UUID) error
	Submit(assignmentID, studentID uuid.UUID, req SubmitRequest) (*model.Submission, error)
	GetSubmissions(assignmentID uuid.UUID, page, limit int) ([]model.Submission, int64, error)
	GetSubmissionByID(id uuid.UUID) (*model.Submission, error)
	Grade(submissionID uuid.UUID, graderID uuid.UUID, score float64, feedback string) (*model.Submission, error)
	GetUserSubmissions(userID uuid.UUID, page, limit int) ([]model.Submission, int64, error)
}

type CreateAssignmentRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	DueDate     *time.Time `json:"due_date"`
	MaxScore    float64    `json:"max_score"`
	FileURL     string     `json:"file_url"`
}

type SubmitRequest struct {
	Content string `json:"content"`
	FileURL string `json:"file_url"`
}

type assignmentService struct{ repo repository.AssignmentRepository }

func NewAssignmentService(repo repository.AssignmentRepository) AssignmentService {
	return &assignmentService{repo}
}

func (s *assignmentService) Create(courseID uuid.UUID, req CreateAssignmentRequest) (*model.Assignment, error) {
	a := &model.Assignment{
		CourseID: courseID, Title: req.Title, Description: req.Description,
		DueDate: req.DueDate, MaxScore: req.MaxScore, FileURL: req.FileURL,
	}
	return a, s.repo.Create(a)
}
func (s *assignmentService) GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Assignment, int64, error) {
	return s.repo.FindByCourse(courseID, page, limit)
}
func (s *assignmentService) GetByID(id uuid.UUID) (*model.Assignment, error) {
	return s.repo.FindByID(id)
}
func (s *assignmentService) Update(id uuid.UUID, req CreateAssignmentRequest) (*model.Assignment, error) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("assignment not found")
	}
	a.Title = req.Title
	a.Description = req.Description
	a.DueDate = req.DueDate
	a.MaxScore = req.MaxScore
	return a, s.repo.Update(a)
}
func (s *assignmentService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }
func (s *assignmentService) Submit(assignmentID, studentID uuid.UUID, req SubmitRequest) (*model.Submission, error) {
	sub := &model.Submission{
		AssignmentID: assignmentID, StudentID: studentID,
		Content: req.Content, FileURL: req.FileURL,
		Status: model.SubmissionStatusSubmitted, SubmittedAt: time.Now(),
	}
	return sub, s.repo.CreateSubmission(sub)
}
func (s *assignmentService) GetSubmissions(assignmentID uuid.UUID, page, limit int) ([]model.Submission, int64, error) {
	return s.repo.FindSubmissions(assignmentID, page, limit)
}
func (s *assignmentService) GetSubmissionByID(id uuid.UUID) (*model.Submission, error) {
	return s.repo.FindSubmissionByID(id)
}
func (s *assignmentService) Grade(submissionID, graderID uuid.UUID, score float64, feedback string) (*model.Submission, error) {
	sub, err := s.repo.FindSubmissionByID(submissionID)
	if err != nil {
		return nil, errors.New("submission not found")
	}
	now := time.Now()
	sub.Score = &score
	sub.Feedback = feedback
	sub.Status = model.SubmissionStatusGraded
	sub.GradedAt = &now
	sub.GradedBy = &graderID
	return sub, s.repo.UpdateSubmission(sub)
}
func (s *assignmentService) GetUserSubmissions(userID uuid.UUID, page, limit int) ([]model.Submission, int64, error) {
	return s.repo.FindUserSubmissions(userID, page, limit)
}

// ─── Quiz Service ─────────────────────────────────────────────────────────────

type QuizService interface {
	Create(courseID uuid.UUID, req CreateQuizRequest) (*model.Quiz, error)
	GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Quiz, int64, error)
	GetByID(id uuid.UUID) (*model.Quiz, error)
	Update(id uuid.UUID, req CreateQuizRequest) (*model.Quiz, error)
	Delete(id uuid.UUID) error
	AddQuestion(quizID uuid.UUID, req CreateQuestionRequest) (*model.Question, error)
	UpdateQuestion(id uuid.UUID, req CreateQuestionRequest) (*model.Question, error)
	DeleteQuestion(id uuid.UUID) error
	StartAttempt(quizID, studentID uuid.UUID) (*model.QuizAttempt, error)
	SubmitAttempt(attemptID uuid.UUID, answers []AnswerRequest) (*model.QuizAttempt, error)
	GetResults(quizID uuid.UUID, page, limit int) ([]model.QuizAttempt, int64, error)
}

type CreateQuizRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	TimeLimit   int        `json:"time_limit"`
	MaxAttempts int        `json:"max_attempts"`
	PassScore   float64    `json:"pass_score"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

type CreateQuestionRequest struct {
	Text    string               `json:"text" binding:"required"`
	Type    model.QuestionType   `json:"type"`
	Points  float64              `json:"points"`
	Order   int                  `json:"order"`
	Options []CreateOptionRequest `json:"options"`
}

type CreateOptionRequest struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type AnswerRequest struct {
	QuestionID uuid.UUID  `json:"question_id"`
	OptionID   *uuid.UUID `json:"option_id"`
	TextAnswer string     `json:"text_answer"`
}

type quizService struct{ repo repository.QuizRepository }

func NewQuizService(repo repository.QuizRepository) QuizService { return &quizService{repo} }

func (s *quizService) Create(courseID uuid.UUID, req CreateQuizRequest) (*model.Quiz, error) {
	q := &model.Quiz{
		CourseID: courseID, Title: req.Title, Description: req.Description,
		TimeLimit: req.TimeLimit, MaxAttempts: req.MaxAttempts,
		PassScore: req.PassScore, StartDate: req.StartDate, EndDate: req.EndDate,
	}
	return q, s.repo.Create(q)
}
func (s *quizService) GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Quiz, int64, error) {
	return s.repo.FindByCourse(courseID, page, limit)
}
func (s *quizService) GetByID(id uuid.UUID) (*model.Quiz, error) { return s.repo.FindByID(id) }
func (s *quizService) Update(id uuid.UUID, req CreateQuizRequest) (*model.Quiz, error) {
	q, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("quiz not found")
	}
	q.Title = req.Title
	q.Description = req.Description
	q.TimeLimit = req.TimeLimit
	q.PassScore = req.PassScore
	return q, s.repo.Update(q)
}
func (s *quizService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }
func (s *quizService) AddQuestion(quizID uuid.UUID, req CreateQuestionRequest) (*model.Question, error) {
	q := &model.Question{
		QuizID: quizID, Text: req.Text, Type: req.Type,
		Points: req.Points, Order: req.Order,
	}
	for _, o := range req.Options {
		q.Options = append(q.Options, model.Option{Text: o.Text, IsCorrect: o.IsCorrect})
	}
	return q, s.repo.AddQuestion(q)
}
func (s *quizService) UpdateQuestion(id uuid.UUID, req CreateQuestionRequest) (*model.Question, error) {
	q, err := s.repo.FindQuestion(id)
	if err != nil {
		return nil, errors.New("question not found")
	}
	q.Text = req.Text
	q.Points = req.Points
	return q, s.repo.UpdateQuestion(q)
}
func (s *quizService) DeleteQuestion(id uuid.UUID) error { return s.repo.DeleteQuestion(id) }
func (s *quizService) StartAttempt(quizID, studentID uuid.UUID) (*model.QuizAttempt, error) {
	a := &model.QuizAttempt{QuizID: quizID, StudentID: studentID, StartedAt: time.Now()}
	return a, s.repo.CreateAttempt(a)
}
func (s *quizService) SubmitAttempt(attemptID uuid.UUID, answers []AnswerRequest) (*model.QuizAttempt, error) {
	// Simplified - in production calculate score based on correct answers
	now := time.Now()
	a := &model.QuizAttempt{}
	a.ID = attemptID
	a.FinishedAt = &now
	a.Score = 80 // placeholder
	return a, s.repo.UpdateAttempt(a)
}
func (s *quizService) GetResults(quizID uuid.UUID, page, limit int) ([]model.QuizAttempt, int64, error) {
	return s.repo.FindAttemptsByQuiz(quizID, page, limit)
}

// ─── Grade Service ────────────────────────────────────────────────────────────

type GradeService interface {
	Create(req CreateGradeRequest, graderID uuid.UUID) (*model.Grade, error)
	GetByStudent(studentID uuid.UUID, page, limit int) ([]model.Grade, int64, error)
	GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Grade, int64, error)
	GetByClass(classID uuid.UUID) ([]model.Grade, error)
	Update(id uuid.UUID, score float64, note string) (*model.Grade, error)
}

type CreateGradeRequest struct {
	StudentID  uuid.UUID `json:"student_id" binding:"required"`
	CourseID   uuid.UUID `json:"course_id" binding:"required"`
	SemesterID uuid.UUID `json:"semester_id"`
	Score      float64   `json:"score"`
	Note       string    `json:"note"`
}

type gradeService struct{ repo repository.GradeRepository }

func NewGradeService(repo repository.GradeRepository) GradeService { return &gradeService{repo} }

func (s *gradeService) Create(req CreateGradeRequest, graderID uuid.UUID) (*model.Grade, error) {
	g := &model.Grade{
		StudentID: req.StudentID, CourseID: req.CourseID,
		SemesterID: req.SemesterID, Score: req.Score,
		Note: req.Note, GradedBy: graderID,
	}
	return g, s.repo.Create(g)
}
func (s *gradeService) GetByStudent(studentID uuid.UUID, page, limit int) ([]model.Grade, int64, error) {
	return s.repo.FindByStudent(studentID, page, limit)
}
func (s *gradeService) GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Grade, int64, error) {
	return s.repo.FindByCourse(courseID, page, limit)
}
func (s *gradeService) GetByClass(classID uuid.UUID) ([]model.Grade, error) {
	return s.repo.FindByClass(classID)
}
func (s *gradeService) Update(id uuid.UUID, score float64, note string) (*model.Grade, error) {
	g, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("grade not found")
	}
	g.Score = score
	g.Note = note
	return g, s.repo.Update(g)
}

// ─── Schedule Service ─────────────────────────────────────────────────────────

type ScheduleService interface {
	Create(req CreateScheduleRequest) (*model.Schedule, error)
	GetAll(classID, teacherID *uuid.UUID, page, limit int) ([]model.Schedule, int64, error)
	GetByID(id uuid.UUID) (*model.Schedule, error)
	Update(id uuid.UUID, req CreateScheduleRequest) (*model.Schedule, error)
	Delete(id uuid.UUID) error
	CreateEvent(req CreateEventRequest, createdBy uuid.UUID) (*model.Event, error)
	GetEvents(page, limit int) ([]model.Event, int64, error)
	UpdateEvent(id uuid.UUID, req CreateEventRequest) (*model.Event, error)
	DeleteEvent(id uuid.UUID) error
}

type CreateScheduleRequest struct {
	ClassID   uuid.UUID `json:"class_id" binding:"required"`
	SubjectID uuid.UUID `json:"subject_id" binding:"required"`
	TeacherID uuid.UUID `json:"teacher_id" binding:"required"`
	DayOfWeek int       `json:"day_of_week"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Room      string    `json:"room"`
}

type CreateEventRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Location    string    `json:"location"`
}

type scheduleService struct{ repo repository.ScheduleRepository }

func NewScheduleService(repo repository.ScheduleRepository) ScheduleService {
	return &scheduleService{repo}
}

func (s *scheduleService) Create(req CreateScheduleRequest) (*model.Schedule, error) {
	sch := &model.Schedule{
		ClassID: req.ClassID, SubjectID: req.SubjectID, TeacherID: req.TeacherID,
		DayOfWeek: req.DayOfWeek, StartTime: req.StartTime, EndTime: req.EndTime, Room: req.Room,
	}
	return sch, s.repo.Create(sch)
}
func (s *scheduleService) GetAll(classID, teacherID *uuid.UUID, page, limit int) ([]model.Schedule, int64, error) {
	return s.repo.FindAll(classID, teacherID, page, limit)
}
func (s *scheduleService) GetByID(id uuid.UUID) (*model.Schedule, error) {
	return s.repo.FindByID(id)
}
func (s *scheduleService) Update(id uuid.UUID, req CreateScheduleRequest) (*model.Schedule, error) {
	sch, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("schedule not found")
	}
	sch.DayOfWeek = req.DayOfWeek
	sch.StartTime = req.StartTime
	sch.EndTime = req.EndTime
	sch.Room = req.Room
	return sch, s.repo.Update(sch)
}
func (s *scheduleService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }
func (s *scheduleService) CreateEvent(req CreateEventRequest, createdBy uuid.UUID) (*model.Event, error) {
	e := &model.Event{
		Title: req.Title, Description: req.Description,
		StartDate: req.StartDate, EndDate: req.EndDate,
		Location: req.Location, CreatedBy: createdBy,
	}
	return e, s.repo.CreateEvent(e)
}
func (s *scheduleService) GetEvents(page, limit int) ([]model.Event, int64, error) {
	return s.repo.FindEvents(page, limit)
}
func (s *scheduleService) UpdateEvent(id uuid.UUID, req CreateEventRequest) (*model.Event, error) {
	e, err := s.repo.FindEventByID(id)
	if err != nil {
		return nil, errors.New("event not found")
	}
	e.Title = req.Title
	e.Description = req.Description
	e.StartDate = req.StartDate
	e.EndDate = req.EndDate
	return e, s.repo.UpdateEvent(e)
}
func (s *scheduleService) DeleteEvent(id uuid.UUID) error { return s.repo.DeleteEvent(id) }

// ─── Attendance Service ───────────────────────────────────────────────────────

type AttendanceService interface {
	Record(req CreateAttendanceRequest, recordedBy uuid.UUID) (*model.Attendance, error)
	GetByClass(classID uuid.UUID, date *time.Time, page, limit int) ([]model.Attendance, int64, error)
	GetByStudent(studentID uuid.UUID, page, limit int) ([]model.Attendance, int64, error)
	Update(id uuid.UUID, status model.AttendanceStatus, note string) (*model.Attendance, error)
}

type CreateAttendanceRequest struct {
	StudentID  uuid.UUID              `json:"student_id" binding:"required"`
	ClassID    uuid.UUID              `json:"class_id" binding:"required"`
	ScheduleID *uuid.UUID             `json:"schedule_id"`
	Date       time.Time              `json:"date"`
	Status     model.AttendanceStatus `json:"status"`
	Note       string                 `json:"note"`
}

type attendanceService struct{ repo repository.AttendanceRepository }

func NewAttendanceService(repo repository.AttendanceRepository) AttendanceService {
	return &attendanceService{repo}
}

func (s *attendanceService) Record(req CreateAttendanceRequest, recordedBy uuid.UUID) (*model.Attendance, error) {
	a := &model.Attendance{
		StudentID: req.StudentID, ClassID: req.ClassID, ScheduleID: req.ScheduleID,
		Date: req.Date, Status: req.Status, Note: req.Note, RecordedBy: recordedBy,
	}
	return a, s.repo.Create(a)
}
func (s *attendanceService) GetByClass(classID uuid.UUID, date *time.Time, page, limit int) ([]model.Attendance, int64, error) {
	return s.repo.FindByClass(classID, date, page, limit)
}
func (s *attendanceService) GetByStudent(studentID uuid.UUID, page, limit int) ([]model.Attendance, int64, error) {
	return s.repo.FindByStudent(studentID, page, limit)
}
func (s *attendanceService) Update(id uuid.UUID, status model.AttendanceStatus, note string) (*model.Attendance, error) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("attendance not found")
	}
	a.Status = status
	a.Note = note
	return a, s.repo.Update(a)
}

// ─── Forum Service ────────────────────────────────────────────────────────────

type ForumService interface {
	Create(courseID, authorID uuid.UUID, req CreateForumRequest) (*model.Forum, error)
	GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Forum, int64, error)
	GetByID(id uuid.UUID) (*model.Forum, error)
	Update(id uuid.UUID, req CreateForumRequest) (*model.Forum, error)
	Delete(id uuid.UUID) error
	AddComment(forumID, authorID uuid.UUID, content string) (*model.Comment, error)
	UpdateComment(id uuid.UUID, content string) (*model.Comment, error)
	DeleteComment(id uuid.UUID) error
	ToggleLike(userID, forumID uuid.UUID) (bool, error)
}

type CreateForumRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}

type forumService struct{ repo repository.ForumRepository }

func NewForumService(repo repository.ForumRepository) ForumService { return &forumService{repo} }

func (s *forumService) Create(courseID, authorID uuid.UUID, req CreateForumRequest) (*model.Forum, error) {
	f := &model.Forum{CourseID: courseID, AuthorID: authorID, Title: req.Title, Content: req.Content}
	return f, s.repo.Create(f)
}
func (s *forumService) GetByCourse(courseID uuid.UUID, page, limit int) ([]model.Forum, int64, error) {
	return s.repo.FindByCourse(courseID, page, limit)
}
func (s *forumService) GetByID(id uuid.UUID) (*model.Forum, error) { return s.repo.FindByID(id) }
func (s *forumService) Update(id uuid.UUID, req CreateForumRequest) (*model.Forum, error) {
	f, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("forum not found")
	}
	f.Title = req.Title
	f.Content = req.Content
	return f, s.repo.Update(f)
}
func (s *forumService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }
func (s *forumService) AddComment(forumID, authorID uuid.UUID, content string) (*model.Comment, error) {
	c := &model.Comment{ForumID: forumID, AuthorID: authorID, Content: content}
	return c, s.repo.AddComment(c)
}
func (s *forumService) UpdateComment(id uuid.UUID, content string) (*model.Comment, error) {
	c, err := s.repo.FindCommentByID(id)
	if err != nil {
		return nil, errors.New("comment not found")
	}
	c.Content = content
	return c, s.repo.UpdateComment(c)
}
func (s *forumService) DeleteComment(id uuid.UUID) error { return s.repo.DeleteComment(id) }
func (s *forumService) ToggleLike(userID, forumID uuid.UUID) (bool, error) {
	return s.repo.ToggleLike(userID, forumID)
}

// ─── Notification Service ─────────────────────────────────────────────────────

type NotificationService interface {
	Create(userID uuid.UUID, title, message, notifType, link string) error
	GetByUser(userID uuid.UUID, page, limit int) ([]model.Notification, int64, error)
	MarkRead(id uuid.UUID) error
	MarkAllRead(userID uuid.UUID) error
	Delete(id uuid.UUID) error
	CountUnread(userID uuid.UUID) int64
}

type notificationService struct{ repo repository.NotificationRepository }

func NewNotificationService(repo repository.NotificationRepository) NotificationService {
	return &notificationService{repo}
}

func (s *notificationService) Create(userID uuid.UUID, title, message, notifType, link string) error {
	n := &model.Notification{UserID: userID, Title: title, Message: message, Type: notifType, Link: link}
	return s.repo.Create(n)
}
func (s *notificationService) GetByUser(userID uuid.UUID, page, limit int) ([]model.Notification, int64, error) {
	return s.repo.FindByUser(userID, page, limit)
}
func (s *notificationService) MarkRead(id uuid.UUID) error   { return s.repo.MarkRead(id) }
func (s *notificationService) MarkAllRead(userID uuid.UUID) error { return s.repo.MarkAllRead(userID) }
func (s *notificationService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }
func (s *notificationService) CountUnread(userID uuid.UUID) int64 { return s.repo.CountUnread(userID) }

// ─── Announcement Service ─────────────────────────────────────────────────────

type AnnouncementService interface {
	Create(req CreateAnnouncementRequest, authorID uuid.UUID) (*model.Announcement, error)
	GetAll(target string, page, limit int) ([]model.Announcement, int64, error)
	GetByID(id uuid.UUID) (*model.Announcement, error)
	Update(id uuid.UUID, req CreateAnnouncementRequest) (*model.Announcement, error)
	Delete(id uuid.UUID) error
}

type CreateAnnouncementRequest struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content"`
	Target   string `json:"target"`
	Priority string `json:"priority"`
}

type announcementService struct{ repo repository.AnnouncementRepository }

func NewAnnouncementService(repo repository.AnnouncementRepository) AnnouncementService {
	return &announcementService{repo}
}

func (s *announcementService) Create(req CreateAnnouncementRequest, authorID uuid.UUID) (*model.Announcement, error) {
	now := time.Now()
	a := &model.Announcement{
		Title: req.Title, Content: req.Content, Target: req.Target,
		Priority: req.Priority, CreatedBy: authorID, PublishedAt: &now,
	}
	return a, s.repo.Create(a)
}
func (s *announcementService) GetAll(target string, page, limit int) ([]model.Announcement, int64, error) {
	return s.repo.FindAll(target, page, limit)
}
func (s *announcementService) GetByID(id uuid.UUID) (*model.Announcement, error) {
	return s.repo.FindByID(id)
}
func (s *announcementService) Update(id uuid.UUID, req CreateAnnouncementRequest) (*model.Announcement, error) {
	a, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("announcement not found")
	}
	a.Title = req.Title
	a.Content = req.Content
	a.Target = req.Target
	return a, s.repo.Update(a)
}
func (s *announcementService) Delete(id uuid.UUID) error { return s.repo.Delete(id) }

// ─── Analytics Service ────────────────────────────────────────────────────────

type AnalyticsService interface {
	GetDashboard() (map[string]interface{}, error)
	GetStudentProgress(studentID uuid.UUID) (map[string]interface{}, error)
	GetCourseStats(courseID uuid.UUID) (map[string]interface{}, error)
	GetTopStudents(limit int) ([]map[string]interface{}, error)
}

type analyticsService struct{ repo repository.AnalyticsRepository }

func NewAnalyticsService(repo repository.AnalyticsRepository) AnalyticsService {
	return &analyticsService{repo}
}

func (s *analyticsService) GetDashboard() (map[string]interface{}, error) {
	return s.repo.GetDashboardStats()
}
func (s *analyticsService) GetStudentProgress(studentID uuid.UUID) (map[string]interface{}, error) {
	return s.repo.GetStudentProgress(studentID)
}
func (s *analyticsService) GetCourseStats(courseID uuid.UUID) (map[string]interface{}, error) {
	return s.repo.GetCourseStats(courseID)
}
func (s *analyticsService) GetTopStudents(limit int) ([]map[string]interface{}, error) {
	return s.repo.GetTopStudents(limit)
}

// ─── Settings Service ─────────────────────────────────────────────────────────

type SettingsService interface {
	GetSchool() (*model.SchoolSettings, error)
	UpdateSchool(req UpdateSchoolRequest) (*model.SchoolSettings, error)
	GetActiveAcademicYear() (*model.AcademicYear, error)
	CreateAcademicYear(req CreateAcademicYearRequest) (*model.AcademicYear, error)
	UpdateAcademicYear(id uuid.UUID, req CreateAcademicYearRequest) (*model.AcademicYear, error)
	GetAcademicYears() ([]model.AcademicYear, error)
	GetSemesters() ([]model.Semester, error)
	CreateSemester(req CreateSemesterRequest) (*model.Semester, error)
}

type UpdateSchoolRequest struct {
	SchoolName    string `json:"school_name"`
	SchoolAddress string `json:"school_address"`
	SchoolPhone   string `json:"school_phone"`
	SchoolEmail   string `json:"school_email"`
	PrincipalName string `json:"principal_name"`
	Website       string `json:"website"`
}

type CreateAcademicYearRequest struct {
	Name      string    `json:"name" binding:"required"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	IsActive  bool      `json:"is_active"`
}

type CreateSemesterRequest struct {
	AcademicYearID uuid.UUID `json:"academic_year_id" binding:"required"`
	Name           string    `json:"name" binding:"required"`
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	IsActive       bool      `json:"is_active"`
}

type settingsService struct{ repo repository.SettingsRepository }

func NewSettingsService(repo repository.SettingsRepository) SettingsService {
	return &settingsService{repo}
}

func (s *settingsService) GetSchool() (*model.SchoolSettings, error) {
	return s.repo.GetSchoolSettings()
}
func (s *settingsService) UpdateSchool(req UpdateSchoolRequest) (*model.SchoolSettings, error) {
	settings, _ := s.repo.GetSchoolSettings()
	settings.SchoolName = req.SchoolName
	settings.SchoolAddress = req.SchoolAddress
	settings.SchoolPhone = req.SchoolPhone
	settings.SchoolEmail = req.SchoolEmail
	settings.PrincipalName = req.PrincipalName
	settings.Website = req.Website
	return settings, s.repo.SaveSchoolSettings(settings)
}
func (s *settingsService) GetActiveAcademicYear() (*model.AcademicYear, error) {
	return s.repo.GetActiveAcademicYear()
}
func (s *settingsService) CreateAcademicYear(req CreateAcademicYearRequest) (*model.AcademicYear, error) {
	a := &model.AcademicYear{Name: req.Name, StartDate: req.StartDate, EndDate: req.EndDate, IsActive: req.IsActive}
	return a, s.repo.CreateAcademicYear(a)
}
func (s *settingsService) UpdateAcademicYear(id uuid.UUID, req CreateAcademicYearRequest) (*model.AcademicYear, error) {
	a, err := s.repo.GetActiveAcademicYear()
	if err != nil {
		return nil, errors.New("academic year not found")
	}
	a.Name = req.Name
	a.IsActive = req.IsActive
	return a, s.repo.UpdateAcademicYear(a)
}
func (s *settingsService) GetAcademicYears() ([]model.AcademicYear, error) {
	return s.repo.FindAcademicYears()
}
func (s *settingsService) GetSemesters() ([]model.Semester, error) {
	return s.repo.GetSemesters()
}
func (s *settingsService) CreateSemester(req CreateSemesterRequest) (*model.Semester, error) {
	sem := &model.Semester{
		AcademicYearID: req.AcademicYearID, Name: req.Name,
		StartDate: req.StartDate, EndDate: req.EndDate, IsActive: req.IsActive,
	}
	return sem, s.repo.CreateSemester(sem)
}

// ─── File Service ─────────────────────────────────────────────────────────────

type FileService interface {
	Upload(file []byte, filename, fileType string, uploaderID uuid.UUID) (*model.File, error)
	GetByID(id uuid.UUID) (*model.File, error)
	Delete(id uuid.UUID) error
}

type fileService struct {
	repo repository.FileRepository
	cfg  *config.Config
}

func NewFileService(repo repository.FileRepository, cfg *config.Config) FileService {
	return &fileService{repo, cfg}
}

func (s *fileService) Upload(file []byte, filename, fileType string, uploaderID uuid.UUID) (*model.File, error) {
	// In production: upload to Cloudinary and get URL
	// For now, save locally or just record metadata
	f := &model.File{
		OriginalName: filename,
		URL:          "/uploads/" + filename,
		FileType:     fileType,
		Size:         int64(len(file)),
		UploadedBy:   uploaderID,
	}
	return f, s.repo.Create(f)
}

func (s *fileService) GetByID(id uuid.UUID) (*model.File, error) {
	return s.repo.FindByID(id)
}

func (s *fileService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
