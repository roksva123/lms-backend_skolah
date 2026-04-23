package model

import (
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ─── Base Model ───────────────────────────────────────────────────────────────

type Base struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

// ─── Enums ────────────────────────────────────────────────────────────────────

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleTeacher Role = "teacher"
	RoleStudent Role = "student"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusInactive UserStatus = "inactive"
)

type CourseStatus string

const (
	CourseStatusDraft     CourseStatus = "draft"
	CourseStatusPublished CourseStatus = "published"
	CourseStatusArchived  CourseStatus = "archived"
)

type SubmissionStatus string

const (
	SubmissionStatusSubmitted SubmissionStatus = "submitted"
	SubmissionStatusGraded    SubmissionStatus = "graded"
	SubmissionStatusLate      SubmissionStatus = "late"
)

type AttendanceStatus string

const (
	AttendancePresent AttendanceStatus = "present"
	AttendanceLate    AttendanceStatus = "late"
	AttendanceAbsent  AttendanceStatus = "absent"
	AttendanceSick    AttendanceStatus = "sick"
	AttendancePermit  AttendanceStatus = "permit"
)

type QuestionType string

const (
	QuestionMultipleChoice QuestionType = "multiple_choice"
	QuestionEssay          QuestionType = "essay"
	QuestionTrueFalse      QuestionType = "true_false"
)

// ─── User ─────────────────────────────────────────────────────────────────────

type User struct {
	Base
	Name          string     `gorm:"not null" json:"name"`
	Email         string     `gorm:"uniqueIndex;not null" json:"email"`
	Password      string     `gorm:"not null" json:"-"`
	Role          Role       `gorm:"type:varchar(20);default:student" json:"role"`
	Status        UserStatus `gorm:"type:varchar(20);default:active" json:"status"`
	Avatar        string     `json:"avatar"`
	Phone         string     `json:"phone"`
	Address       string     `json:"address"`
	DateOfBirth   *time.Time `json:"date_of_birth"`
	NIS           string     `gorm:"uniqueIndex" json:"nis"` // Nomor Induk Siswa
	NIP           string     `gorm:"uniqueIndex" json:"nip"` // Nomor Induk Pegawai (guru)
	ResetToken    string     `json:"-"`
	ResetTokenExp *time.Time `json:"-"`
}

func (u *User) HashPassword() error {
	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) == nil
}

// ─── RefreshToken ─────────────────────────────────────────────────────────────

