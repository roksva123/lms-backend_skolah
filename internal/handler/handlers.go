package handler

import (
	"net/http"

	"lms-backend/internal/middleware"
	"lms-backend/internal/model"
	"lms-backend/internal/service"
	"lms-backend/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ─── Auth Handler ─────────────────────────────────────────────────────────────

type AuthHandler struct{ svc service.AuthService }

func NewAuthHandler(svc service.AuthService) *AuthHandler { return &AuthHandler{svc} }

func (h *AuthHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	user, err := h.svc.Register(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.CreatedResponse(c, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	tokens, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}
	utils.SuccessResponse(c, tokens)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	c.ShouldBindJSON(&req)
	h.svc.Logout(req.RefreshToken)
	utils.SuccessMessageResponse(c, "Logged out successfully")
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	tokens, err := h.svc.RefreshToken(req.RefreshToken)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, err.Error())
		return
	}
	utils.SuccessResponse(c, tokens)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	h.svc.ForgotPassword(req.Email)
	utils.SuccessMessageResponse(c, "If email exists, reset instructions have been sent")
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.ResetPassword(req.Token, req.Password); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Password reset successfully")
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.ChangePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Password changed successfully")
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	c.Set("_me_id", userID.String())
	utils.SuccessResponse(c, gin.H{"user_id": userID, "role": utils.GetUserRole(c)})
}

// ─── User Handler ─────────────────────────────────────────────────────────────

type UserHandler struct{ svc service.UserService }

func NewUserHandler(svc service.UserService) *UserHandler { return &UserHandler{svc} }

func (h *UserHandler) GetAll(c *gin.Context) {
	page, limit, _ := utils.GetPaginationParams(c)
	search := c.Query("search")
	users, total, err := h.svc.GetAll(search, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, users, total, page, limit)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}
	user, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}
	utils.SuccessResponse(c, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}
	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	user, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, user)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := h.svc.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "User deleted")
}

func (h *UserHandler) UpdateRole(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateRole(id, model.Role(req.Role)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Role updated")
}

func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateStatus(id, model.UserStatus(req.Status)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Status updated")
}

func (h *UserHandler) UploadAvatar(c *gin.Context) {
	utils.SuccessMessageResponse(c, "Avatar upload endpoint - implement with multipart")
}

func (h *UserHandler) GetActivity(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{"activities": []interface{}{}})
}

// ─── Class Handler ────────────────────────────────────────────────────────────

type ClassHandler struct{ svc service.ClassService }

func NewClassHandler(svc service.ClassService) *ClassHandler { return &ClassHandler{svc} }

func (h *ClassHandler) Create(c *gin.Context) {
	var req service.CreateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	class, err := h.svc.Create(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, class)
}

func (h *ClassHandler) GetAll(c *gin.Context) {
	page, limit, _ := utils.GetPaginationParams(c)
	classes, total, err := h.svc.GetAll(page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, classes, total, page, limit)
}

func (h *ClassHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid ID")
		return
	}
	class, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Class not found")
		return
	}
	utils.SuccessResponse(c, class)
}

func (h *ClassHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	class, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, class)
}

func (h *ClassHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.svc.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Class deleted")
}

func (h *ClassHandler) GetStudents(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	students, err := h.svc.GetStudents(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, students)
}

func (h *ClassHandler) AddStudent(c *gin.Context) {
	classID, _ := uuid.Parse(c.Param("id"))
	var req struct {
		StudentID uuid.UUID `json:"student_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddStudent(classID, req.StudentID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Student added to class")
}

func (h *ClassHandler) RemoveStudent(c *gin.Context) {
	classID, _ := uuid.Parse(c.Param("id"))
	studentID, _ := uuid.Parse(c.Param("studentId"))
	if err := h.svc.RemoveStudent(classID, studentID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Student removed from class")
}

func (h *ClassHandler) GetTeachers(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	teachers, err := h.svc.GetTeachers(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, teachers)
}

func (h *ClassHandler) AddTeacher(c *gin.Context) {
	classID, _ := uuid.Parse(c.Param("id"))
	var req struct {
		TeacherID uuid.UUID `json:"teacher_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddTeacher(classID, req.TeacherID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Teacher added to class")
}

func (h *ClassHandler) RemoveTeacher(c *gin.Context) {
	classID, _ := uuid.Parse(c.Param("id"))
	teacherID, _ := uuid.Parse(c.Param("teacherId"))
	if err := h.svc.RemoveTeacher(classID, teacherID); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Teacher removed from class")
}

// ─── Subject Handler ──────────────────────────────────────────────────────────

type SubjectHandler struct{ svc service.SubjectService }

func NewSubjectHandler(svc service.SubjectService) *SubjectHandler { return &SubjectHandler{svc} }

func (h *SubjectHandler) Create(c *gin.Context) {
	var req service.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	sub, err := h.svc.Create(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, sub)
}

func (h *SubjectHandler) GetAll(c *gin.Context) {
	page, limit, _ := utils.GetPaginationParams(c)
	subjects, total, err := h.svc.GetAll(page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, subjects, total, page, limit)
}

