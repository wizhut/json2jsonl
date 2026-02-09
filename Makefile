APP_NAME := json2jsonl
OUTPUT_DIR := bin

.PHONY: all clean mac-intel mac-arm windows-amd64 linux-amd64

all: clean mac-intel mac-arm windows-amd64 linux-amd64

clean:
	rm -rf $(OUTPUT_DIR) $(DIST_DIR)

mac-intel:
	GOOS=darwin GOARCH=amd64 go build -o $(OUTPUT_DIR)/$(APP_NAME)-darwin-amd64 .

mac-arm:
	GOOS=darwin GOARCH=arm64 go build -o $(OUTPUT_DIR)/$(APP_NAME)-darwin-arm64 .

windows-amd64:
	GOOS=windows GOARCH=amd64 go build -o $(OUTPUT_DIR)/$(APP_NAME)-windows-amd64.exe .

linux-amd64:
	GOOS=linux GOARCH=amd64 go build -o $(OUTPUT_DIR)/$(APP_NAME)-linux-amd64 .

DIST_DIR := dist

release: all
	rm -rf $(DIST_DIR)
	mkdir -p $(DIST_DIR)
	# Package Mac Intel
	mkdir -p $(DIST_DIR)/darwin-amd64
	cp $(OUTPUT_DIR)/$(APP_NAME)-darwin-amd64 $(DIST_DIR)/darwin-amd64/$(APP_NAME)
	cp README.md $(DIST_DIR)/darwin-amd64/
	tar -czf $(DIST_DIR)/$(APP_NAME)-darwin-amd64.tar.gz -C $(DIST_DIR)/darwin-amd64 .
	# Package Mac ARM
	mkdir -p $(DIST_DIR)/darwin-arm64
	cp $(OUTPUT_DIR)/$(APP_NAME)-darwin-arm64 $(DIST_DIR)/darwin-arm64/$(APP_NAME)
	cp README.md $(DIST_DIR)/darwin-arm64/
	tar -czf $(DIST_DIR)/$(APP_NAME)-darwin-arm64.tar.gz -C $(DIST_DIR)/darwin-arm64 .
	# Package Windows
	mkdir -p $(DIST_DIR)/windows-amd64
	cp $(OUTPUT_DIR)/$(APP_NAME)-windows-amd64.exe $(DIST_DIR)/windows-amd64/$(APP_NAME).exe
	cp README.md $(DIST_DIR)/windows-amd64/
	zip -j $(DIST_DIR)/$(APP_NAME)-windows-amd64.zip $(DIST_DIR)/windows-amd64/*
	# Package Linux
	mkdir -p $(DIST_DIR)/linux-amd64
	cp $(OUTPUT_DIR)/$(APP_NAME)-linux-amd64 $(DIST_DIR)/linux-amd64/$(APP_NAME)
	cp README.md $(DIST_DIR)/linux-amd64/
	tar -czf $(DIST_DIR)/$(APP_NAME)-linux-amd64.tar.gz -C $(DIST_DIR)/linux-amd64 .
	# Cleanup staging
	rm -rf $(DIST_DIR)/darwin-amd64 $(DIST_DIR)/darwin-arm64 $(DIST_DIR)/windows-amd64 $(DIST_DIR)/linux-amd64
