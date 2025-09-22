# 默认目标
.PHONY: help build run test clean deps

# 显示帮助信息
help:
	@echo "Usage: make [target]"
	@echo
	@echo "Targets:"
	@echo "  help        显示帮助信息"
	@echo "  build       编译项目"
	@echo "  run         运行项目"
	@echo "  test        运行测试"
	@echo "  clean       清理编译文件"
	@echo "  deps        下载依赖"

# 编译项目
build:
	@echo "编译项目..."
	go build -o bin/ainews cmd/server/main.go
	@echo "编译完成"

# 运行项目
run:
	@echo "运行项目..."
	go run cmd/server/main.go

# 运行测试
test:
	@echo "运行测试..."
	go test -v ./...

# 清理编译文件
clean:
	@echo "清理编译文件..."
	rm -rf bin/
	@echo "清理完成"

# 下载依赖
deps:
	@echo "下载依赖..."
	go mod tidy
	@echo "依赖下载完成"