func (h *SubjectHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	sub, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Subject not found")
		return
	}
	utils.SuccessResponse(c, sub)
}

func (h *SubjectHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	sub, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, sub)
}

func (h *SubjectHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	if err := h.svc.Delete(id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Subject deleted")
}

// ─── Course Handler ───────────────────────────────────────────────────────────

type CourseHandler struct{ svc service.CourseService }

func NewCourseHandler(svc service.CourseService) *CourseHandler { return &CourseHandler{svc} }

func (h *CourseHandler) Create(c *gin.Context) {
	teacherID, _ := utils.GetUserID(c)
	var req service.CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	course, err := h.svc.Create(req, teacherID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, course)
}

func (h *CourseHandler) GetAll(c *gin.Context) {
	page, limit, _ := utils.GetPaginationParams(c)
	search := c.Query("search")
	courses, total, err := h.svc.GetAll(search, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, courses, total, page, limit)
}

func (h *CourseHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	course, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Course not found")
		return
	}
	utils.SuccessResponse(c, course)
}

func (h *CourseHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateCourseRequest
	c.ShouldBindJSON(&req)
	course, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, course)
}

func (h *CourseHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Course deleted")
}

func (h *CourseHandler) Publish(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Publish bool `json:"publish"`
	}
	c.ShouldBindJSON(&req)
	h.svc.Publish(id, req.Publish)
	utils.SuccessMessageResponse(c, "Course status updated")
}

func (h *CourseHandler) Enroll(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("id"))
	studentID, _ := utils.GetUserID(c)
	if err := h.svc.Enroll(courseID, studentID); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessMessageResponse(c, "Enrolled successfully")
}

func (h *CourseHandler) Unenroll(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("id"))
	studentID, _ := utils.GetUserID(c)
	h.svc.Unenroll(courseID, studentID)
	utils.SuccessMessageResponse(c, "Unenrolled successfully")
}

func (h *CourseHandler) GetStudents(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("id"))
	students, err := h.svc.GetStudents(courseID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, students)
}

func (h *CourseHandler) UploadThumbnail(c *gin.Context) {
	utils.SuccessMessageResponse(c, "Thumbnail upload - implement with multipart")
}

// ─── Module Handler ───────────────────────────────────────────────────────────

type ModuleHandler struct{ svc service.ModuleService }

func NewModuleHandler(svc service.ModuleService) *ModuleHandler { return &ModuleHandler{svc} }

func (h *ModuleHandler) CreateModule(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	var req service.CreateModuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	m, err := h.svc.CreateModule(courseID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, m)
}

func (h *ModuleHandler) GetModules(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	modules, err := h.svc.GetModules(courseID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, modules)
}

func (h *ModuleHandler) GetModuleByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	m, err := h.svc.GetModuleByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Module not found")
		return
	}
	utils.SuccessResponse(c, m)
}

func (h *ModuleHandler) UpdateModule(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateModuleRequest
	c.ShouldBindJSON(&req)
	m, err := h.svc.UpdateModule(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, m)
}

func (h *ModuleHandler) DeleteModule(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.DeleteModule(id)
	utils.SuccessMessageResponse(c, "Module deleted")
}

func (h *ModuleHandler) ReorderModules(c *gin.Context) {
	utils.SuccessMessageResponse(c, "Modules reordered")
}

func (h *ModuleHandler) CreateLesson(c *gin.Context) {
	moduleID, _ := uuid.Parse(c.Param("moduleId"))
	var req service.CreateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	l, err := h.svc.CreateLesson(moduleID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, l)
}

func (h *ModuleHandler) GetLessons(c *gin.Context) {
	moduleID, _ := uuid.Parse(c.Param("moduleId"))
	lessons, err := h.svc.GetLessons(moduleID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, lessons)
}

func (h *ModuleHandler) GetLessonByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	l, err := h.svc.GetLessonByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Lesson not found")
		return
	}
	utils.SuccessResponse(c, l)
}

func (h *ModuleHandler) UpdateLesson(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateLessonRequest
	c.ShouldBindJSON(&req)
	l, err := h.svc.UpdateLesson(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, l)
}

func (h *ModuleHandler) DeleteLesson(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.DeleteLesson(id)
	utils.SuccessMessageResponse(c, "Lesson deleted")
}

func (h *ModuleHandler) ReorderLessons(c *gin.Context) {
	utils.SuccessMessageResponse(c, "Lessons reordered")
}

func (h *ModuleHandler) MarkLessonComplete(c *gin.Context) {
	lessonID, _ := uuid.Parse(c.Param("id"))
	userID, _ := utils.GetUserID(c)
	h.svc.MarkLessonComplete(userID, lessonID)
	utils.SuccessMessageResponse(c, "Lesson marked as complete")
}

// ─── Assignment Handler ───────────────────────────────────────────────────────

type AssignmentHandler struct{ svc service.AssignmentService }

func NewAssignmentHandler(svc service.AssignmentService) *AssignmentHandler {
	return &AssignmentHandler{svc}
}

