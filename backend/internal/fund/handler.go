package fund

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/cockroachdb/apd/v3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type handler struct {
	repo    *repository
	service *Service
}

func newHandler(repo *repository, service *Service) *handler {
	return &handler{repo: repo, service: service}
}

func (h *handler) getAllFunds(c *gin.Context) {
	overviews, err := h.service.GetOverviews(time.Now())
	if err != nil {
		log.Printf("Error computing fund overviews: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"content": overviews})
}

func (h *handler) getFund(c *gin.Context) {
	overview, err := h.service.GetOverview(c.Param("fundCode"), time.Now())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "fund not found"})
			return
		}
		log.Printf("Error computing fund overview: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, overview)
}

func (h *handler) addFund(c *gin.Context) {
	var req Fund
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	err := h.repo.insertFund(req)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *handler) getFundTxnByFundCode(c *gin.Context) {
	fundCode := c.Param("fundCode")
	fundTxns, err := h.repo.getFundTxnByFundCode(fundCode)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"content": fundTxns})
}

func (h *handler) addFundTxn(c *gin.Context) {
	fundCode := c.Param("fundCode")
	var req TxnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	txn := Txn{
		ID:          uuid.NewString(),
		FundCode:    fundCode,
		TxnDate:     req.TxnDate,
		Unit:        req.Unit,
		UnitPrice:   req.UnitPrice,
		SalesCharge: req.SalesCharge,
		TxnType:     req.TxnType,
		Remark:      req.Remark,
	}

	if err := txn.CalculateTxnTotals(apd.BaseContext.WithPrecision(14)); err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.insertFundTxn(txn); err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "created"})
}
