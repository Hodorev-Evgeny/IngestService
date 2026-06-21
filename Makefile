-include .env
export


export PROJECT_ROOT=$(shell pwd)
export LOGGER_FOLDER=${PROJECT_ROOT}/out/log


app-run:
	@go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/ingestapp/main.go