func (h *AssignmentHandler) Create(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	var req service.CreateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	a, err := h.svc.Create(courseID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, a)
}

func (h *AssignmentHandler) GetByCourse(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	page, limit, _ := utils.GetPaginationParams(c)
	assignments, total, err := h.svc.GetByCourse(courseID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, assignments, total, page, limit)
}

func (h *AssignmentHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	a, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Assignment not found")
		return
	}
	utils.SuccessResponse(c, a)
}

func (h *AssignmentHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateAssignmentRequest
	c.ShouldBindJSON(&req)
	a, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, a)
}

func (h *AssignmentHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Assignment deleted")
}

func (h *AssignmentHandler) Submit(c *gin.Context) {
	assignmentID, _ := uuid.Parse(c.Param("id"))
	studentID, _ := utils.GetUserID(c)
	var req service.SubmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	sub, err := h.svc.Submit(assignmentID, studentID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.CreatedResponse(c, sub)
}

func (h *AssignmentHandler) GetSubmissions(c *gin.Context) {
	assignmentID, _ := uuid.Parse(c.Param("id"))
	page, limit, _ := utils.GetPaginationParams(c)
	subs, total, err := h.svc.GetSubmissions(assignmentID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, subs, total, page, limit)
}

func (h *AssignmentHandler) GetSubmissionByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	sub, err := h.svc.GetSubmissionByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Submission not found")
		return
	}
	utils.SuccessResponse(c, sub)
}

func (h *AssignmentHandler) Grade(c *gin.Context) {
	submissionID, _ := uuid.Parse(c.Param("id"))
	graderID, _ := utils.GetUserID(c)
	var req struct {
		Score    float64 `json:"score"`
		Feedback string  `json:"feedback"`
	}
	c.ShouldBindJSON(&req)
	sub, err := h.svc.Grade(submissionID, graderID, req.Score, req.Feedback)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, sub)
}

func (h *AssignmentHandler) GetUserSubmissions(c *gin.Context) {
	userID, _ := uuid.Parse(c.Param("userId"))
	page, limit, _ := utils.GetPaginationParams(c)
	subs, total, err := h.svc.GetUserSubmissions(userID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, subs, total, page, limit)
}

// ─── Quiz Handler ─────────────────────────────────────────────────────────────

type QuizHandler struct{ svc service.QuizService }

func NewQuizHandler(svc service.QuizService) *QuizHandler { return &QuizHandler{svc} }

func (h *QuizHandler) Create(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	var req service.CreateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	q, err := h.svc.Create(courseID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, q)
}

func (h *QuizHandler) GetByCourse(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	page, limit, _ := utils.GetPaginationParams(c)
	quizzes, total, err := h.svc.GetByCourse(courseID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, quizzes, total, page, limit)
}

func (h *QuizHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	q, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Quiz not found")
		return
	}
	utils.SuccessResponse(c, q)
}

func (h *QuizHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateQuizRequest
	c.ShouldBindJSON(&req)
	q, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, q)
}

func (h *QuizHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Quiz deleted")
}

func (h *QuizHandler) AddQuestion(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	var req service.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	q, err := h.svc.AddQuestion(quizID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, q)
}

func (h *QuizHandler) UpdateQuestion(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateQuestionRequest
	c.ShouldBindJSON(&req)
	q, err := h.svc.UpdateQuestion(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, q)
}

func (h *QuizHandler) DeleteQuestion(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.DeleteQuestion(id)
	utils.SuccessMessageResponse(c, "Question deleted")
}

func (h *QuizHandler) StartAttempt(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	studentID, _ := utils.GetUserID(c)
	a, err := h.svc.StartAttempt(quizID, studentID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.CreatedResponse(c, a)
}

func (h *QuizHandler) SubmitAttempt(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Answers []service.AnswerRequest `json:"answers"`
	}
	c.ShouldBindJSON(&req)
	result, err := h.svc.SubmitAttempt(quizID, req.Answers)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, result)
}

func (h *QuizHandler) GetResults(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	page, limit, _ := utils.GetPaginationParams(c)
	results, total, err := h.svc.GetResults(quizID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, results, total, page, limit)
}

func (h *QuizHandler) GetLeaderboard(c *gin.Context) {
	quizID, _ := uuid.Parse(c.Param("id"))
	page, limit, _ := utils.GetPaginationParams(c)
	results, total, _ := h.svc.GetResults(quizID, page, limit)
	utils.PaginateResponse(c, results, total, page, limit)
}

// ─── Grade Handler ────────────────────────────────────────────────────────────

type GradeHandler struct{ svc service.GradeService }

func NewGradeHandler(svc service.GradeService) *GradeHandler { return &GradeHandler{svc} }

func (h *GradeHandler) Create(c *gin.Context) {
	graderID, _ := utils.GetUserID(c)
	var req service.CreateGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	g, err := h.svc.Create(req, graderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, g)
}

func (h *GradeHandler) GetByStudent(c *gin.Context) {
	studentID, _ := uuid.Parse(c.Param("studentId"))
	page, limit, _ := utils.GetPaginationParams(c)
	grades, total, err := h.svc.GetByStudent(studentID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, grades, total, page, limit)
}

