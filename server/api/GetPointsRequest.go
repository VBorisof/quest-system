package api

import (
	"fmt"
	"net/http"

	"github.com/VBorisof/quest-system/data"
	"github.com/VBorisof/quest-system/internal/relayer"
	"github.com/gin-gonic/gin"
)

var GetPointsRequest struct {
	UserId string `json:"userId" binding:"required"`
}

func RouteGetPoints(ctx *gin.Context, relayer *relayer.Relayer) {
	if err := ctx.BindJSON(&GetPointsRequest); err != nil {
		ctx.JSON(
			http.StatusBadRequest,
			gin.H{"error": fmt.Sprintf("Bad Request: %v", err)},
		)
		return
	}

	//
	// Try find the user by given ID.
	user, found := data.GetUserById(GetPointsRequest.UserId)
	if !found {
		ctx.JSON(
			http.StatusNotFound,
			gin.H{"error": "User not found"},
		)
	}

	//
	// Fetch points from the chain
	points, err := relayer.GetPoints(user.WalletAddress)
	if err != nil {
		ctx.JSON(
			http.StatusInternalServerError,
			gin.H{"error": fmt.Sprintf("Failed to fetch quest points: %v", err)},
		)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"points": points,
	})
}
