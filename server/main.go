package main

import (
	"log"
	"os"

	"github.com/VBorisof/quest-system/api"
	"github.com/VBorisof/quest-system/internal/relayer"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	rpc := os.Getenv("CHAIN_RPC")
	privKey := os.Getenv("RELAYER_PRIVATE_KEY")
	contractAddr := os.Getenv("CONTRACT_ADDRESS")

	relayer, err := relayer.MakeRelayer(rpc, privKey, contractAddr)
	if err != nil {
		log.Fatalf("Error creating the relayer: %v", err)
		return
	}

	//
	// Serve GET points
	r.GET("/points", func(ctx *gin.Context) { api.RouteGetPoints(ctx, relayer) })

	//
	// Serve POST quest
	r.POST("/quest", func(ctx *gin.Context) { api.RouteCompleteQuest(ctx, relayer) })

	r.Run(":8080")
}