func (h *GradeHandler) GetByCourse(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	page, limit, _ := utils.GetPaginationParams(c)
	grades, total, err := h.svc.GetByCourse(courseID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, grades, total, page, limit)
}

func (h *GradeHandler) GetByClass(c *gin.Context) {
	classID, _ := uuid.Parse(c.Param("classId"))
	grades, err := h.svc.GetByClass(classID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, grades)
}

func (h *GradeHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Score float64 `json:"score"`
		Note  string  `json:"note"`
	}
	c.ShouldBindJSON(&req)
	g, err := h.svc.Update(id, req.Score, req.Note)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, g)
}

func (h *GradeHandler) GetReportCard(c *gin.Context) {
	studentID, _ := uuid.Parse(c.Param("studentId"))
	grades, _, _ := h.svc.GetByStudent(studentID, 1, 100)
	utils.SuccessResponse(c, gin.H{"student_id": studentID, "grades": grades})
}

// ─── Schedule Handler ─────────────────────────────────────────────────────────

type ScheduleHandler struct{ svc service.ScheduleService }

func NewScheduleHandler(svc service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{svc}
}

func (h *ScheduleHandler) Create(c *gin.Context) {
	var req service.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	s, err := h.svc.Create(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, s)
}

func (h *ScheduleHandler) GetAll(c *gin.Context) {
	page, limit, _ := utils.GetPaginationParams(c)
	var classID, teacherID *uuid.UUID
	if cid := c.Query("class_id"); cid != "" {
		id, _ := uuid.Parse(cid)
		classID = &id
	}
	if tid := c.Query("teacher_id"); tid != "" {
		id, _ := uuid.Parse(tid)
		teacherID = &id
	}
	schedules, total, err := h.svc.GetAll(classID, teacherID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, schedules, total, page, limit)
}

func (h *ScheduleHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	s, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Schedule not found")
		return
	}
	utils.SuccessResponse(c, s)
}

func (h *ScheduleHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateScheduleRequest
	c.ShouldBindJSON(&req)
	s, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, s)
}

func (h *ScheduleHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Schedule deleted")
}

func (h *ScheduleHandler) CreateEvent(c *gin.Context) {
	createdBy, _ := utils.GetUserID(c)
	var req service.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	e, err := h.svc.CreateEvent(req, createdBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, e)
}

func (h *ScheduleHandler) GetEvents(c *gin.Context) {
	page, limit, _ := utils.GetPaginationParams(c)
	events, total, err := h.svc.GetEvents(page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, events, total, page, limit)
}

func (h *ScheduleHandler) UpdateEvent(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateEventRequest
	c.ShouldBindJSON(&req)
	e, err := h.svc.UpdateEvent(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, e)
}

func (h *ScheduleHandler) DeleteEvent(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.DeleteEvent(id)
	utils.SuccessMessageResponse(c, "Event deleted")
}

// ─── Attendance Handler ───────────────────────────────────────────────────────

type AttendanceHandler struct{ svc service.AttendanceService }

func NewAttendanceHandler(svc service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{svc}
}

func (h *AttendanceHandler) Record(c *gin.Context) {
	recordedBy, _ := utils.GetUserID(c)
	var req service.CreateAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	a, err := h.svc.Record(req, recordedBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, a)
}

func (h *AttendanceHandler) GetByClass(c *gin.Context) {
	classID, _ := uuid.Parse(c.Param("classId"))
	page, limit, _ := utils.GetPaginationParams(c)
	records, total, err := h.svc.GetByClass(classID, nil, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, records, total, page, limit)
}

func (h *AttendanceHandler) GetByStudent(c *gin.Context) {
	studentID, _ := uuid.Parse(c.Param("studentId"))
	page, limit, _ := utils.GetPaginationParams(c)
	records, total, err := h.svc.GetByStudent(studentID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, records, total, page, limit)
}

func (h *AttendanceHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	c.ShouldBindJSON(&req)
	a, err := h.svc.Update(id, model.AttendanceStatus(req.Status), req.Note)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, a)
}

func (h *AttendanceHandler) GetReport(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{"report": "attendance report export endpoint"})
}

// ─── Forum Handler ────────────────────────────────────────────────────────────

type ForumHandler struct{ svc service.ForumService }

func NewForumHandler(svc service.ForumService) *ForumHandler { return &ForumHandler{svc} }

func (h *ForumHandler) Create(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	authorID, _ := utils.GetUserID(c)
	var req service.CreateForumRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	f, err := h.svc.Create(courseID, authorID, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, f)
}

func (h *ForumHandler) GetByCourse(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("courseId"))
	page, limit, _ := utils.GetPaginationParams(c)
	forums, total, err := h.svc.GetByCourse(courseID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, forums, total, page, limit)
}

func (h *ForumHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	f, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Forum not found")
		return
	}
	utils.SuccessResponse(c, f)
}

func (h *ForumHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateForumRequest
	c.ShouldBindJSON(&req)
	f, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, f)
}

