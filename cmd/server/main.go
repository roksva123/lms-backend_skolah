package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"lms-backend/config"
	"lms-backend/internal/handler"
	"lms-backend/internal/middleware"
	"lms-backend/internal/model"
	"lms-backend/internal/repository"
	"lms-backend/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate: %v", err)
	}
	log.Println("Database migrated successfully")
	model.SeedAdmin(db)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	allowedOrigins := strings.Split(cfg.AllowedOrigins, ",")
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Repositories
	userRepo       := repository.NewUserRepository(db)
	classRepo      := repository.NewClassRepository(db)
	subjectRepo    := repository.NewSubjectRepository(db)
	courseRepo     := repository.NewCourseRepository(db)
	moduleRepo     := repository.NewModuleRepository(db)
	lessonRepo     := repository.NewLessonRepository(db)
	assignmentRepo := repository.NewAssignmentRepository(db)
	quizRepo       := repository.NewQuizRepository(db)
	gradeRepo      := repository.NewGradeRepository(db)
	scheduleRepo   := repository.NewScheduleRepository(db)
	attendanceRepo := repository.NewAttendanceRepository(db)
	forumRepo      := repository.NewForumRepository(db)
	notifRepo      := repository.NewNotificationRepository(db)
	announcementRepo := repository.NewAnnouncementRepository(db)
	analyticsRepo  := repository.NewAnalyticsRepository(db)
	settingsRepo   := repository.NewSettingsRepository(db)
	fileRepo       := repository.NewFileRepository(db)

	// Services
	authSvc         := service.NewAuthService(userRepo, cfg)
	userSvc         := service.NewUserService(userRepo)
	classSvc        := service.NewClassService(classRepo, userRepo)
	subjectSvc      := service.NewSubjectService(subjectRepo)
	courseSvc       := service.NewCourseService(courseRepo, userRepo)
	moduleSvc       := service.NewModuleService(moduleRepo, lessonRepo)
	assignmentSvc   := service.NewAssignmentService(assignmentRepo)
	quizSvc         := service.NewQuizService(quizRepo)
	gradeSvc        := service.NewGradeService(gradeRepo)
	scheduleSvc     := service.NewScheduleService(scheduleRepo)
	attendanceSvc   := service.NewAttendanceService(attendanceRepo)
	forumSvc        := service.NewForumService(forumRepo)
	notifSvc        := service.NewNotificationService(notifRepo)
	announcementSvc := service.NewAnnouncementService(announcementRepo)
	analyticsSvc    := service.NewAnalyticsService(analyticsRepo)
	settingsSvc     := service.NewSettingsService(settingsRepo)
	fileSvc         := service.NewFileService(fileRepo, cfg)

	// Handlers
	authH         := handler.NewAuthHandler(authSvc)
	userH         := handler.NewUserHandler(userSvc)
	classH        := handler.NewClassHandler(classSvc)
	subjectH      := handler.NewSubjectHandler(subjectSvc)
	courseH       := handler.NewCourseHandler(courseSvc)
	moduleH       := handler.NewModuleHandler(moduleSvc)
	assignmentH   := handler.NewAssignmentHandler(assignmentSvc)
	quizH         := handler.NewQuizHandler(quizSvc)
	gradeH        := handler.NewGradeHandler(gradeSvc)
	scheduleH     := handler.NewScheduleHandler(scheduleSvc)
	attendanceH   := handler.NewAttendanceHandler(attendanceSvc)
	forumH        := handler.NewForumHandler(forumSvc)
	notifH        := handler.NewNotificationHandler(notifSvc)
	announcementH := handler.NewAnnouncementHandler(announcementSvc)
	analyticsH    := handler.NewAnalyticsHandler(analyticsSvc)
	settingsH     := handler.NewSettingsHandler(settingsSvc)
	fileH         := handler.NewFileHandler(fileSvc)

	authMw := middleware.NewAuthMiddleware(cfg)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now()})
	})

	api := r.Group("/api/v1")
	handler.RegisterRoutes(api, authMw,
		authH, userH, classH, subjectH, courseH, moduleH,
		assignmentH, quizH, gradeH, scheduleH, attendanceH,
		forumH, notifH, announcementH, analyticsH, settingsH, fileH,
	)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Printf("🚀 LMS Backend running on port %s (env: %s)", cfg.AppPort, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}