type RefreshToken struct {
	Base
	UserID    uuid.UUID `gorm:"not null;index" json:"user_id"`
	Token     string    `gorm:"uniqueIndex;not null" json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `gorm:"foreignKey:UserID" json:"-"`
}

// ─── AcademicYear & Semester ──────────────────────────────────────────────────

type AcademicYear struct {
	Base
	Name      string    `gorm:"not null" json:"name"` // e.g. "2024/2025"
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	IsActive  bool      `gorm:"default:false" json:"is_active"`
}

type Semester struct {
	Base
	AcademicYearID uuid.UUID    `gorm:"not null" json:"academic_year_id"`
	Name           string       `gorm:"not null" json:"name"` // "Ganjil" / "Genap"
	StartDate      time.Time    `json:"start_date"`
	EndDate        time.Time    `json:"end_date"`
	IsActive       bool         `gorm:"default:false" json:"is_active"`
	AcademicYear   AcademicYear `gorm:"foreignKey:AcademicYearID" json:"academic_year,omitempty"`
}

// ─── Class ────────────────────────────────────────────────────────────────────

type Class struct {
	Base
	Name           string       `gorm:"not null" json:"name"` // e.g. "X IPA 1"
	Grade          string       `json:"grade"`                // "X", "XI", "XII"
	AcademicYearID uuid.UUID    `json:"academic_year_id"`
	Description    string       `json:"description"`
	AcademicYear   AcademicYear `gorm:"foreignKey:AcademicYearID" json:"academic_year,omitempty"`
	Students       []User       `gorm:"many2many:class_students" json:"students,omitempty"`
	Teachers       []User       `gorm:"many2many:class_teachers" json:"teachers,omitempty"`
}

// ─── Subject ──────────────────────────────────────────────────────────────────

type Subject struct {
	Base
	Name        string `gorm:"not null" json:"name"`
	Code        string `gorm:"uniqueIndex" json:"code"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// ─── Course ───────────────────────────────────────────────────────────────────

type Course struct {
	Base
	Title       string       `gorm:"not null" json:"title"`
	Description string       `json:"description"`
	Thumbnail   string       `json:"thumbnail"`
	Status      CourseStatus `gorm:"type:varchar(20);default:draft" json:"status"`
	SubjectID   uuid.UUID    `json:"subject_id"`
	TeacherID   uuid.UUID    `json:"teacher_id"`
	ClassID     *uuid.UUID   `json:"class_id"`
	Subject     Subject      `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	Teacher     User         `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	Class       *Class       `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	Students    []User       `gorm:"many2many:course_enrollments" json:"students,omitempty"`
	Modules     []Module     `gorm:"foreignKey:CourseID" json:"modules,omitempty"`
}

// ─── CourseEnrollment ─────────────────────────────────────────────────────────

type CourseEnrollment struct {
	UserID     uuid.UUID `gorm:"primaryKey" json:"user_id"`
	CourseID   uuid.UUID `gorm:"primaryKey" json:"course_id"`
	EnrolledAt time.Time `json:"enrolled_at"`
}

// ─── Module ───────────────────────────────────────────────────────────────────

type Module struct {
	Base
	CourseID    uuid.UUID `gorm:"not null;index" json:"course_id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	Order       int       `gorm:"default:0" json:"order"`
	Lessons     []Lesson  `gorm:"foreignKey:ModuleID" json:"lessons,omitempty"`
}

// ─── Lesson ───────────────────────────────────────────────────────────────────

type LessonType string

const (
	LessonTypeVideo    LessonType = "video"
	LessonTypeDocument LessonType = "document"
	LessonTypeText     LessonType = "text"
	LessonTypeLink     LessonType = "link"
)

type Lesson struct {
	Base
	ModuleID    uuid.UUID  `gorm:"not null;index" json:"module_id"`
	Title       string     `gorm:"not null" json:"title"`
	Content     string     `gorm:"type:text" json:"content"`
	Type        LessonType `gorm:"type:varchar(20)" json:"type"`
	FileURL     string     `json:"file_url"`
	Duration    int        `json:"duration"` // in minutes
	Order       int        `gorm:"default:0" json:"order"`
	IsPublished bool       `gorm:"default:false" json:"is_published"`
}

// ─── LessonProgress ───────────────────────────────────────────────────────────

type LessonProgress struct {
	UserID      uuid.UUID `gorm:"primaryKey" json:"user_id"`
	LessonID    uuid.UUID `gorm:"primaryKey" json:"lesson_id"`
	IsCompleted bool      `gorm:"default:false" json:"is_completed"`
	CompletedAt *time.Time `json:"completed_at"`
}

// ─── File ─────────────────────────────────────────────────────────────────────

type File struct {
	Base
	OriginalName string    `json:"original_name"`
	URL          string    `gorm:"not null" json:"url"`
	PublicID     string    `json:"public_id"` // Cloudinary ID
	FileType     string    `json:"file_type"`
	Size         int64     `json:"size"`
	UploadedBy   uuid.UUID `json:"uploaded_by"`
	User         User      `gorm:"foreignKey:UploadedBy" json:"-"`
}

// ─── Assignment ───────────────────────────────────────────────────────────────

type Assignment struct {
	Base
	CourseID    uuid.UUID  `gorm:"not null;index" json:"course_id"`
	Title       string     `gorm:"not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	DueDate     *time.Time `json:"due_date"`
	MaxScore    float64    `gorm:"default:100" json:"max_score"`
	FileURL     string     `json:"file_url"` // attachment
	Course      Course     `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

// ─── Submission ───────────────────────────────────────────────────────────────

type Submission struct {
	Base
	AssignmentID uuid.UUID        `gorm:"not null;index" json:"assignment_id"`
	StudentID    uuid.UUID        `gorm:"not null;index" json:"student_id"`
	Content      string           `gorm:"type:text" json:"content"`
	FileURL      string           `json:"file_url"`
	Score        *float64         `json:"score"`
	Feedback     string           `json:"feedback"`
	Status       SubmissionStatus `gorm:"type:varchar(20);default:submitted" json:"status"`
	SubmittedAt  time.Time        `json:"submitted_at"`
	GradedAt     *time.Time       `json:"graded_at"`
	GradedBy     *uuid.UUID       `json:"graded_by"`
	Assignment   Assignment       `gorm:"foreignKey:AssignmentID" json:"assignment,omitempty"`
	Student      User             `gorm:"foreignKey:StudentID" json:"student,omitempty"`
}

// ─── Quiz ─────────────────────────────────────────────────────────────────────

type Quiz struct {
	Base
	CourseID    uuid.UUID  `gorm:"not null;index" json:"course_id"`
	Title       string     `gorm:"not null" json:"title"`
	Description string     `json:"description"`
	TimeLimit   int        `json:"time_limit"` // in minutes
	MaxAttempts int        `gorm:"default:1" json:"max_attempts"`
	PassScore   float64    `gorm:"default:70" json:"pass_score"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	IsPublished bool       `gorm:"default:false" json:"is_published"`
	Questions   []Question `gorm:"foreignKey:QuizID" json:"questions,omitempty"`
	Course      Course     `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

// ─── Question ─────────────────────────────────────────────────────────────────

type Question struct {
	Base
	QuizID       uuid.UUID    `gorm:"not null;index" json:"quiz_id"`
	Text         string       `gorm:"type:text;not null" json:"text"`
	Type         QuestionType `gorm:"type:varchar(30)" json:"type"`
	Points       float64      `gorm:"default:10" json:"points"`
	Order        int          `gorm:"default:0" json:"order"`
	Options      []Option     `gorm:"foreignKey:QuestionID" json:"options,omitempty"`
	CorrectAnswer string      `json:"-"` // for essay or true/false
}

// ─── Option ───────────────────────────────────────────────────────────────────

type Option struct {
	Base
	QuestionID uuid.UUID `gorm:"not null;index" json:"question_id"`
	Text       string    `gorm:"not null" json:"text"`
	IsCorrect  bool      `gorm:"default:false" json:"-"`
}

// ─── QuizAttempt ──────────────────────────────────────────────────────────────

type QuizAttempt struct {
	Base
	QuizID      uuid.UUID  `gorm:"not null;index" json:"quiz_id"`
	StudentID   uuid.UUID  `gorm:"not null;index" json:"student_id"`
	Score       float64    `json:"score"`
	IsPassed    bool       `json:"is_passed"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	Answers     []Answer   `gorm:"foreignKey:AttemptID" json:"answers,omitempty"`
}

// ─── Answer ───────────────────────────────────────────────────────────────────

type Answer struct {
	Base
	AttemptID  uuid.UUID  `gorm:"not null;index" json:"attempt_id"`
	QuestionID uuid.UUID  `gorm:"not null" json:"question_id"`
	OptionID   *uuid.UUID `json:"option_id"`
	TextAnswer string     `json:"text_answer"`
	IsCorrect  bool       `json:"is_correct"`
	Points     float64    `json:"points"`
}

// ─── Grade ────────────────────────────────────────────────────────────────────

type Grade struct {
	Base
	StudentID  uuid.UUID `gorm:"not null;index" json:"student_id"`
	CourseID   uuid.UUID `gorm:"not null;index" json:"course_id"`
	SemesterID uuid.UUID `json:"semester_id"`
	Score      float64   `json:"score"`
	Note       string    `json:"note"`
	GradedBy   uuid.UUID `json:"graded_by"`
	Student    User      `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Course     Course    `gorm:"foreignKey:CourseID" json:"course,omitempty"`
}

// ─── Schedule ─────────────────────────────────────────────────────────────────

type Schedule struct {
	Base
	ClassID   uuid.UUID `gorm:"not null;index" json:"class_id"`
	SubjectID uuid.UUID `gorm:"not null" json:"subject_id"`
	TeacherID uuid.UUID `gorm:"not null" json:"teacher_id"`
	DayOfWeek int       `json:"day_of_week"` // 0=Sun, 1=Mon, ...
	StartTime string    `json:"start_time"`  // "08:00"
	EndTime   string    `json:"end_time"`    // "09:30"
	Room      string    `json:"room"`
	Class     Class     `gorm:"foreignKey:ClassID" json:"class,omitempty"`
	Subject   Subject   `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	Teacher   User      `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
}

// ─── Event ────────────────────────────────────────────────────────────────────

type Event struct {
	Base
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Location    string    `json:"location"`
	CreatedBy   uuid.UUID `json:"created_by"`
}

// ─── Attendance ───────────────────────────────────────────────────────────────

type Attendance struct {
	Base
	StudentID  uuid.UUID        `gorm:"not null;index" json:"student_id"`
	ClassID    uuid.UUID        `gorm:"not null;index" json:"class_id"`
	ScheduleID *uuid.UUID       `json:"schedule_id"`
	Date       time.Time        `json:"date"`
	Status     AttendanceStatus `gorm:"type:varchar(20)" json:"status"`
	Note       string           `json:"note"`
	RecordedBy uuid.UUID        `json:"recorded_by"`
	Student    User             `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	Class      Class            `gorm:"foreignKey:ClassID" json:"class,omitempty"`
}

// ─── Forum ────────────────────────────────────────────────────────────────────

type Forum struct {
	Base
	CourseID  uuid.UUID `gorm:"not null;index" json:"course_id"`
	AuthorID  uuid.UUID `gorm:"not null" json:"author_id"`
	Title     string    `gorm:"not null" json:"title"`
	Content   string    `gorm:"type:text" json:"content"`
	LikeCount int       `gorm:"default:0" json:"like_count"`
	Author    User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Comments  []Comment `gorm:"foreignKey:ForumID" json:"comments,omitempty"`
}

// ─── Comment ──────────────────────────────────────────────────────────────────

type Comment struct {
	Base
	ForumID  uuid.UUID `gorm:"not null;index" json:"forum_id"`
	AuthorID uuid.UUID `gorm:"not null" json:"author_id"`
	Content  string    `gorm:"type:text;not null" json:"content"`
	Author   User      `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
}

// ─── ForumLike ────────────────────────────────────────────────────────────────

type ForumLike struct {
	UserID    uuid.UUID `gorm:"primaryKey" json:"user_id"`
	ForumID   uuid.UUID `gorm:"primaryKey" json:"forum_id"`
	CreatedAt time.Time `json:"created_at"`
}

// ─── Notification ─────────────────────────────────────────────────────────────

type Notification struct {
	Base
	UserID  uuid.UUID `gorm:"not null;index" json:"user_id"`
	Title   string    `gorm:"not null" json:"title"`
	Message string    `gorm:"type:text" json:"message"`
	Type    string    `json:"type"` // info, warning, success, error
	IsRead  bool      `gorm:"default:false" json:"is_read"`
	Link    string    `json:"link"`
}

// ─── Announcement ─────────────────────────────────────────────────────────────

type Announcement struct {
	Base
	Title       string    `gorm:"not null" json:"title"`
	Content     string    `gorm:"type:text" json:"content"`
	Target      string    `json:"target"` // "all", "student", "teacher", "class:{id}"
	Priority    string    `gorm:"default:normal" json:"priority"`
	CreatedBy   uuid.UUID `json:"created_by"`
	PublishedAt *time.Time `json:"published_at"`
	Author      User      `gorm:"foreignKey:CreatedBy" json:"author,omitempty"`
}

// ─── SchoolSettings ───────────────────────────────────────────────────────────

type SchoolSettings struct {
	Base
	SchoolName    string `json:"school_name"`
	SchoolAddress string `json:"school_address"`
	SchoolPhone   string `json:"school_phone"`
	SchoolEmail   string `json:"school_email"`
	SchoolLogo    string `json:"school_logo"`
	Website       string `json:"website"`
	PrincipalName string `json:"principal_name"`
}

// ─── AutoMigrate & Seed ───────────────────────────────────────────────────────

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&RefreshToken{},
		&AcademicYear{},
		&Semester{},
		&Class{},
		&Subject{},
		&Course{},
		&CourseEnrollment{},
		&Module{},
		&Lesson{},
		&LessonProgress{},
		&File{},
		&Assignment{},
		&Submission{},
		&Quiz{},
		&Question{},
		&Option{},
		&QuizAttempt{},
		&Answer{},
		&Grade{},
		&Schedule{},
		&Event{},
		&Attendance{},
		&Forum{},
		&Comment{},
		&ForumLike{},
		&Notification{},
		&Announcement{},
		&SchoolSettings{},
	)
}

func SeedAdmin(db *gorm.DB) {
	var count int64
	db.Model(&User{}).Where("role = ?", RoleAdmin).Count(&count)
	if count > 0 {
		return
	}

	admin := &User{
		Name:   "Administrator",
		Email:  "admin@school.com",
		Password: "Admin@123",
		Role:   RoleAdmin,
		Status: UserStatusActive,
	}
	if err := admin.HashPassword(); err != nil {
		log.Println("Failed to hash admin password:", err)
		return
	}
	if err := db.Create(admin).Error; err != nil {
		log.Println("Failed to seed admin:", err)
		return
	}
	log.Println("✅ Admin seeded: admin@school.com / Admin@123")
}