func (h *ForumHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Forum deleted")
}

func (h *ForumHandler) AddComment(c *gin.Context) {
	forumID, _ := uuid.Parse(c.Param("id"))
	authorID, _ := utils.GetUserID(c)
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	com, err := h.svc.AddComment(forumID, authorID, req.Content)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, com)
}

func (h *ForumHandler) UpdateComment(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req struct {
		Content string `json:"content"`
	}
	c.ShouldBindJSON(&req)
	com, err := h.svc.UpdateComment(id, req.Content)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, com)
}

func (h *ForumHandler) DeleteComment(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.DeleteComment(id)
	utils.SuccessMessageResponse(c, "Comment deleted")
}

func (h *ForumHandler) ToggleLike(c *gin.Context) {
	forumID, _ := uuid.Parse(c.Param("id"))
	userID, _ := utils.GetUserID(c)
	liked, _ := h.svc.ToggleLike(userID, forumID)
	utils.SuccessResponse(c, gin.H{"liked": liked})
}

// ─── Notification Handler ─────────────────────────────────────────────────────

type NotificationHandler struct{ svc service.NotificationService }

func NewNotificationHandler(svc service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc}
}

func (h *NotificationHandler) GetAll(c *gin.Context) {
	userID, _ := utils.GetUserID(c)
	page, limit, _ := utils.GetPaginationParams(c)
	notifs, total, err := h.svc.GetByUser(userID, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, notifs, total, page, limit)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.MarkRead(id)
	utils.SuccessMessageResponse(c, "Marked as read")
}

func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID, _ := utils.GetUserID(c)
	h.svc.MarkAllRead(userID)
	utils.SuccessMessageResponse(c, "All marked as read")
}

func (h *NotificationHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Notification deleted")
}

func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	userID, _ := utils.GetUserID(c)
	count := h.svc.CountUnread(userID)
	utils.SuccessResponse(c, gin.H{"unread_count": count})
}

// ─── Announcement Handler ─────────────────────────────────────────────────────

type AnnouncementHandler struct{ svc service.AnnouncementService }

func NewAnnouncementHandler(svc service.AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{svc}
}

func (h *AnnouncementHandler) Create(c *gin.Context) {
	authorID, _ := utils.GetUserID(c)
	var req service.CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	a, err := h.svc.Create(req, authorID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, a)
}

func (h *AnnouncementHandler) GetAll(c *gin.Context) {
	target := c.Query("target")
	page, limit, _ := utils.GetPaginationParams(c)
	announcements, total, err := h.svc.GetAll(target, page, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.PaginateResponse(c, announcements, total, page, limit)
}

func (h *AnnouncementHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	a, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Announcement not found")
		return
	}
	utils.SuccessResponse(c, a)
}

func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateAnnouncementRequest
	c.ShouldBindJSON(&req)
	a, err := h.svc.Update(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, a)
}

func (h *AnnouncementHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "Announcement deleted")
}

// ─── Analytics Handler ────────────────────────────────────────────────────────

type AnalyticsHandler struct{ svc service.AnalyticsService }

func NewAnalyticsHandler(svc service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc}
}

func (h *AnalyticsHandler) Dashboard(c *gin.Context) {
	data, err := h.svc.GetDashboard()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, data)
}

func (h *AnalyticsHandler) StudentProgress(c *gin.Context) {
	studentID, _ := uuid.Parse(c.Param("id"))
	data, err := h.svc.GetStudentProgress(studentID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, data)
}

func (h *AnalyticsHandler) CourseStats(c *gin.Context) {
	courseID, _ := uuid.Parse(c.Param("id"))
	data, err := h.svc.GetCourseStats(courseID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, data)
}

func (h *AnalyticsHandler) ClassPerformance(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{"class_id": c.Param("id"), "performance": gin.H{}})
}

func (h *AnalyticsHandler) AttendanceSummary(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{"summary": gin.H{}})
}

func (h *AnalyticsHandler) TopStudents(c *gin.Context) {
	students, err := h.svc.GetTopStudents(10)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, students)
}

func (h *AnalyticsHandler) Export(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{"message": "Export endpoint - implement CSV/PDF generation"})
}

// ─── Settings Handler ─────────────────────────────────────────────────────────

type SettingsHandler struct{ svc service.SettingsService }

func NewSettingsHandler(svc service.SettingsService) *SettingsHandler {
	return &SettingsHandler{svc}
}

func (h *SettingsHandler) GetSchool(c *gin.Context) {
	s, err := h.svc.GetSchool()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, s)
}

func (h *SettingsHandler) UpdateSchool(c *gin.Context) {
	var req service.UpdateSchoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	s, err := h.svc.UpdateSchool(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, s)
}

func (h *SettingsHandler) GetActiveAcademicYear(c *gin.Context) {
	year, err := h.svc.GetActiveAcademicYear()
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "No active academic year")
		return
	}
	utils.SuccessResponse(c, year)
}

func (h *SettingsHandler) CreateAcademicYear(c *gin.Context) {
	var req service.CreateAcademicYearRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	year, err := h.svc.CreateAcademicYear(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, year)
}

