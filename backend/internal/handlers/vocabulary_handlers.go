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

	summary, err := services.ImportVocabulary(c.Request.Context(), request)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, summary)
}

func EnrichVocabulary(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	var request services.VocabularyEnrichRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, "invalid request body")
			return
		}
	}
	if request.Limit <= 0 {
		request.Limit = limit
	}
	request.AutoGenerateAudio = false

	summary, err := services.EnrichVocabularyEntries(c.Request.Context(), request)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, summary)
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

func GetVocabularyEntryByLemma(c *gin.Context) {
	lemma := strings.TrimSpace(c.Query("lemma"))
	if lemma == "" {
		respondError(c, http.StatusBadRequest, "lemma is required")
		return
	}

	entry, err := services.GetVocabularyEntryByLemma(lemma)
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

func EnrichVocabularyEntry(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid vocabulary id")
		return
	}

	summary, err := services.EnrichVocabularyEntries(c.Request.Context(), services.VocabularyEnrichRequest{
		EntryIDs:          []uint{uint(id)},
		Limit:             1,
		RetryFailed:       true,
		AutoGenerateAudio: false,
	})
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	entry, detailErr := services.GetVocabularyEntry(uint(id))
	if detailErr != nil {
		respondError(c, http.StatusInternalServerError, detailErr.Error())
		return
	}

	respondSuccess(c, gin.H{
		"summary": summary,
		"entry":   entry,
	})
}

func DeleteVocabularyEntry(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid vocabulary id")
		return
	}

	if err := services.DeleteVocabularyEntry(uint(id)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respondError(c, http.StatusNotFound, "vocabulary entry not found")
			return
		}
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(c, gin.H{"deleted": true})
}

func GenerateVocabularyAudio(c *gin.Context) {
	var request services.VocabularyAudioGenerateRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&request); err != nil {
			respondError(c, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	summary, err := services.GenerateVocabularyAudio(c.Request.Context(), request)
	if err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, summary)
}
