package api

import (
	"fmt"
	"net/http"

	"github.com/VBorisof/quest-system/data"
	"github.com/VBorisof/quest-system/internal/relayer"
	"github.com/VBorisof/quest-system/internal/validator"
	"github.com/gin-gonic/gin"
)

var CompleteQuestRequest struct {
	UserId  string `json:"userId" binding:"required"`
	QuestId string `json:"questId" binding:"required"`
}

func RouteCompleteQuest(ctx *gin.Context, relayer *relayer.Relayer) {
	if err := ctx.BindJSON(&CompleteQuestRequest); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			gin.H{"error": fmt.Sprintf("Bad Request: %v", err)},
		)
		return
	}

	//
	// Try find the user by given ID.
	user, found := data.GetUserById(CompleteQuestRequest.UserId)
	if !found {
		ctx.JSON(
			http.StatusNotFound,
			gin.H{"error": "User not found"},
		)
	}

	//
	// Validate off-chain.
	points, valid := validator.Validate(CompleteQuestRequest.QuestId, user)
	if !valid {
		ctx.JSON(
			http.StatusUnprocessableEntity,
			gin.H{"error": "Quest not completed!"},
		)
		return
	}

	//
	// Grant points on-chain.
	txHash, err := relayer.GrantPoints(user.WalletAddress, points, CompleteQuestRequest.QuestId)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{"error": fmt.Sprintf("Error granting points: %v", err)},
		)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"points":          points,
		"transactionHash": txHash,
	})
}