func (h *SettingsHandler) UpdateAcademicYear(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	var req service.CreateAcademicYearRequest
	c.ShouldBindJSON(&req)
	year, err := h.svc.UpdateAcademicYear(id, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessResponse(c, year)
}

func (h *SettingsHandler) GetAcademicYears(c *gin.Context) {
	years, err := h.svc.GetAcademicYears()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, years)
}

func (h *SettingsHandler) GetSemesters(c *gin.Context) {
	semesters, err := h.svc.GetSemesters()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, semesters)
}

func (h *SettingsHandler) CreateSemester(c *gin.Context) {
	var req service.CreateSemesterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	s, err := h.svc.CreateSemester(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, s)
}

// ─── File Handler ─────────────────────────────────────────────────────────────

type FileHandler struct{ svc service.FileService }

func NewFileHandler(svc service.FileService) *FileHandler { return &FileHandler{svc} }

func (h *FileHandler) UploadFile(c *gin.Context) {
	uploaderID, _ := utils.GetUserID(c)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "No file uploaded")
		return
	}
	defer file.Close()
	buf := make([]byte, header.Size)
	file.Read(buf)
	f, err := h.svc.Upload(buf, header.Filename, header.Header.Get("Content-Type"), uploaderID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.CreatedResponse(c, f)
}

func (h *FileHandler) UploadVideo(c *gin.Context) {
	h.UploadFile(c)
}

func (h *FileHandler) UploadImage(c *gin.Context) {
	h.UploadFile(c)
}

func (h *FileHandler) GetByID(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	f, err := h.svc.GetByID(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "File not found")
		return
	}
	utils.SuccessResponse(c, f)
}

func (h *FileHandler) Delete(c *gin.Context) {
	id, _ := uuid.Parse(c.Param("id"))
	h.svc.Delete(id)
	utils.SuccessMessageResponse(c, "File deleted")
}

// ─── Type aliases to avoid import cycle ──────────────────────────────────────


// ─── Route Registration ───────────────────────────────────────────────────────

