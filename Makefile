# Variáveis
ZIG_VERSION = 0.15.2
LIB_DIR = ./lib
ZIG_SRC = $(LIB_DIR)/engine.zig
OUT_LIB = $(LIB_DIR)/libengine.so

# Alvo principal: Compila a lib Zig e depois o Go
all: build-zig build-go

build-zig:
	@echo "Compilando motor Zig..."
	cd $(LIB_DIR) && zig build-lib engine.zig -dynamic -lc

build-go:
	@echo "Compilando Agregador Go..."
	export CGO_LDFLAGS="-L$(PWD)/lib -lengine -Wl,-rpath,$(PWD)/lib" && \
	go build -o aggregator cmd/aggregator/main.go

clean:
	rm -f $(LIB_DIR)/*.so $(LIB_DIR)/*.o $(LIB_DIR)/*.h.gch aggregator
