.PHONY: build build-linux build-windows clean

# Variáveis
BINARY_NAME=fdps
BUILD_DIR=./dist
MAIN_FILE=main.go

# Targets padrão
build: build-linux build-windows

# Build para Linux
build-linux:
	@echo "Compilando para Linux..."
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)
	@echo "? Linux binary criado: $(BUILD_DIR)/$(BINARY_NAME)"

# Build para Windows
build-windows:
	@echo "Compilando para Windows..."
	mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME).exe $(MAIN_FILE)
	@echo "? Windows binary criado: $(BUILD_DIR)/$(BINARY_NAME).exe"

# Limpar binários
clean:
	@echo "Limpando binários..."
	rm -rf $(BUILD_DIR)
	@echo "? Limpeza concluída"

# Build local para desenvolvimento
dev:
	@echo "Compilando para sistema local..."
	go build -o $(BINARY_NAME) $(MAIN_FILE)
	@echo "? Binary local criado: ./$(BINARY_NAME)"

# Help
help:
	@echo "Targets disponíveis:"
	@echo "  make build           - Compila para Linux e Windows"
	@echo "  make build-linux     - Compila apenas para Linux"
	@echo "  make build-windows   - Compila apenas para Windows"
	@echo "  make dev             - Compila para o sistema local"
	@echo "  make clean           - Remove os binários compilados"
	@echo "  make help            - Mostra esta mensagem"