func RegisterRoutes(
	api *gin.RouterGroup,
	auth *middleware.AuthMiddleware,
	authH *AuthHandler,
	userH *UserHandler,
	classH *ClassHandler,
	subjectH *SubjectHandler,
	courseH *CourseHandler,
	moduleH *ModuleHandler,
	assignmentH *AssignmentHandler,
	quizH *QuizHandler,
	gradeH *GradeHandler,
	scheduleH *ScheduleHandler,
	attendanceH *AttendanceHandler,
	forumH *ForumHandler,
	notifH *NotificationHandler,
	announcementH *AnnouncementHandler,
	analyticsH *AnalyticsHandler,
	settingsH *SettingsHandler,
	fileH *FileHandler,
) {
	// Auth
	a := api.Group("/auth")
	{
		a.POST("/register", authH.Register)
		a.POST("/login", authH.Login)
		a.POST("/logout", auth.Required(), authH.Logout)
		a.POST("/refresh-token", authH.RefreshToken)
		a.POST("/forgot-password", authH.ForgotPassword)
		a.POST("/reset-password", authH.ResetPassword)
		a.POST("/change-password", auth.Required(), authH.ChangePassword)
		a.GET("/me", auth.Required(), authH.Me)
	}

	// Users
	u := api.Group("/users", auth.Required())
	{
		u.GET("", auth.RequireRoles("admin"), userH.GetAll)
		u.GET("/:id", userH.GetByID)
		u.PUT("/:id", userH.Update)
		u.DELETE("/:id", auth.RequireRoles("admin"), userH.Delete)
		u.PATCH("/:id/role", auth.RequireRoles("admin"), userH.UpdateRole)
		u.PATCH("/:id/status", auth.RequireRoles("admin"), userH.UpdateStatus)
		u.POST("/:id/avatar", userH.UploadAvatar)
		u.GET("/:id/activity", userH.GetActivity)
		u.GET("/:userId/submissions", assignmentH.GetUserSubmissions)
	}

	// Classes
	cl := api.Group("/classes", auth.Required())
	{
		cl.GET("", classH.GetAll)
		cl.POST("", auth.RequireRoles("admin", "teacher"), classH.Create)
		cl.GET("/:id", classH.GetByID)
		cl.PUT("/:id", auth.RequireRoles("admin", "teacher"), classH.Update)
		cl.DELETE("/:id", auth.RequireRoles("admin"), classH.Delete)
		cl.GET("/:id/students", classH.GetStudents)
		cl.POST("/:id/students", auth.RequireRoles("admin", "teacher"), classH.AddStudent)
		cl.DELETE("/:id/students/:studentId", auth.RequireRoles("admin", "teacher"), classH.RemoveStudent)
		cl.GET("/:id/teachers", classH.GetTeachers)
		cl.POST("/:id/teachers", auth.RequireRoles("admin"), classH.AddTeacher)
		cl.DELETE("/:id/teachers/:teacherId", auth.RequireRoles("admin"), classH.RemoveTeacher)
	}

	// Subjects
	sub := api.Group("/subjects", auth.Required())
	{
		sub.GET("", subjectH.GetAll)
		sub.POST("", auth.RequireRoles("admin"), subjectH.Create)
		sub.GET("/:id", subjectH.GetByID)
		sub.PUT("/:id", auth.RequireRoles("admin"), subjectH.Update)
		sub.DELETE("/:id", auth.RequireRoles("admin"), subjectH.Delete)
	}

	// Courses
	co := api.Group("/courses", auth.Required())
	{
		co.GET("", courseH.GetAll)
		co.POST("", auth.RequireRoles("admin", "teacher"), courseH.Create)
		co.GET("/:id", courseH.GetByID)
		co.PUT("/:id", auth.RequireRoles("admin", "teacher"), courseH.Update)
		co.DELETE("/:id", auth.RequireRoles("admin", "teacher"), courseH.Delete)
		co.PATCH("/:id/publish", auth.RequireRoles("admin", "teacher"), courseH.Publish)
		co.POST("/:id/thumbnail", auth.RequireRoles("admin", "teacher"), courseH.UploadThumbnail)
		co.GET("/:id/students", courseH.GetStudents)
		co.POST("/:id/enroll", courseH.Enroll)
		co.DELETE("/:id/enroll", courseH.Unenroll)
		// Modules nested
		co.GET("/:courseId/modules", moduleH.GetModules)
		co.POST("/:courseId/modules", auth.RequireRoles("admin", "teacher"), moduleH.CreateModule)
		// Assignments nested
		co.GET("/:courseId/assignments", assignmentH.GetByCourse)
		co.POST("/:courseId/assignments", auth.RequireRoles("admin", "teacher"), assignmentH.Create)
		// Quizzes nested
		co.GET("/:courseId/quizzes", quizH.GetByCourse)
		co.POST("/:courseId/quizzes", auth.RequireRoles("admin", "teacher"), quizH.Create)
		// Forums nested
		co.GET("/:courseId/forums", forumH.GetByCourse)
		co.POST("/:courseId/forums", forumH.Create)
	}

	// Modules
	mod := api.Group("/courses/:courseId/modules", auth.Required())
	{
		mod.GET("/:id", moduleH.GetModuleByID)
		mod.PUT("/:id", auth.RequireRoles("admin", "teacher"), moduleH.UpdateModule)
		mod.DELETE("/:id", auth.RequireRoles("admin", "teacher"), moduleH.DeleteModule)
		mod.PATCH("/reorder", auth.RequireRoles("admin", "teacher"), moduleH.ReorderModules)
	}

	// Lessons
	les := api.Group("/modules/:moduleId/lessons", auth.Required())
	{
		les.GET("", moduleH.GetLessons)
		les.POST("", auth.RequireRoles("admin", "teacher"), moduleH.CreateLesson)
		les.GET("/:id", moduleH.GetLessonByID)
		les.PUT("/:id", auth.RequireRoles("admin", "teacher"), moduleH.UpdateLesson)
		les.DELETE("/:id", auth.RequireRoles("admin", "teacher"), moduleH.DeleteLesson)
		les.PATCH("/reorder", auth.RequireRoles("admin", "teacher"), moduleH.ReorderLessons)
	}
	api.POST("/lessons/:id/complete", auth.Required(), moduleH.MarkLessonComplete)

	// Assignments
	as := api.Group("/assignments", auth.Required())
	{
		as.GET("/:id", assignmentH.GetByID)
		as.PUT("/:id", auth.RequireRoles("admin", "teacher"), assignmentH.Update)
		as.DELETE("/:id", auth.RequireRoles("admin", "teacher"), assignmentH.Delete)
		as.POST("/:id/submit", assignmentH.Submit)
		as.GET("/:id/submissions", auth.RequireRoles("admin", "teacher"), assignmentH.GetSubmissions)
	}
	api.GET("/submissions/:id", auth.Required(), assignmentH.GetSubmissionByID)
	api.PATCH("/submissions/:id/grade", auth.Required(), auth.RequireRoles("admin", "teacher"), assignmentH.Grade)

	// Quizzes
	qz := api.Group("/quizzes", auth.Required())
	{
		qz.GET("/:id", quizH.GetByID)
		qz.PUT("/:id", auth.RequireRoles("admin", "teacher"), quizH.Update)
		qz.DELETE("/:id", auth.RequireRoles("admin", "teacher"), quizH.Delete)
		qz.POST("/:id/questions", auth.RequireRoles("admin", "teacher"), quizH.AddQuestion)
		qz.POST("/:id/start", quizH.StartAttempt)
		qz.POST("/:id/submit", quizH.SubmitAttempt)
		qz.GET("/:id/results", quizH.GetResults)
		qz.GET("/:id/leaderboard", quizH.GetLeaderboard)
	}
	api.PUT("/questions/:id", auth.Required(), auth.RequireRoles("admin", "teacher"), quizH.UpdateQuestion)
	api.DELETE("/questions/:id", auth.Required(), auth.RequireRoles("admin", "teacher"), quizH.DeleteQuestion)

	// Grades
	gr := api.Group("/grades", auth.Required())
	{
		gr.POST("/manual", auth.RequireRoles("admin", "teacher"), gradeH.Create)
		gr.PUT("/:id", auth.RequireRoles("admin", "teacher"), gradeH.Update)
		gr.GET("/student/:studentId", gradeH.GetByStudent)
		gr.GET("/course/:courseId", gradeH.GetByCourse)
		gr.GET("/class/:classId", gradeH.GetByClass)
	}
	api.GET("/report-cards/:studentId", auth.Required(), gradeH.GetReportCard)

	// Schedules
	sch := api.Group("/schedules", auth.Required())
	{
		sch.GET("", scheduleH.GetAll)
		sch.POST("", auth.RequireRoles("admin"), scheduleH.Create)
		sch.GET("/:id", scheduleH.GetByID)
		sch.PUT("/:id", auth.RequireRoles("admin"), scheduleH.Update)
		sch.DELETE("/:id", auth.RequireRoles("admin"), scheduleH.Delete)
	}
	ev := api.Group("/events", auth.Required())
	{
		ev.GET("", scheduleH.GetEvents)
		ev.POST("", auth.RequireRoles("admin"), scheduleH.CreateEvent)
		ev.PUT("/:id", auth.RequireRoles("admin"), scheduleH.UpdateEvent)
		ev.DELETE("/:id", auth.RequireRoles("admin"), scheduleH.DeleteEvent)
	}

	// Attendance
	att := api.Group("/attendance", auth.Required())
	{
		att.POST("", auth.RequireRoles("admin", "teacher"), attendanceH.Record)
		att.GET("/class/:classId", attendanceH.GetByClass)
		att.GET("/student/:studentId", attendanceH.GetByStudent)
		att.PUT("/:id", auth.RequireRoles("admin", "teacher"), attendanceH.Update)
		att.GET("/report", auth.RequireRoles("admin", "teacher"), attendanceH.GetReport)
	}

	// Forums
	fo := api.Group("/forums", auth.Required())
	{
		fo.GET("/:id", forumH.GetByID)
		fo.PUT("/:id", forumH.Update)
		fo.DELETE("/:id", forumH.Delete)
		fo.POST("/:id/comments", forumH.AddComment)
		fo.POST("/:id/like", forumH.ToggleLike)
	}
	api.PUT("/comments/:id", auth.Required(), forumH.UpdateComment)
	api.DELETE("/comments/:id", auth.Required(), forumH.DeleteComment)

	// Notifications
	no := api.Group("/notifications", auth.Required())
	{
		no.GET("", notifH.GetAll)
		no.PATCH("/:id/read", notifH.MarkRead)
		no.PATCH("/read-all", notifH.MarkAllRead)
		no.DELETE("/:id", notifH.Delete)
		no.GET("/unread-count", notifH.UnreadCount)
	}

	// Announcements
	an := api.Group("/announcements", auth.Required())
	{
		an.GET("", announcementH.GetAll)
		an.POST("", auth.RequireRoles("admin", "teacher"), announcementH.Create)
		an.GET("/:id", announcementH.GetByID)
		an.PUT("/:id", auth.RequireRoles("admin", "teacher"), announcementH.Update)
		an.DELETE("/:id", auth.RequireRoles("admin", "teacher"), announcementH.Delete)
	}

	// Analytics
	al := api.Group("/analytics", auth.Required())
	{
		al.GET("/dashboard", analyticsH.Dashboard)
		al.GET("/students/:id/progress", analyticsH.StudentProgress)
		al.GET("/courses/:id/stats", analyticsH.CourseStats)
		al.GET("/classes/:id/performance", analyticsH.ClassPerformance)
		al.GET("/attendance-summary", auth.RequireRoles("admin", "teacher"), analyticsH.AttendanceSummary)
		al.GET("/top-students", analyticsH.TopStudents)
	}
	api.GET("/reports/export", auth.Required(), auth.RequireRoles("admin"), analyticsH.Export)

	// Settings
	se := api.Group("/settings", auth.Required())
	{
		se.GET("/school", settingsH.GetSchool)
		se.PUT("/school", auth.RequireRoles("admin"), settingsH.UpdateSchool)
		se.GET("/academic-year", settingsH.GetActiveAcademicYear)
		se.POST("/academic-year", auth.RequireRoles("admin"), settingsH.CreateAcademicYear)
		se.PUT("/academic-year/:id", auth.RequireRoles("admin"), settingsH.UpdateAcademicYear)
		se.GET("/semesters", settingsH.GetSemesters)
		se.POST("/semesters", auth.RequireRoles("admin"), settingsH.CreateSemester)
	}

	// Files
	fi := api.Group("/upload", auth.Required())
	{
		fi.POST("/file", fileH.UploadFile)
		fi.POST("/video", fileH.UploadVideo)
		fi.POST("/image", fileH.UploadImage)
	}
	api.GET("/files/:id", auth.Required(), fileH.GetByID)
	api.DELETE("/files/:id", auth.Required(), fileH.Delete)
}
