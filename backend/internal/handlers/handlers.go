package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"exam-assistant-backend/internal/scanner"
	"exam-assistant-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func respondSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    data,
	})
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"code":    status,
		"message": message,
		"data":    nil,
	})
}

func StartScan(c *gin.Context) {
	var request scanner.ScanOptions
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	if err := scanner.StartScan(request); err != nil {
		if strings.Contains(err.Error(), "scan is already in progress") {
			respondError(c, http.StatusConflict, err.Error())
			return
		}
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	respondSuccess(c, map[string]string{"message": "Scan started asynchronously"})
}

func GetTaskStatus(c *gin.Context) {
	respondSuccess(c, scanner.GetScanStatus())
}

func GetScanFolders(c *gin.Context) {
	folders, err := scanner.ListScannableFolders()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, folders)
}

func GetPapers(c *gin.Context) {
	papers, err := services.ListPapers(strings.TrimSpace(c.Query("school_stage")))
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, papers)
}

func GetRegions(c *gin.Context) {
	regions, err := services.ListRegions()
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, regions)
}

func GetQuestions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	paperID, _ := strconv.ParseUint(strings.TrimSpace(c.Query("paper_id")), 10, 64)

	result, err := services.ListQuestions(services.QuestionFilter{
		Word:             strings.TrimSpace(c.Query("word")),
		RegionCode:       strings.TrimSpace(c.Query("region_code")),
		SchoolStage:      strings.TrimSpace(c.Query("school_stage")),
		PaperID:          uint(paperID),
		QuestionTypeCode: strings.TrimSpace(c.Query("question_type_code")),
		Page:             page,
		PageSize:         pageSize,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, result)
}

func GetQuestionTypes(c *gin.Context) {
	types, err := services.ListQuestionTypes(strings.TrimSpace(c.Query("school_stage")))
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, types)
}

func GetQuestionDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid question id")
		return
	}

	question, err := services.GetQuestionDetail(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "question not found")
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, question)
}

func CreatePracticeSession(c *gin.Context) {
	var request services.CreatePracticeSessionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	session, err := services.CreatePracticeSession(request)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "no questions matched the filters")
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, session)
}

func GetPracticeSession(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid session id")
		return
	}

	session, err := services.GetPracticeSession(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "practice session not found")
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, session)
}

func SubmitPracticeSession(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid session id")
		return
	}

	var request services.PracticeSubmissionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	response, err := services.SubmitPracticeSession(uint(id), request)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "practice session not found")
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, response)
}
