.DEFAULT_GOAL := build

.PHONY:fmt vet build

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

build: vet
	go build -o bin/ ./...

test:
	go test ./...

abi: 
	abigen --abi ../contracts/abi/contracts_QuestSystem_sol_QuestSystem.abi --pkg contracts --type QuestSystem --out contracts/QuestSystem.go
