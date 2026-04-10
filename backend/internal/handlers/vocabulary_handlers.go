package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"exam-assistant-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ImportVocabulary(c *gin.Context) {
	var request services.VocabularyImportRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	summary, err := services.ImportVocabularyFromDict(c.Request.Context(), request)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, summary)
}

func EnrichVocabulary(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	updated, failed, err := services.EnrichPendingVocabulary(c.Request.Context(), limit)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gin.H{
		"updated": updated,
		"failed":  failed,
		"limit":   limit,
	})
}

func GetVocabularyEntries(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	result, err := services.ListVocabularyEntries(services.VocabularyListFilter{
		Query:          strings.TrimSpace(c.Query("query")),
		EntryType:      strings.TrimSpace(c.Query("entry_type")),
		SchoolStage:    strings.TrimSpace(c.Query("school_stage")),
		DifficultyCode: strings.TrimSpace(c.Query("difficulty_code")),
		Page:           page,
		PageSize:       pageSize,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, result)
}

func GetVocabularyEntry(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid vocabulary id")
		return
	}

	entry, err := services.GetVocabularyEntry(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "vocabulary entry not found")
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, entry)
}
